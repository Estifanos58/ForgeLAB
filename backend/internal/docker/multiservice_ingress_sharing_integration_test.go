package docker

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/forgelab/backend/internal/logging"
	"github.com/forgelab/backend/internal/models"
	"github.com/forgelab/backend/internal/proxy"
	"github.com/forgelab/backend/internal/tunnel"
)

type integrationShareLookup struct {
	shares map[string]*models.PublicShare
}

func (m *integrationShareLookup) GetShareByToken(ctx context.Context, token string) (*models.PublicShare, error) {
	if s, ok := m.shares[token]; ok {
		return s, nil
	}
	return nil, fmt.Errorf("share not found")
}

type integrationServiceLookup struct {
	services map[uuid.UUID]*models.Service
}

func (m *integrationServiceLookup) GetService(ctx context.Context, id uuid.UUID) (*models.Service, error) {
	if s, ok := m.services[id]; ok {
		return s, nil
	}
	return nil, fmt.Errorf("service not found")
}

type integrationUpstreamResolver struct {
	upstreams map[uuid.UUID]string
}

func (m *integrationUpstreamResolver) ResolveUpstream(ctx context.Context, s *models.Service) (string, error) {
	if u, ok := m.upstreams[s.ID]; ok {
		return u, nil
	}
	return "", fmt.Errorf("upstream not found")
}

// TestMultiService_InternalDNS_And_SameOriginAPI verifies that a multi-service project (frontend + backend + postgres)
// correctly sets Docker internal DNS for container SSR and same-origin /api for browser-facing bundles.
func TestMultiService_InternalDNS_And_SameOriginAPI(t *testing.T) {
	engine := &Engine{}
	projectID := uuid.New()
	project := &models.Project{
		ID:     projectID,
		Name:   "ecommerce-app",
		Status: models.ProjectStatusRunning,
	}

	pgSvc := &models.Service{
		ID:             uuid.New(),
		ProjectID:      projectID,
		Name:           "postgres",
		Role:           models.RoleOther,
		Classification: models.ClassificationInfrastructure,
		InternalPort:   5432,
		Image:          "postgres:16-alpine",
	}

	apiPort := 8080
	apiHostPort := 18080
	apiSvc := &models.Service{
		ID:             uuid.New(),
		ProjectID:      projectID,
		Name:           "api",
		Role:           models.RoleBackend,
		Classification: models.ClassificationApplication,
		InternalPort:   apiPort,
		HostPort:       &apiHostPort,
	}

	webPort := 3000
	webHostPort := 13000
	webSvc := &models.Service{
		ID:             uuid.New(),
		ProjectID:      projectID,
		Name:           "web",
		Role:           models.RoleFrontend,
		Classification: models.ClassificationApplication,
		InternalPort:   webPort,
		HostPort:       &webHostPort,
	}

	allServices := []*models.Service{pgSvc, apiSvc, webSvc}
	redactor := logging.NewLogRedactor()

	// 1. Resolve connection environment for backend (talking to postgres)
	backendEnv := engine.resolveInterServiceConnectionEnv(context.Background(), project, apiSvc, allServices, make(map[string]string), redactor, false, false)
	backendEnvMap := make(map[string]string)
	for _, e := range backendEnv {
		parts := strings.SplitN(e, "=", 2)
		if len(parts) == 2 {
			backendEnvMap[parts[0]] = parts[1]
		}
	}

	assert.Contains(t, backendEnvMap["DATABASE_URL"], "postgres:5432", "Backend MUST connect to Postgres via Docker internal DNS, never host ports")
	assert.NotContains(t, backendEnvMap["DATABASE_URL"], "127.0.0.1")
	assert.NotContains(t, backendEnvMap["DATABASE_URL"], "localhost")

	// 2. Resolve connection environment for frontend (talking to backend)
	frontendEnv := engine.resolveInterServiceConnectionEnv(context.Background(), project, webSvc, allServices, make(map[string]string), redactor, false, false)
	frontendEnvMap := make(map[string]string)
	for _, e := range frontendEnv {
		parts := strings.SplitN(e, "=", 2)
		if len(parts) == 2 {
			frontendEnvMap[parts[0]] = parts[1]
		}
	}

	assert.Equal(t, "http://api:8080", frontendEnvMap["BACKEND_INTERNAL_URL"], "SSR MUST connect via Docker internal DNS")
	assert.Equal(t, "http://api:8080", frontendEnvMap["BACKEND_URL"], "SSR BACKEND_URL must use Docker internal DNS")
	assert.Equal(t, "/api", frontendEnvMap["NEXT_PUBLIC_API_URL"], "Browser-facing NEXT_PUBLIC_API_URL MUST default to same-origin /api")
	assert.Equal(t, "/api", frontendEnvMap["VITE_API_URL"], "Browser-facing VITE_API_URL MUST default to same-origin /api")
	assert.Equal(t, "/api", frontendEnvMap["API_URL"], "Browser-facing API_URL MUST default to same-origin /api")
	assert.NotContains(t, frontendEnvMap["NEXT_PUBLIC_API_URL"], "localhost")
	assert.NotContains(t, frontendEnvMap["NEXT_PUBLIC_API_URL"], "18080")
}

// TestPublicSharing_StripPrefix_Redirect_And_Cookie_Consistency verifies that public tunnels
// correctly handle /api path routing, StripPrefix, Location redirect rewrites, and Set-Cookie sanitization.
func TestPublicSharing_StripPrefix_Redirect_And_Cookie_Consistency(t *testing.T) {
	projectID := uuid.New()
	frontendID := uuid.New()
	backendID := uuid.New()

	backendHitPath := ""
	backendServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		backendHitPath = r.URL.Path
		if r.URL.Path == "/auth/login" {
			w.Header().Set("Location", "http://127.0.0.1:8080/dashboard")
			w.Header().Add("Set-Cookie", "session=secret_token_123; Domain=localhost; Path=/; HttpOnly")
			w.WriteHeader(http.StatusFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}))
	defer backendServer.Close()

	frontendHit := false
	frontendServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		frontendHit = true
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("<!DOCTYPE html><html><body>Frontend UI</body></html>"))
	}))
	defer frontendServer.Close()

	shareToken := "share-test-token"
	publicHost := "share-test-token.preview.forgelab.net"
	share := &models.PublicShare{
		ID:               uuid.New(),
		ProjectID:        projectID,
		ShareToken:       shareToken,
		PublicHost:       publicHost,
		PublicURL:        "https://" + publicHost,
		PrimaryServiceID: frontendID,
		RouteMappings: []models.RouteMapping{
			{PathPrefix: "/api", ServiceID: backendID, StripPrefix: true},
			{PathPrefix: "/", ServiceID: frontendID, StripPrefix: false},
		},
		Status:    models.ShareStatusActive,
		CreatedAt: time.Now(),
	}

	shareLookup := &integrationShareLookup{shares: map[string]*models.PublicShare{shareToken: share}}
	serviceLookup := &integrationServiceLookup{
		services: map[uuid.UUID]*models.Service{
			frontendID: {ID: frontendID, ProjectID: projectID, Name: "frontend", Status: models.ServiceStatusRunning},
			backendID:  {ID: backendID, ProjectID: projectID, Name: "backend", Status: models.ServiceStatusRunning},
		},
	}
	upstreamResolver := &integrationUpstreamResolver{
		upstreams: map[uuid.UUID]string{
			frontendID: frontendServer.URL,
			backendID:  backendServer.URL,
		},
	}

	// 1. Verify LocalRouter (Gateway / Yamux stream tunnel)
	router := tunnel.NewLocalRouter(shareLookup, serviceLookup, upstreamResolver)

	// Test 1a: GET / routes to frontend
	{
		frontendHit = false
		c1, s1 := net.Pipe()
		go router.HandleStream(s1)

		req := fmt.Sprintf("GET / HTTP/1.1\r\nHost: %s\r\n\r\n", publicHost)
		_, _ = c1.Write([]byte(req))

		resp, err := http.ReadResponse(bufio.NewReader(c1), nil)
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		body, _ := io.ReadAll(resp.Body)
		assert.Contains(t, string(body), "Frontend UI")
		assert.True(t, frontendHit)
	}

	// Test 1b: GET /api/users routes to backend with StripPrefix (/users)
	{
		c2, s2 := net.Pipe()
		go router.HandleStream(s2)

		req := fmt.Sprintf("GET /api/users HTTP/1.1\r\nHost: %s\r\n\r\n", publicHost)
		_, _ = c2.Write([]byte(req))

		resp, err := http.ReadResponse(bufio.NewReader(c2), nil)
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Equal(t, "/users", backendHitPath, "StripPrefix MUST strip /api when forwarding to backend service")
	}

	// Test 1c: Redirect and Set-Cookie sanitization on /api/auth/login
	{
		c3, s3 := net.Pipe()
		go router.HandleStream(s3)

		req := fmt.Sprintf("GET /api/auth/login HTTP/1.1\r\nHost: %s\r\n\r\n", publicHost)
		_, _ = c3.Write([]byte(req))

		resp, err := http.ReadResponse(bufio.NewReader(c3), nil)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusFound, resp.StatusCode)
		loc := resp.Header.Get("Location")
		assert.Equal(t, fmt.Sprintf("https://%s/api/dashboard", publicHost), loc, "Internal redirect MUST be rewritten to public host and re-prefixed")
		cookie := resp.Header.Get("Set-Cookie")
		assert.NotContains(t, cookie, "Domain=localhost", "Internal domain attribute MUST be sanitized so cookies set on public host")
		assert.Contains(t, cookie, "session=secret_token_123")
	}

	// 2. Verify Caddy ProxyRoute generation with PathPrefix & StripPrefix
	caddyRoutes := []proxy.ProxyRoute{
		{
			Domain:      publicHost,
			TargetHost:  "127.0.0.1",
			TargetPort:  3000,
			TLSEnabled:  true,
			ServiceName: "frontend",
		},
		{
			Domain:      publicHost,
			TargetHost:  "127.0.0.1",
			TargetPort:  8080,
			TLSEnabled:  true,
			ServiceName: "backend",
			PathPrefix:  "/api",
			StripPrefix: true,
		},
	}
	caddyJSON, err := proxy.BuildCaddyConfigJSON(caddyRoutes, "ops@forgelab.net")
	require.NoError(t, err)
	assert.Contains(t, string(caddyJSON), `"/api/*"`)
	assert.Contains(t, string(caddyJSON), `"strip_path_prefix"`)
}
