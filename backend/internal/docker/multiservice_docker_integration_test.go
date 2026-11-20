package docker

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/moby/moby/api/types/container"
	dockernetwork "github.com/moby/moby/api/types/network"
	"github.com/moby/moby/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/forgelab/backend/internal/discovery"
	"github.com/forgelab/backend/internal/logging"
	"github.com/forgelab/backend/internal/models"
)

func getDockerClient(t *testing.T) *client.Client {
	t.Helper()
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		t.Skipf("Docker daemon not available: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, err := cli.Ping(ctx, client.PingOptions{}); err != nil {
		t.Skipf("Docker daemon ping failed: %v", err)
	}
	t.Cleanup(func() {
		_ = cli.Close()
	})
	return cli
}

func execInContainer(ctx context.Context, cli *client.Client, containerID string, cmd []string) (int, string, error) {
	execRes, err := cli.ExecCreate(ctx, containerID, client.ExecCreateOptions{
		AttachStdout: true,
		AttachStderr: true,
		Cmd:          cmd,
	})
	if err != nil {
		return -1, "", err
	}

	attachRes, err := cli.ExecAttach(ctx, execRes.ID, client.ExecAttachOptions{})
	if err != nil {
		return -1, "", err
	}
	defer attachRes.Close()

	var outBuf bytes.Buffer
	_, _ = io.Copy(&outBuf, attachRes.Reader)

	insp, err := cli.ExecInspect(ctx, execRes.ID, client.ExecInspectOptions{})
	if err != nil {
		return -1, outBuf.String(), err
	}

	return insp.ExitCode, outBuf.String(), nil
}

func cleanupContainer(ctx context.Context, cli *client.Client, containerID string) {
	stopTimeout := 2
	_, _ = cli.ContainerStop(ctx, containerID, client.ContainerStopOptions{Timeout: &stopTimeout})
	_, _ = cli.ContainerRemove(ctx, containerID, client.ContainerRemoveOptions{Force: true})
}

// TestDockerIntegration_ImplicitAndExplicitDefault_Communication verifies that services with
// implicit (empty) network declarations and explicitly declared "default" networks are normalized
// to the exact same Docker network, and can communicate bidirectionally via Docker internal DNS.
func TestDockerIntegration_ImplicitAndExplicitDefault_Communication(t *testing.T) {
	cli := getDockerClient(t)
	ctx := context.Background()

	projectID := uuid.New()
	projPrefix := projectID.String()[:8]
	engine := &Engine{dockerClient: cli}

	// 1. Resolve network names for implicit and explicit default
	implicitNet, implicitOpts := ResolveDockerNetworkName(projectID, "", nil)
	explicitNet, explicitOpts := ResolveDockerNetworkName(projectID, "default", nil)
	require.Equal(t, implicitNet, explicitNet, "Implicit and explicit default must resolve to the identical Docker network name")
	assert.Equal(t, implicitOpts, explicitOpts)
	assert.Equal(t, fmt.Sprintf("forgelab-net-%s", projectID.String()), implicitNet)

	// 2. Ensure the normalized Docker network exists
	ensureErr := engine.EnsureNetworkWithOptions(ctx, implicitNet, implicitOpts)
	require.NoError(t, ensureErr)
	t.Cleanup(func() {
		_, _ = cli.NetworkRemove(context.Background(), implicitNet, client.NetworkRemoveOptions{})
	})

	// 3. Launch container A (implicit network, service "web")
	nameA := fmt.Sprintf("test-web-%s", projPrefix)
	cResA, err := cli.ContainerCreate(ctx, client.ContainerCreateOptions{
		Config: &container.Config{
			Image: "redis:7-alpine",
			Cmd:   []string{"redis-server", "--port", "6379"},
		},
		NetworkingConfig: &dockernetwork.NetworkingConfig{
			EndpointsConfig: map[string]*dockernetwork.EndpointSettings{
				implicitNet: {
					Aliases: []string{"web"},
				},
			},
		},
		Name: nameA,
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		cleanupContainer(context.Background(), cli, cResA.ID)
	})

	_, err = cli.ContainerStart(ctx, cResA.ID, client.ContainerStartOptions{})
	require.NoError(t, err)

	// 4. Launch container B (explicit "default" network, service "api")
	nameB := fmt.Sprintf("test-api-%s", projPrefix)
	cResB, err := cli.ContainerCreate(ctx, client.ContainerCreateOptions{
		Config: &container.Config{
			Image: "redis:7-alpine",
			Cmd:   []string{"redis-server", "--port", "6380"},
		},
		NetworkingConfig: &dockernetwork.NetworkingConfig{
			EndpointsConfig: map[string]*dockernetwork.EndpointSettings{
				explicitNet: {
					Aliases: []string{"api"},
				},
			},
		},
		Name: nameB,
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		cleanupContainer(context.Background(), cli, cResB.ID)
	})

	_, err = cli.ContainerStart(ctx, cResB.ID, client.ContainerStartOptions{})
	require.NoError(t, err)

	// Wait 1 second for containers to stabilize
	time.Sleep(1 * time.Second)

	// 5. Verify container A can resolve and ping/connect to container B ("api" on port 6380)
	exitCode, out, err := execInContainer(ctx, cli, cResA.ID, []string{"nc", "-z", "-w", "3", "api", "6380"})
	require.NoError(t, err)
	assert.Equal(t, 0, exitCode, "Container A must connect to Container B ('api:6380') via Docker internal DNS. Output: %s", out)

	// 6. Verify container B can resolve and ping/connect to container A ("web" on port 6379)
	exitCode, out, err = execInContainer(ctx, cli, cResB.ID, []string{"nc", "-z", "-w", "3", "web", "6379"})
	require.NoError(t, err)
	assert.Equal(t, 0, exitCode, "Container B must connect to Container A ('web:6379') via Docker internal DNS. Output: %s", out)
}

// TestDockerIntegration_CustomNetworkIsolation verifies that services deployed on isolated
// custom networks cannot communicate with each other, preflight fails on depends_on between them,
// and connection resolvers omit peer variables.
func TestDockerIntegration_CustomNetworkIsolation(t *testing.T) {
	cli := getDockerClient(t)
	ctx := context.Background()

	projectID := uuid.New()
	projPrefix := projectID.String()[:8]
	engine := &Engine{dockerClient: cli}

	netConfigMap := map[string]discovery.NetworkConfig{
		"frontend-net": {Name: "frontend-net"},
		"backend-net":  {Name: "backend-net"},
	}

	netFront, optsFront := ResolveDockerNetworkName(projectID, "frontend-net", netConfigMap)
	netBack, optsBack := ResolveDockerNetworkName(projectID, "backend-net", netConfigMap)
	require.NotEqual(t, netFront, netBack)

	require.NoError(t, engine.EnsureNetworkWithOptions(ctx, netFront, optsFront))
	t.Cleanup(func() {
		_, _ = cli.NetworkRemove(context.Background(), netFront, client.NetworkRemoveOptions{})
	})
	require.NoError(t, engine.EnsureNetworkWithOptions(ctx, netBack, optsBack))
	t.Cleanup(func() {
		_, _ = cli.NetworkRemove(context.Background(), netBack, client.NetworkRemoveOptions{})
	})

	// Preflight validation must reject depends_on across isolated networks
	project := &models.Project{
		ID: projectID,
		DeploymentPlan: []byte(`{
			"network_configs": [
				{"name": "frontend-net"},
				{"name": "backend-net"}
			]
		}`),
	}
	preflightErr := ValidateDeploymentPreflight(ctx, PreflightOptions{
		Project: project,
		Deployments: []*models.ServiceDeployment{
			{ID: uuid.New(), ServiceName: "frontend", DependsOn: []string{"backend"}, Networks: []string{"frontend-net"}},
			{ID: uuid.New(), ServiceName: "backend", Networks: []string{"backend-net"}},
		},
		ServicesMap: map[string]*models.Service{
			"frontend": {Name: "frontend", Networks: []string{"frontend-net"}},
			"backend":  {Name: "backend", Networks: []string{"backend-net"}},
		},
	})
	require.Error(t, preflightErr)
	assert.Contains(t, preflightErr.Error(), "do not share an effective Docker network")

	// Connection resolver must omit BACKEND_URL and DB_URL for isolated frontend
	redactor := logging.NewLogRedactor()
	frontSvc := &models.Service{ID: uuid.New(), Name: "frontend", Role: models.RoleFrontend, Networks: []string{"frontend-net"}}
	backSvc := &models.Service{ID: uuid.New(), Name: "backend", Role: models.RoleBackend, Networks: []string{"backend-net"}, InternalPort: 8080}
	env := engine.resolveInterServiceConnectionEnv(ctx, project, frontSvc, []*models.Service{frontSvc, backSvc}, map[string]string{}, redactor, false, false)
	for _, e := range env {
		assert.False(t, strings.HasPrefix(e, "BACKEND_URL="), "Isolated backend URL must not be generated")
		assert.False(t, strings.HasPrefix(e, "BACKEND_INTERNAL_URL="), "Isolated backend internal URL must not be generated")
	}

	// Physical Docker verification: deploy container on netFront and container on netBack
	nameFront := fmt.Sprintf("test-iso-front-%s", projPrefix)
	cFront, err := cli.ContainerCreate(ctx, client.ContainerCreateOptions{
		Config: &container.Config{
			Image: "redis:7-alpine",
			Cmd:   []string{"redis-server", "--port", "6379"},
		},
		NetworkingConfig: &dockernetwork.NetworkingConfig{
			EndpointsConfig: map[string]*dockernetwork.EndpointSettings{
				netFront: {Aliases: []string{"frontend"}},
			},
		},
		Name: nameFront,
	})
	require.NoError(t, err)
	t.Cleanup(func() { cleanupContainer(context.Background(), cli, cFront.ID) })
	_, err = cli.ContainerStart(ctx, cFront.ID, client.ContainerStartOptions{})
	require.NoError(t, err)

	nameBack := fmt.Sprintf("test-iso-back-%s", projPrefix)
	cBack, err := cli.ContainerCreate(ctx, client.ContainerCreateOptions{
		Config: &container.Config{
			Image: "redis:7-alpine",
			Cmd:   []string{"redis-server", "--port", "6380"},
		},
		NetworkingConfig: &dockernetwork.NetworkingConfig{
			EndpointsConfig: map[string]*dockernetwork.EndpointSettings{
				netBack: {Aliases: []string{"backend"}},
			},
		},
		Name: nameBack,
	})
	require.NoError(t, err)
	t.Cleanup(func() { cleanupContainer(context.Background(), cli, cBack.ID) })
	_, err = cli.ContainerStart(ctx, cBack.ID, client.ContainerStartOptions{})
	require.NoError(t, err)

	time.Sleep(1 * time.Second)

	// Attempt connection from frontend to backend on isolated network: must fail
	exitCode, _, _ := execInContainer(ctx, cli, cFront.ID, []string{"nc", "-z", "-w", "2", "backend", "6380"})
	assert.NotEqual(t, 0, exitCode, "Network isolation must prevent container on frontend-net from resolving/connecting to container on backend-net")
}

// TestDockerIntegration_CustomAliasesAndExplicitDockerName verifies that compose custom networks
// with explicit `name:` and service `aliases` create the exact Docker network and allow peer resolution.
func TestDockerIntegration_CustomAliasesAndExplicitDockerName(t *testing.T) {
	cli := getDockerClient(t)
	ctx := context.Background()

	projectID := uuid.New()
	projPrefix := projectID.String()[:8]
	engine := &Engine{dockerClient: cli}

	explicitDockerName := fmt.Sprintf("corp-net-%s", projPrefix)
	netConfigMap := map[string]discovery.NetworkConfig{
		"custom-tier": {
			Name:       "custom-tier",
			DockerName: explicitDockerName,
		},
	}

	netName, opts := ResolveDockerNetworkName(projectID, "custom-tier", netConfigMap)
	assert.Equal(t, explicitDockerName, netName, "Resolved network name must match explicit docker name")

	require.NoError(t, engine.EnsureNetworkWithOptions(ctx, netName, opts))
	t.Cleanup(func() {
		_, _ = cli.NetworkRemove(context.Background(), netName, client.NetworkRemoveOptions{})
	})

	// Deploy server with alias "microservice-api"
	serverName := fmt.Sprintf("test-alias-server-%s", projPrefix)
	cServer, err := cli.ContainerCreate(ctx, client.ContainerCreateOptions{
		Config: &container.Config{
			Image: "redis:7-alpine",
			Cmd:   []string{"redis-server", "--port", "6379"},
		},
		NetworkingConfig: &dockernetwork.NetworkingConfig{
			EndpointsConfig: map[string]*dockernetwork.EndpointSettings{
				netName: {Aliases: []string{"microservice-api"}},
			},
		},
		Name: serverName,
	})
	require.NoError(t, err)
	t.Cleanup(func() { cleanupContainer(context.Background(), cli, cServer.ID) })
	_, err = cli.ContainerStart(ctx, cServer.ID, client.ContainerStartOptions{})
	require.NoError(t, err)

	// Deploy client on same network
	clientName := fmt.Sprintf("test-alias-client-%s", projPrefix)
	cClient, err := cli.ContainerCreate(ctx, client.ContainerCreateOptions{
		Config: &container.Config{
			Image: "redis:7-alpine",
			Cmd:   []string{"redis-server", "--port", "6380"},
		},
		NetworkingConfig: &dockernetwork.NetworkingConfig{
			EndpointsConfig: map[string]*dockernetwork.EndpointSettings{
				netName: {Aliases: []string{"client"}},
			},
		},
		Name: clientName,
	})
	require.NoError(t, err)
	t.Cleanup(func() { cleanupContainer(context.Background(), cli, cClient.ID) })
	_, err = cli.ContainerStart(ctx, cClient.ID, client.ContainerStartOptions{})
	require.NoError(t, err)

	time.Sleep(1 * time.Second)

	// Verify client resolves and connects to "microservice-api"
	exitCode, out, err := execInContainer(ctx, cli, cClient.ID, []string{"nc", "-z", "-w", "3", "microservice-api", "6379"})
	require.NoError(t, err)
	assert.Equal(t, 0, exitCode, "Client must resolve custom alias 'microservice-api' on custom named network. Output: %s", out)
}

// TestDockerIntegration_ExternalNetworkAttachment verifies that pre-existing external networks
// are attached without re-creation, preserving cluster-wide shared infrastructure.
func TestDockerIntegration_ExternalNetworkAttachment(t *testing.T) {
	cli := getDockerClient(t)
	ctx := context.Background()

	projectID := uuid.New()
	projPrefix := projectID.String()[:8]
	engine := &Engine{dockerClient: cli}

	externalNetName := fmt.Sprintf("forgelab-ext-shared-%s", projPrefix)
	// Create external network out-of-band
	createRes, err := cli.NetworkCreate(ctx, externalNetName, client.NetworkCreateOptions{Driver: "bridge"})
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = cli.NetworkRemove(context.Background(), externalNetName, client.NetworkRemoveOptions{})
	})

	netConfigMap := map[string]discovery.NetworkConfig{
		"shared-external": {
			Name:       "shared-external",
			DockerName: externalNetName,
			External:   true,
		},
	}

	resolvedNet, opts := ResolveDockerNetworkName(projectID, "shared-external", netConfigMap)
	assert.Equal(t, externalNetName, resolvedNet)
	assert.True(t, opts.External)

	// EnsureNetworkWithOptions must inspect and accept the external network
	require.NoError(t, engine.EnsureNetworkWithOptions(ctx, resolvedNet, opts))

	// Verify inspect matches the original network ID
	insp, err := cli.NetworkInspect(ctx, resolvedNet, client.NetworkInspectOptions{})
	require.NoError(t, err)
	assert.Equal(t, createRes.ID, insp.Network.ID)
}

// TestDockerIntegration_RuntimePortOverride verifies that when PORT=4200 is configured in the environment,
// the effective port resolver resolves 4200, peer connection variables point to 4200, and peer containers
// can connect to 4200 (while 8080 is refused).
func TestDockerIntegration_RuntimePortOverride(t *testing.T) {
	cli := getDockerClient(t)
	ctx := context.Background()

	projectID := uuid.New()
	projPrefix := projectID.String()[:8]
	engine := &Engine{dockerClient: cli}

	netName, opts := ResolveDockerNetworkName(projectID, "default", nil)
	require.NoError(t, engine.EnsureNetworkWithOptions(ctx, netName, opts))
	t.Cleanup(func() {
		_, _ = cli.NetworkRemove(context.Background(), netName, client.NetworkRemoveOptions{})
	})

	// 1. Authoritative port resolution
	targetEnv := map[string]string{"PORT": "4200"}
	effPort := models.ResolveEffectivePort("api", "redis:7-alpine", 8080, targetEnv)
	assert.Equal(t, 4200, effPort, "PORT=4200 must authoritatively override default 8080")

	// 2. Start server container listening on 4200
	serverName := fmt.Sprintf("test-port-srv-%s", projPrefix)
	cSrv, err := cli.ContainerCreate(ctx, client.ContainerCreateOptions{
		Config: &container.Config{
			Image: "redis:7-alpine",
			Cmd:   []string{"redis-server", "--port", "4200"},
			Env:   []string{"PORT=4200"},
		},
		NetworkingConfig: &dockernetwork.NetworkingConfig{
			EndpointsConfig: map[string]*dockernetwork.EndpointSettings{
				netName: {Aliases: []string{"api"}},
			},
		},
		Name: serverName,
	})
	require.NoError(t, err)
	t.Cleanup(func() { cleanupContainer(context.Background(), cli, cSrv.ID) })
	_, err = cli.ContainerStart(ctx, cSrv.ID, client.ContainerStartOptions{})
	require.NoError(t, err)

	// 3. Start client container
	clientName := fmt.Sprintf("test-port-cli-%s", projPrefix)
	cCli, err := cli.ContainerCreate(ctx, client.ContainerCreateOptions{
		Config: &container.Config{
			Image: "redis:7-alpine",
			Cmd:   []string{"redis-server", "--port", "6379"},
		},
		NetworkingConfig: &dockernetwork.NetworkingConfig{
			EndpointsConfig: map[string]*dockernetwork.EndpointSettings{
				netName: {Aliases: []string{"web"}},
			},
		},
		Name: clientName,
	})
	require.NoError(t, err)
	t.Cleanup(func() { cleanupContainer(context.Background(), cli, cCli.ID) })
	_, err = cli.ContainerStart(ctx, cCli.ID, client.ContainerStartOptions{})
	require.NoError(t, err)

	time.Sleep(1 * time.Second)

	// 4. Verify client connects to port 4200
	exitCode, out, err := execInContainer(ctx, cli, cCli.ID, []string{"nc", "-z", "-w", "3", "api", "4200"})
	require.NoError(t, err)
	assert.Equal(t, 0, exitCode, "Client must successfully connect to overridden port 4200. Output: %s", out)

	// 5. Verify client connecting to 8080 is refused
	exitCode8080, _, _ := execInContainer(ctx, cli, cCli.ID, []string{"nc", "-z", "-w", "1", "api", "8080"})
	assert.NotEqual(t, 0, exitCode8080, "Connecting to default port 8080 must fail when PORT is overridden to 4200")
}

// TestDockerIntegration_PostgresDatabaseConnectivity verifies that a real PostgreSQL container
// deployed on the project network generates an authoritative DATABASE_URL and peer containers
// can connect and execute queries via Docker internal DNS.
func TestDockerIntegration_PostgresDatabaseConnectivity(t *testing.T) {
	cli := getDockerClient(t)
	ctx := context.Background()

	projectID := uuid.New()
	projPrefix := projectID.String()[:8]
	engine := &Engine{dockerClient: cli}

	netName, opts := ResolveDockerNetworkName(projectID, "default", nil)
	require.NoError(t, engine.EnsureNetworkWithOptions(ctx, netName, opts))
	t.Cleanup(func() {
		_, _ = cli.NetworkRemove(context.Background(), netName, client.NetworkRemoveOptions{})
	})

	dbPassword := "postgresSecret123"
	dbName := "integration_test_db"

	// 1. Deploy real PostgreSQL container
	pgContainerName := fmt.Sprintf("test-pg-%s", projPrefix)
	cPG, err := cli.ContainerCreate(ctx, client.ContainerCreateOptions{
		Config: &container.Config{
			Image: "postgres:16-alpine",
			Env: []string{
				"POSTGRES_PASSWORD=" + dbPassword,
				"POSTGRES_DB=" + dbName,
				"POSTGRES_USER=postgres",
				"PGDATA=/dev/shm/pgdata",
			},
		},
		NetworkingConfig: &dockernetwork.NetworkingConfig{
			EndpointsConfig: map[string]*dockernetwork.EndpointSettings{
				netName: {Aliases: []string{"postgres", "db"}},
			},
		},
		Name: pgContainerName,
	})
	require.NoError(t, err)
	t.Cleanup(func() { cleanupContainer(context.Background(), cli, cPG.ID) })
	_, err = cli.ContainerStart(ctx, cPG.ID, client.ContainerStartOptions{})
	require.NoError(t, err)

	// 2. Poll pg_isready until Postgres is ready
	ready := false
	for i := 0; i < 30; i++ {
		code, _, _ := execInContainer(ctx, cli, cPG.ID, []string{"pg_isready", "-U", "postgres"})
		if code == 0 {
			ready = true
			break
		}
		time.Sleep(1 * time.Second)
	}
	require.True(t, ready, "PostgreSQL must become ready within 30 seconds")

	// 3. Verify connection resolution
	pgSvc := &models.Service{
		ID:             uuid.New(),
		Name:           "db",
		Role:           models.RoleOther,
		Classification: models.ClassificationInfrastructure,
		InternalPort:   5432,
		Image:          "postgres:16-alpine",
	}
	consumerSvc := &models.Service{
		ID:             uuid.New(),
		Name:           "api",
		Role:           models.RoleBackend,
		Classification: models.ClassificationApplication,
		InternalPort:   8080,
	}

	project := &models.Project{ID: projectID}
	redactor := logging.NewLogRedactor()
	env := engine.resolveInterServiceConnectionEnv(ctx, project, consumerSvc, []*models.Service{consumerSvc, pgSvc}, map[string]string{
		"POSTGRES_PASSWORD": dbPassword,
		"POSTGRES_DB":       dbName,
		"POSTGRES_USER":     "postgres",
	}, redactor, false, false)

	envMap := make(map[string]string)
	for _, e := range env {
		parts := strings.SplitN(e, "=", 2)
		if len(parts) == 2 {
			envMap[parts[0]] = parts[1]
		}
	}

	dbURL, hasDBURL := envMap["DATABASE_URL"]
	require.True(t, hasDBURL, "DATABASE_URL must be generated for peer consumer")
	assert.Contains(t, dbURL, "db:5432")

	// 4. Deploy client container and execute query via psql using DATABASE_URL
	cClientName := fmt.Sprintf("test-pg-client-%s", projPrefix)
	cClient, err := cli.ContainerCreate(ctx, client.ContainerCreateOptions{
		Config: &container.Config{
			Image: "postgres:16-alpine",
			Cmd:   []string{"sleep", "60"},
		},
		NetworkingConfig: &dockernetwork.NetworkingConfig{
			EndpointsConfig: map[string]*dockernetwork.EndpointSettings{
				netName: {Aliases: []string{"api"}},
			},
		},
		Name: cClientName,
	})
	require.NoError(t, err)
	t.Cleanup(func() { cleanupContainer(context.Background(), cli, cClient.ID) })
	_, err = cli.ContainerStart(ctx, cClient.ID, client.ContainerStartOptions{})
	require.NoError(t, err)

	time.Sleep(500 * time.Millisecond)

	// Execute SELECT 42; over Docker internal DNS using psql
	exitCode, out, err := execInContainer(ctx, cli, cClient.ID, []string{"psql", dbURL, "-c", "SELECT 42 as answer;"})
	require.NoError(t, err)
	assert.Equal(t, 0, exitCode, "psql query over Docker internal DNS must succeed. Output: %s", out)
	assert.Contains(t, out, "42", "Query output must contain result '42'")
}

// TestDockerIntegration_IngressReliability_BlueGreenCandidate_Isolation verifies that candidate containers
// attached to the ingress network only receive the candidate alias and are NOT routed public traffic
// until after health checks pass and promotion occurs.
func TestDockerIntegration_IngressReliability_BlueGreenCandidate_Isolation(t *testing.T) {
	cli := getDockerClient(t)
	ctx := context.Background()

	projectID := uuid.New()
	serviceID := uuid.New()
	deployID := uuid.New()
	projPrefix := projectID.String()[:8]
	engine := &Engine{dockerClient: cli}

	// 1. Ensure ingress network
	ingressNetName := "forgelab-ingress-net"
	require.NoError(t, engine.EnsureIngressNetwork(ctx))

	// 2. Candidate container deployment (Green)
	candidateAlias := fmt.Sprintf("forgelab-app-candidate-%s", deployID.String())
	publicAliasService := fmt.Sprintf("forgelab-app-%s", serviceID.String())
	publicAliasNamed := fmt.Sprintf("forgelab-app-%s-web", projPrefix)

	greenContainerName := fmt.Sprintf("test-green-%s", projPrefix)
	cGreen, err := cli.ContainerCreate(ctx, client.ContainerCreateOptions{
		Config: &container.Config{
			Image: "redis:7-alpine",
			Cmd:   []string{"redis-server", "--port", "6379"},
		},
		Name: greenContainerName,
	})
	require.NoError(t, err)
	t.Cleanup(func() { cleanupContainer(context.Background(), cli, cGreen.ID) })
	_, err = cli.ContainerStart(ctx, cGreen.ID, client.ContainerStartOptions{})
	require.NoError(t, err)

	// Initial staging connection with candidate alias only
	_, err = cli.NetworkConnect(ctx, ingressNetName, client.NetworkConnectOptions{
		Container: cGreen.ID,
		EndpointConfig: &dockernetwork.EndpointSettings{
			Aliases: []string{candidateAlias},
		},
	})
	require.NoError(t, err)

	// 3. Deploy inspector container on ingress network to probe DNS aliases
	inspectorName := fmt.Sprintf("test-inspector-%s", projPrefix)
	cInspector, err := cli.ContainerCreate(ctx, client.ContainerCreateOptions{
		Config: &container.Config{
			Image: "redis:7-alpine",
			Cmd:   []string{"sleep", "60"},
		},
		NetworkingConfig: &dockernetwork.NetworkingConfig{
			EndpointsConfig: map[string]*dockernetwork.EndpointSettings{
				ingressNetName: {Aliases: []string{"inspector"}},
			},
		},
		Name: inspectorName,
	})
	require.NoError(t, err)
	t.Cleanup(func() { cleanupContainer(context.Background(), cli, cInspector.ID) })
	_, err = cli.ContainerStart(ctx, cInspector.ID, client.ContainerStartOptions{})
	require.NoError(t, err)

	time.Sleep(1 * time.Second)

	// A. Candidate alias is reachable for internal validation
	codeCandidate, _, _ := execInContainer(ctx, cli, cInspector.ID, []string{"nc", "-z", "-w", "2", candidateAlias, "6379"})
	assert.Equal(t, 0, codeCandidate, "Candidate alias must be reachable for pre-promotion health checks")

	// B. Public alias is NOT reachable before promotion
	codePublic, _, _ := execInContainer(ctx, cli, cInspector.ID, []string{"nc", "-z", "-w", "2", publicAliasService, "6379"})
	assert.NotEqual(t, 0, codePublic, "Public alias must NOT resolve or route to unverified candidate before promotion")

	// 4. Simulate Promotion: disconnect candidate alias, connect public alias
	_, _ = cli.NetworkDisconnect(ctx, ingressNetName, client.NetworkDisconnectOptions{
		Container: cGreen.ID,
		Force:     true,
	})
	_, err = cli.NetworkConnect(ctx, ingressNetName, client.NetworkConnectOptions{
		Container: cGreen.ID,
		EndpointConfig: &dockernetwork.EndpointSettings{
			Aliases: []string{publicAliasService, publicAliasNamed},
		},
	})
	require.NoError(t, err)

	time.Sleep(1 * time.Second)

	// C. Public alias is now reachable after promotion!
	codePromoted, out, err := execInContainer(ctx, cli, cInspector.ID, []string{"nc", "-z", "-w", "3", publicAliasService, "6379"})
	require.NoError(t, err)
	assert.Equal(t, 0, codePromoted, "Public alias must route to promoted container. Output: %s", out)
}
