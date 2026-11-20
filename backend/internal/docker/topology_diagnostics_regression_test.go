package docker

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/forgelab/backend/internal/models"
)

type mockSecretLookup struct {
	envMaps map[uuid.UUID]map[string]string
}

func (m *mockSecretLookup) GetDecryptedEnvMap(ctx context.Context, projectID uuid.UUID, serviceID *uuid.UUID, scope models.EnvScope) (map[string]string, []string, error) {
	if serviceID != nil {
		if env, ok := m.envMaps[*serviceID]; ok {
			return env, nil, nil
		}
	}
	return nil, nil, nil
}

func TestTopology_ActionableDiagnostics(t *testing.T) {
	engine := &Engine{}
	projID := uuid.New()
	frontendID := uuid.New()
	backendID := uuid.New()

	customDomain := "myapp.example.com"
	frontendSvc := &models.Service{
		ID:             frontendID,
		ProjectID:      projID,
		Name:           "frontend",
		Role:           models.RoleFrontend,
		Classification: models.ClassificationApplication,
		Status:         models.ServiceStatusStopped, // Inactive
		InternalPort:   3000,
		CustomDomain:   &customDomain,
	}

	backendSvc := &models.Service{
		ID:             backendID,
		ProjectID:      projID,
		Name:           "api",
		Role:           models.RoleBackend,
		Classification: models.ClassificationApplication,
		Status:         models.ServiceStatusRunning,
		InternalPort:   8080,
	}

	project := &models.Project{
		ID:       projID,
		Name:     "web-app",
		Services: []*models.Service{frontendSvc, backendSvc},
	}

	// Mock secret lookup with localhost NEXT_PUBLIC_API_URL for frontend
	engine.SetSecretLookup(&mockSecretLookup{
		envMaps: map[uuid.UUID]map[string]string{
			frontendID: {
				"NEXT_PUBLIC_API_URL": "http://localhost:8080",
			},
		},
	})

	// Test GetProjectTopology directly with in-memory project
	t.Run("detects localhost browser target and inactive public ingress", func(t *testing.T) {
		resp, err := engine.buildTopology(context.Background(), project, []*models.Service{frontendSvc, backendSvc})
		require.NoError(t, err)

		foundLocalhostWarning := false
		foundInactiveIngressWarning := false

		for _, d := range resp.Diagnostics {
			if d.Category == "env_var" && d.ServiceName == "frontend" && assert.ObjectsAreEqual("warning", d.Severity) {
				foundLocalhostWarning = true
				assert.Contains(t, d.Title, "Targets Localhost")
				assert.Contains(t, d.Message, "remote visitors")
				assert.Contains(t, d.Action, "/api")
			}
			if d.Category == "network" && d.ServiceName == "frontend" && d.Title == "Public Ingress Inactive for 'frontend'" {
				foundInactiveIngressWarning = true
				assert.Contains(t, d.Message, "stopped")
			}
		}

		assert.True(t, foundLocalhostWarning, "Topology MUST warn if frontend NEXT_PUBLIC_API_URL targets localhost")
		assert.True(t, foundInactiveIngressWarning, "Topology MUST warn if public ingress service is stopped")
	})
}
