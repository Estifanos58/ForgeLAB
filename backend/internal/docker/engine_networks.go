package docker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/google/uuid"
	"github.com/moby/moby/client"

	"github.com/forgelab/backend/internal/discovery"
)

// IngressNetworkName defines the isolated Docker network name used for ingress data plane traffic.
// Public application services attach to this network to receive external traffic without attaching
// the privileged ForgeLAB control plane to tenant networks.
const IngressNetworkName = "forgelab-ingress-net"

// EnsureIngressNetwork creates the isolated ingress data plane network if it does not already exist.
func (e *Engine) EnsureIngressNetwork(ctx context.Context) error {
	return e.EnsureNetworkWithOptions(ctx, IngressNetworkName, NetworkEnsureOptions{
		Driver: "bridge",
		Labels: map[string]string{
			"forgelab.system":  "ingress",
			"forgelab.network": IngressNetworkName,
		},
	})
}

// NetworkEnsureOptions specifies configuration parameters when ensuring a Docker network.
type NetworkEnsureOptions struct {
	Labels   map[string]string
	Driver   string
	Internal bool
	External bool
}

// EnsureNetwork ensures a Docker network exists with standard bridge driver and provided labels.
func (e *Engine) EnsureNetwork(ctx context.Context, networkName string, labels map[string]string) error {
	return e.EnsureNetworkWithOptions(ctx, networkName, NetworkEnsureOptions{
		Labels: labels,
		Driver: "bridge",
	})
}

// EnsureNetworkWithOptions creates or verifies a Docker network according to declared settings:
// - If External is true: verifies the network already exists; fails if missing.
// - If Internal is true: configures Docker bridge network with Internal: true (isolated from external traffic).
// - Validates existing network driver and isolation settings instead of blindly accepting existing networks.
// - Preserves project labels and handles pool exhaustion self-healing.
func (e *Engine) EnsureNetworkWithOptions(ctx context.Context, networkName string, opts NetworkEnsureOptions) error {
	if e.dockerClient == nil {
		return nil
	}

	driver := opts.Driver
	if driver == "" {
		driver = "bridge"
	}

	// 1. Inspect check and validate driver and isolation settings
	inspectRes, inspectErr := e.dockerClient.NetworkInspect(ctx, networkName, client.NetworkInspectOptions{})
	if inspectErr == nil {
		if driver != "" && inspectRes.Network.Driver != "" && inspectRes.Network.Driver != driver {
			return fmt.Errorf("existing Docker network '%s' driver mismatch: expected '%s', found '%s'", networkName, driver, inspectRes.Network.Driver)
		}
		if inspectRes.Network.Internal != opts.Internal {
			return fmt.Errorf("existing Docker network '%s' isolation mismatch: expected internal=%t, found internal=%t", networkName, opts.Internal, inspectRes.Network.Internal)
		}
		return nil
	}

	// If external network is declared but does not exist in Docker daemon -> must fail!
	if opts.External {
		return fmt.Errorf("external network '%s' not found: %w", networkName, inspectErr)
	}

	// 2. Attempt creation with Driver, Internal, and Labels
	createOpts := client.NetworkCreateOptions{
		Driver:   driver,
		Internal: opts.Internal,
		Labels:   opts.Labels,
	}

	_, err := e.dockerClient.NetworkCreate(ctx, networkName, createOpts)
	if err == nil {
		return nil
	}

	// 3. Handle conflict / already exists (concurrent worker created it)
	errStr := strings.ToLower(err.Error())
	if strings.Contains(errStr, "already exists") || strings.Contains(errStr, "conflict") {
		if inspectRes, inspectErr := e.dockerClient.NetworkInspect(ctx, networkName, client.NetworkInspectOptions{}); inspectErr == nil {
			if driver != "" && inspectRes.Network.Driver != "" && inspectRes.Network.Driver != driver {
				return fmt.Errorf("existing Docker network '%s' driver mismatch: expected '%s', found '%s'", networkName, driver, inspectRes.Network.Driver)
			}
			if inspectRes.Network.Internal != opts.Internal {
				return fmt.Errorf("existing Docker network '%s' isolation mismatch: expected internal=%t, found internal=%t", networkName, opts.Internal, inspectRes.Network.Internal)
			}
			return nil
		}
	}

	// 4. Handle pool exhaustion / overlap: self-heal by pruning orphaned unattached forgelab networks
	if strings.Contains(errStr, "pool") || strings.Contains(errStr, "address") || strings.Contains(errStr, "overlap") {
		slog.Warn("docker network pool exhaustion detected; pruning orphaned networks", "network", networkName, "error", err)
		_ = e.PruneDanglingNetworks(ctx)
		// Retry creation once after pruning
		_, retryErr := e.dockerClient.NetworkCreate(ctx, networkName, createOpts)
		if retryErr == nil {
			slog.Info("successfully created network after pruning orphaned networks", "network", networkName)
			return nil
		}
		if strings.Contains(strings.ToLower(retryErr.Error()), "already exists") || strings.Contains(strings.ToLower(retryErr.Error()), "conflict") {
			if inspectRes, inspectErr := e.dockerClient.NetworkInspect(ctx, networkName, client.NetworkInspectOptions{}); inspectErr == nil {
				if driver != "" && inspectRes.Network.Driver != "" && inspectRes.Network.Driver != driver {
					return fmt.Errorf("existing Docker network '%s' driver mismatch: expected '%s', found '%s'", networkName, driver, inspectRes.Network.Driver)
				}
				if inspectRes.Network.Internal != opts.Internal {
					return fmt.Errorf("existing Docker network '%s' isolation mismatch: expected internal=%t, found internal=%t", networkName, opts.Internal, inspectRes.Network.Internal)
				}
				return nil
			}
		}
		err = retryErr
	}

	return fmt.Errorf("failed to create network '%s': %w", networkName, err)
}

// PruneDanglingNetworks cleans up orphaned ForgeLAB bridge networks that have zero connected containers.
func (e *Engine) PruneDanglingNetworks(ctx context.Context) error {
	if e.dockerClient == nil {
		return nil
	}

	netsRes, err := e.dockerClient.NetworkList(ctx, client.NetworkListOptions{})
	if err != nil {
		return fmt.Errorf("failed to list networks for pruning: %w", err)
	}

	for _, n := range netsRes.Items {
		// Only touch networks created by ForgeLAB
		isForgeLabNet := strings.HasPrefix(n.Name, "forgelab-net-") || (n.Labels != nil && n.Labels["forgelab.project_id"] != "")
		if !isForgeLabNet {
			continue
		}

		// Inspect network to verify no active containers are attached
		insp, inspectErr := e.dockerClient.NetworkInspect(ctx, n.ID, client.NetworkInspectOptions{})
		if inspectErr != nil {
			continue
		}
		if len(insp.Network.Containers) == 0 {
			if _, removeErr := e.dockerClient.NetworkRemove(ctx, n.ID, client.NetworkRemoveOptions{}); removeErr == nil {
				shortID := n.ID
				if len(shortID) > 12 {
					shortID = shortID[:12]
				}
				slog.Info("pruned orphaned forgelab network", "network_id", shortID, "network_name", n.Name)
			}
		}
	}
	return nil
}

// ExtractNetworkConfigMap parses NetworkConfigs from project's deployment plan JSON.
func ExtractNetworkConfigMap(planJSON []byte) map[string]discovery.NetworkConfig {
	res := make(map[string]discovery.NetworkConfig)
	if len(planJSON) == 0 || string(planJSON) == "{}" {
		return res
	}
	var plan discovery.DeploymentPlan
	if err := json.Unmarshal(planJSON, &plan); err == nil {
		for _, nc := range plan.NetworkConfigs {
			res[nc.Name] = nc
		}
	}
	return res
}

// ResolveDockerNetworkName resolves a compose network key (e.g. "", "default", "frontend-net")
// to its authoritative Docker network name and options.
// Normalizes implicit and explicit "default" networks so they map to the same Docker network.
// Preserves custom network isolation, aliases, external networks, and their actual Docker names (name:).
func ResolveDockerNetworkName(projectID uuid.UUID, composeNetName string, netConfigMap map[string]discovery.NetworkConfig) (string, NetworkEnsureOptions) {
	cleanNet := strings.TrimSpace(composeNetName)
	projIDStr := projectID.String()
	shortID := projIDStr
	if len(shortID) > 8 {
		shortID = shortID[:8]
	}

	opts := NetworkEnsureOptions{
		Driver:   "bridge",
		Internal: false,
		External: false,
		Labels: map[string]string{
			"forgelab.project_id": projIDStr,
		},
	}

	if cleanNet == "" || cleanNet == "default" {
		opts.Labels["forgelab.network"] = "default"
		defaultDockerNet := fmt.Sprintf("forgelab-net-%s", projIDStr)
		if nc, exists := netConfigMap["default"]; exists {
			if nc.Driver != "" {
				opts.Driver = nc.Driver
			}
			opts.Internal = nc.Internal
			opts.External = nc.External
			if strings.TrimSpace(nc.DockerName) != "" {
				defaultDockerNet = strings.TrimSpace(nc.DockerName)
			} else if nc.External {
				defaultDockerNet = "default"
			}
		}
		return defaultDockerNet, opts
	}

	opts.Labels["forgelab.network"] = cleanNet
	nc, isDeclared := netConfigMap[cleanNet]
	var dockerNetName string
	if isDeclared {
		if nc.Driver != "" {
			opts.Driver = nc.Driver
		}
		opts.Internal = nc.Internal
		opts.External = nc.External
		if strings.TrimSpace(nc.DockerName) != "" {
			dockerNetName = strings.TrimSpace(nc.DockerName)
		} else if nc.External {
			dockerNetName = cleanNet
		} else {
			dockerNetName = fmt.Sprintf("forgelab-net-%s-%s", shortID, cleanNet)
		}
	} else {
		dockerNetName = fmt.Sprintf("forgelab-net-%s-%s", shortID, cleanNet)
	}

	return dockerNetName, opts
}

// GetEffectiveDockerNetworks resolves all declared networks for a service to their actual Docker network names.
// If service has no declared networks, it returns the normalized default project network.
func GetEffectiveDockerNetworks(projectID uuid.UUID, serviceNetworks []string, netConfigMap map[string]discovery.NetworkConfig) []string {
	if len(serviceNetworks) == 0 {
		defaultNet, _ := ResolveDockerNetworkName(projectID, "default", netConfigMap)
		return []string{defaultNet}
	}

	seen := make(map[string]bool)
	var result []string
	for _, net := range serviceNetworks {
		dockerNet, _ := ResolveDockerNetworkName(projectID, net, netConfigMap)
		if !seen[dockerNet] {
			seen[dockerNet] = true
			result = append(result, dockerNet)
		}
	}
	return result
}

// DoServicesShareNetwork checks if two services share at least one effective Docker network.
func DoServicesShareNetwork(projectID uuid.UUID, s1Nets, s2Nets []string, netConfigMap map[string]discovery.NetworkConfig) bool {
	eff1 := GetEffectiveDockerNetworks(projectID, s1Nets, netConfigMap)
	eff2 := GetEffectiveDockerNetworks(projectID, s2Nets, netConfigMap)

	set2 := make(map[string]bool, len(eff2))
	for _, n := range eff2 {
		set2[n] = true
	}
	for _, n := range eff1 {
		if set2[n] {
			return true
		}
	}
	return false
}
