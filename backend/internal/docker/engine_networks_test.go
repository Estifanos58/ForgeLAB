package docker

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/forgelab/backend/internal/discovery"
)

func TestResolveDockerNetworkName_ImplicitAndExplicitDefault(t *testing.T) {
	projID := uuid.New()
	netConfigMap := make(map[string]discovery.NetworkConfig)

	// 1. Implicit default (empty string) maps to forgelab-net-<projID>
	net1, opts1 := ResolveDockerNetworkName(projID, "", netConfigMap)
	assert.Equal(t, "forgelab-net-"+projID.String(), net1)
	assert.Equal(t, "bridge", opts1.Driver)
	assert.False(t, opts1.Internal)

	// 2. Explicit default maps to same forgelab-net-<projID>
	net2, opts2 := ResolveDockerNetworkName(projID, "default", netConfigMap)
	assert.Equal(t, net1, net2, "implicit and explicit default must map to the same Docker network")
	assert.Equal(t, opts1.Driver, opts2.Driver)

	// 3. Top-level declared default with custom name:
	netConfigMap["default"] = discovery.NetworkConfig{
		Name:       "default",
		DockerName: "custom_shared_net",
		Driver:     "bridge",
	}
	net3, _ := ResolveDockerNetworkName(projID, "", netConfigMap)
	net4, _ := ResolveDockerNetworkName(projID, "default", netConfigMap)
	assert.Equal(t, "custom_shared_net", net3)
	assert.Equal(t, "custom_shared_net", net4)
	assert.Equal(t, net3, net4, "both implicit and explicit default must adopt the custom DockerName")
}

func TestResolveDockerNetworkName_CustomAndExternalNetworks(t *testing.T) {
	projID := uuid.New()
	netConfigMap := map[string]discovery.NetworkConfig{
		"frontend-net": {
			Name:   "frontend-net",
			Driver: "bridge",
		},
		"backend-net": {
			Name:       "backend-net",
			DockerName: "production-backend-mesh",
		},
		"external-corp-net": {
			Name:     "external-corp-net",
			External: true,
		},
	}

	// Custom network without custom name
	net1, opts1 := ResolveDockerNetworkName(projID, "frontend-net", netConfigMap)
	assert.Equal(t, "forgelab-net-"+projID.String()[:8]+"-frontend-net", net1)
	assert.False(t, opts1.External)

	// Custom network with explicit name:
	net2, opts2 := ResolveDockerNetworkName(projID, "backend-net", netConfigMap)
	assert.Equal(t, "production-backend-mesh", net2)
	assert.False(t, opts2.External)

	// External network preserves actual name
	net3, opts3 := ResolveDockerNetworkName(projID, "external-corp-net", netConfigMap)
	assert.Equal(t, "external-corp-net", net3)
	assert.True(t, opts3.External)
}

func TestDoServicesShareNetwork(t *testing.T) {
	projID := uuid.New()
	netConfigMap := map[string]discovery.NetworkConfig{
		"custom-shared": {Name: "custom-shared"},
		"isolated-a":    {Name: "isolated-a"},
		"isolated-b":    {Name: "isolated-b"},
	}

	// 1. Implicit default and explicit default share network
	assert.True(t, DoServicesShareNetwork(projID, []string{}, []string{"default"}, netConfigMap))
	assert.True(t, DoServicesShareNetwork(projID, []string{"default"}, []string{}, netConfigMap))
	assert.True(t, DoServicesShareNetwork(projID, []string{}, []string{}, netConfigMap))

	// 2. Services sharing a custom network
	assert.True(t, DoServicesShareNetwork(projID, []string{"custom-shared"}, []string{"custom-shared"}, netConfigMap))
	assert.True(t, DoServicesShareNetwork(projID, []string{"isolated-a", "custom-shared"}, []string{"custom-shared", "isolated-b"}, netConfigMap))

	// 3. Isolated networks do not share
	assert.False(t, DoServicesShareNetwork(projID, []string{"isolated-a"}, []string{"isolated-b"}, netConfigMap))
	assert.False(t, DoServicesShareNetwork(projID, []string{}, []string{"isolated-b"}, netConfigMap))
	assert.False(t, DoServicesShareNetwork(projID, []string{"isolated-a"}, []string{"default"}, netConfigMap))
}

func TestEnsureNetworkWithOptions_DriverAndIsolationValidation(t *testing.T) {
	// Mock Docker daemon returning network with driver "overlay" and internal=false
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/v1.41/networks/test-mismatch-net" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{
				"Id": "net-id-123",
				"Name": "test-mismatch-net",
				"Driver": "overlay",
				"Internal": false
			}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	})

	cli, cleanup := newDirectTestDockerClient(t, handler)
	defer cleanup()

	eng := &Engine{dockerClient: cli}
	ctx := context.Background()

	// 1. Driver mismatch should fail
	err := eng.EnsureNetworkWithOptions(ctx, "test-mismatch-net", NetworkEnsureOptions{
		Driver:   "bridge",
		Internal: false,
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "driver mismatch")

	// 2. Isolation mismatch should fail
	err = eng.EnsureNetworkWithOptions(ctx, "test-mismatch-net", NetworkEnsureOptions{
		Driver:   "overlay",
		Internal: true, // Expected internal=true, but found internal=false
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "isolation mismatch")

	// 3. Matching configuration succeeds
	err = eng.EnsureNetworkWithOptions(ctx, "test-mismatch-net", NetworkEnsureOptions{
		Driver:   "overlay",
		Internal: false,
	})
	require.NoError(t, err)
}
