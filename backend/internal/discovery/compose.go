package discovery

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"gopkg.in/yaml.v3"

	"github.com/forgelab/backend/internal/envparser"
	"github.com/forgelab/backend/internal/models"
)

var composeFilenames = []string{
	"compose.yaml",
	"compose.yml",
	"docker-compose.yaml",
	"docker-compose.yml",
}

// FindComposeFile checks if any standard Compose file exists in the directory.
func FindComposeFile(dir string) (string, bool) {
	for _, fn := range composeFilenames {
		p := filepath.Join(dir, fn)
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p, true
		}
	}
	return "", false
}

// RawComposeData holds the top-level structure of a docker-compose / compose file
type RawComposeData struct {
	Version  string                       `yaml:"version"`
	Services map[string]RawComposeService `yaml:"services"`
	Networks map[string]RawComposeNetwork `yaml:"networks"`
	Volumes  map[string]interface{}       `yaml:"volumes"`
	Secrets  map[string]interface{}       `yaml:"secrets"`
	Configs  map[string]interface{}       `yaml:"configs"`
}

type RawComposeNetwork struct {
	Driver   string      `yaml:"driver"`
	Internal bool        `yaml:"internal"`
	External interface{} `yaml:"external"`
	Name     string      `yaml:"name"`
}

type RawComposeService struct {
	Image       string                 `yaml:"image"`
	Build       interface{}            `yaml:"build"` // string or map
	Ports       []interface{}          `yaml:"ports"` // strings or ints or maps
	Expose      []interface{}          `yaml:"expose"`
	Environment interface{}            `yaml:"environment"` // map[string]interface{} or []interface{}
	EnvFile     interface{}            `yaml:"env_file"`    // string or []interface{}
	DependsOn   interface{}            `yaml:"depends_on"`  // []interface{} or map[string]interface{}
	Volumes     []interface{}          `yaml:"volumes"`
	Networks    interface{}            `yaml:"networks"`
	Command     interface{}            `yaml:"command"`
	HealthCheck *RawComposeHealthCheck `yaml:"healthcheck"`
	Restart     string                 `yaml:"restart"`
	Profiles    []string               `yaml:"profiles"`
	Deploy      interface{}            `yaml:"deploy"`
	Extends     interface{}            `yaml:"extends"`
	Privileged  bool                   `yaml:"privileged"`
	CapAdd      []string               `yaml:"cap_add"`
	User        string                 `yaml:"user"`
	Ipc         string                 `yaml:"ipc"`
	Pid         string                 `yaml:"pid"`
	NetworkMode string                 `yaml:"network_mode"`
}

type RawComposeHealthCheck struct {
	Test        interface{} `yaml:"test"` // string or []interface{}
	Interval    string      `yaml:"interval"`
	Timeout     string      `yaml:"timeout"`
	Retries     int         `yaml:"retries"`
	StartPeriod string      `yaml:"start_period"`
	Disable     bool        `yaml:"disable"`
}

func inferInfrastructureDefaultPort(name, image string) int {
	lowerImg := strings.ToLower(image)
	lowerName := strings.ToLower(name)
	switch {
	case strings.Contains(lowerImg, "mongo") || strings.Contains(lowerName, "mongo"):
		return 27017
	case strings.Contains(lowerImg, "postgres") || strings.Contains(lowerName, "postgres"):
		return 5432
	case strings.Contains(lowerImg, "mysql") || strings.Contains(lowerName, "mysql") ||
		strings.Contains(lowerImg, "mariadb") || strings.Contains(lowerName, "mariadb"):
		return 3306
	case strings.Contains(lowerImg, "redis") || strings.Contains(lowerName, "redis") ||
		strings.Contains(lowerImg, "valkey") || strings.Contains(lowerName, "valkey"):
		return 6379
	case strings.Contains(lowerImg, "rabbitmq") || strings.Contains(lowerName, "rabbitmq"):
		return 5672
	case strings.Contains(lowerImg, "memcached") || strings.Contains(lowerName, "memcached"):
		return 11211
	case strings.Contains(lowerImg, "minio") || strings.Contains(lowerName, "minio"):
		return 9000
	case strings.Contains(lowerImg, "elasticsearch") || strings.Contains(lowerName, "elasticsearch") ||
		strings.Contains(lowerImg, "opensearch") || strings.Contains(lowerName, "opensearch"):
		return 9200
	case strings.Contains(lowerImg, "clickhouse") || strings.Contains(lowerName, "clickhouse"):
		return 8123
	case strings.Contains(lowerImg, "kafka") || strings.Contains(lowerName, "kafka"):
		return 9092
	case strings.Contains(lowerImg, "nats") || strings.Contains(lowerName, "nats"):
		return 4222
	default:
		return 8080
	}
}

// ParseComposeFile parses a compose file into DiscoveredServices and DiscoveredTopology
func ParseComposeFile(filePath, repoRoot string) (*DiscoveredTopology, []DiscoveredService, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read compose file: %w", err)
	}

	composeDir := filepath.Dir(filePath)
	envHierarchy := envparser.LoadEnvHierarchy(repoRoot, composeDir)
	lookup := func(k string) (string, bool) {
		if val, ok := envHierarchy[k]; ok {
			return val, true
		}
		return os.LookupEnv(k)
	}

	expandedData, err := envparser.ExpandComposeVariables(string(data), lookup, false)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to expand compose variables: %w", err)
	}

	var raw RawComposeData
	if err := yaml.Unmarshal([]byte(expandedData), &raw); err != nil {
		return nil, nil, fmt.Errorf("failed to parse compose YAML: %w", err)
	}

	if len(raw.Services) == 0 {
		return nil, nil, fmt.Errorf("compose file contains no services")
	}

	relComposePath, _ := filepath.Rel(repoRoot, filePath)
	if relComposePath == "" {
		relComposePath = filepath.Base(filePath)
	}

	// 1. Extract networks
	var networks []NetworkConfig
	for netName, netCfg := range raw.Networks {
		isExt := false
		dockerName := strings.TrimSpace(netCfg.Name)
		if netCfg.External != nil {
			switch ext := netCfg.External.(type) {
			case bool:
				isExt = ext
			case map[string]interface{}:
				isExt = true
				if n, ok := ext["name"].(string); ok && strings.TrimSpace(n) != "" {
					dockerName = strings.TrimSpace(n)
				}
			default:
				isExt = true
			}
		}
		networks = append(networks, NetworkConfig{
			Name:       netName,
			DockerName: dockerName,
			Driver:     netCfg.Driver,
			Internal:   netCfg.Internal,
			External:   isExt,
		})
	}
	if len(networks) == 0 {
		networks = append(networks, NetworkConfig{
			Name:   "default",
			Driver: "bridge",
		})
	}

	// 2. Extract declared named volumes
	var declaredVolumes []string
	for volName := range raw.Volumes {
		declaredVolumes = append(declaredVolumes, volName)
	}
	sort.Strings(declaredVolumes)

	// 3. Extract and classify services
	var services []DiscoveredService
	declaredVolMap := make(map[string]bool)
	for _, v := range declaredVolumes {
		declaredVolMap[v] = true
	}

	// Deterministic service ordering
	svcNames := make([]string, 0, len(raw.Services))
	for name := range raw.Services {
		svcNames = append(svcNames, name)
	}
	sort.Strings(svcNames)

	var warnings []string
	if len(raw.Secrets) > 0 {
		warnings = append(warnings, "Compose top-level 'secrets' is unsupported; inject secrets via ForgeLAB Environment Variables")
	}
	if len(raw.Configs) > 0 {
		warnings = append(warnings, "Compose top-level 'configs' is unsupported in ForgeLAB")
	}

	for _, name := range svcNames {
		rawSvc := raw.Services[name]
		if len(rawSvc.Profiles) > 0 {
			warnings = append(warnings, fmt.Sprintf("Service '%s': 'profiles' is unsupported; ForgeLAB deploys declared services in DAG tiers", name))
		}
		if rawSvc.Deploy != nil {
			warnings = append(warnings, fmt.Sprintf("Service '%s': 'deploy' specification is unsupported; single container instances run under ForgeLAB", name))
		}
		if rawSvc.Extends != nil {
			warnings = append(warnings, fmt.Sprintf("Service '%s': 'extends' is unsupported", name))
		}
		if rawSvc.Privileged {
			warnings = append(warnings, fmt.Sprintf("Service '%s': 'privileged: true' is rejected by security policy and will run unprivileged", name))
		}
		if len(rawSvc.CapAdd) > 0 {
			warnings = append(warnings, fmt.Sprintf("Service '%s': capabilities in 'cap_add' are restricted by ForgeLAB security policy", name))
		}
		if rawSvc.Ipc != "" || rawSvc.Pid != "" {
			warnings = append(warnings, fmt.Sprintf("Service '%s': host namespace sharing ('ipc'/'pid') is unsupported", name))
		}
		if strings.EqualFold(rawSvc.NetworkMode, "host") {
			warnings = append(warnings, fmt.Sprintf("Service '%s': host networking is rejected; service will run on isolated project bridge network", name))
		}
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(rawSvc.NetworkMode)), "container:") || strings.HasPrefix(strings.ToLower(strings.TrimSpace(rawSvc.NetworkMode)), "service:") {
			warnings = append(warnings, fmt.Sprintf("Service '%s': container network sharing is rejected; service will run on isolated project bridge network", name))
		}
		svc := parseComposeService(name, rawSvc, repoRoot, composeDir, declaredVolMap, lookup)
		services = append(services, svc)
	}

	reqVars := envparser.FindRequiredVariables(string(data))
	for varName, msg := range reqVars {
		if val, ok := lookup(varName); !ok || val == "" {
			warnings = append(warnings, fmt.Sprintf("Required environment variable '%s' is not set (%s)", varName, msg))
		}
	}

	// Link services that share an image with another service that defines a build context/Dockerfile.
	// For example: migrate defines image: forgelab-backend:latest without build:,
	// while backend defines image: forgelab-backend:latest with build: context: ./backend, dockerfile: Dockerfile.
	// Migrate must share the build context and artifact as backend instead of assuming the image exists in an external registry.
	imageBuildMap := make(map[string]DiscoveredService)
	for _, s := range services {
		if s.Image != "" && (s.BuildStrategy == models.BuildStrategyDockerfile || s.DockerfilePath != "") {
			imageBuildMap[s.Image] = s
		}
	}

	for i := range services {
		s := &services[i]
		if s.Image != "" && (s.BuildStrategy == "image" || s.BuildStrategy == models.BuildStrategyImage) {
			if buildSvc, ok := imageBuildMap[s.Image]; ok {
				s.BuildStrategy = models.BuildStrategyDockerfile
				s.BuildContext = buildSvc.BuildContext
				s.DockerfilePath = buildSvc.DockerfilePath
				s.SourcePath = buildSvc.SourcePath

				// Update candidates
				s.BuildCandidates = []models.BuildCandidate{
					{
						ID:              "dockerfile",
						Strategy:        models.BuildStrategyDockerfile,
						Name:            fmt.Sprintf("Shared Build Artifact: %s", s.Image),
						Description:     fmt.Sprintf("Build using %s in %s (shared with %s)", s.DockerfilePath, s.BuildContext, buildSvc.Name),
						Confidence:      0.95,
						DockerfilePath:  s.DockerfilePath,
						SuggestedPort:   s.InternalPort,
						HealthStrategy:  s.HealthStrategy,
						HealthCheckPath: s.HealthCheckPath,
					},
				}
			}
		}
	}

	topology := &DiscoveredTopology{
		Type:            TopologyCompose,
		ComposeFilePath: filepath.ToSlash(relComposePath),
		Networks:        networks,
		Volumes:         declaredVolumes,
		EnvFiles:        discoverEnvFiles(repoRoot),
		Warnings:        warnings,
	}

	return topology, services, nil
}

func parseComposeService(name string, raw RawComposeService, repoRoot, composeDir string, declaredVolumes map[string]bool, lookup func(string) (string, bool)) DiscoveredService {
	classification := ClassifyService(name, raw.Image, raw.Command, raw.Restart)
	role := inferComposeRole(name, classification, raw)

	buildStrategy := StrategyAuto
	dockerfilePath := ""
	buildContext := "."
	sourcePath := "."
	var buildCmd, startCmd string

	if raw.Build != nil {
		dockerfilePath = "Dockerfile"
		rawBuildContext := "."
		switch b := raw.Build.(type) {
		case string:
			rawBuildContext = b
			buildStrategy = models.BuildStrategyDockerfile
		case map[string]interface{}:
			if ctxVal, ok := b["context"].(string); ok && ctxVal != "" {
				rawBuildContext = ctxVal
			}
			if dfVal, ok := b["dockerfile"].(string); ok && dfVal != "" {
				dockerfilePath = dfVal
			}
			buildStrategy = models.BuildStrategyDockerfile
		}

		// Resolve absolute build context from composeDir and compute relative path to repoRoot
		absCtx := filepath.Clean(filepath.Join(composeDir, filepath.FromSlash(rawBuildContext)))
		relToRepo, err := filepath.Rel(repoRoot, absCtx)
		if err == nil && !strings.HasPrefix(relToRepo, "..") {
			buildContext = filepath.ToSlash(relToRepo)
			sourcePath = filepath.ToSlash(relToRepo)
		} else {
			buildContext = filepath.ToSlash(rawBuildContext)
			sourcePath = filepath.ToSlash(rawBuildContext)
		}

		// Dockerfile path is relative to the build context
		cleanDF := filepath.ToSlash(filepath.Clean(filepath.FromSlash(dockerfilePath)))
		if strings.HasPrefix(cleanDF, "/") || strings.HasPrefix(cleanDF, "\\") {
			cleanDF = strings.TrimLeft(cleanDF, "/\\")
		}
		dockerfilePath = cleanDF
	} else if raw.Image != "" {
		buildStrategy = "image"
		dockerfilePath = ""
	}

	// Parse ports
	internalPort, hostPort, publicExposed := parsePorts(raw.Ports, raw.Expose, classification, role, name, raw.Image)

	// Parse healthcheck
	healthCheck := parseHealthCheck(raw.HealthCheck, internalPort)

	// Parse depends_on
	dependsOn, depConditions := parseDependsOn(raw.DependsOn)

	// Parse volumes
	volumes := parseVolumes(raw.Volumes, declaredVolumes, repoRoot, composeDir)

	// Parse networks and aliases
	networks, networkAliases := parseServiceNetworks(raw.Networks)

	// Parse environment & env_files (explicit environment overrides env_file)
	explicitEnvVars := parseEnvironment(raw.Environment, name, lookup)
	envFileVars := parseEnvFiles(raw.EnvFile, repoRoot, composeDir, name)
	envVars := mergeEnvironment(envFileVars, explicitEnvVars)

	// If ports didn't explicitly specify internalPort, or if internalPort is 8080, check if PORT was declared in env
	if internalPort <= 0 || internalPort == 8080 {
		for _, env := range envVars {
			if env.Key == "PORT" {
				if p, err := strconv.Atoi(strings.TrimSpace(env.RawValue)); err == nil && p > 0 && p <= 65535 {
					internalPort = p
					break
				}
			}
		}
	}

	// Commands
	if raw.Command != nil {
		switch c := raw.Command.(type) {
		case string:
			startCmd = envparser.UnescapeDoubleDollar(c)
		case []interface{}:
			var parts []string
			for _, p := range c {
				parts = append(parts, envparser.UnescapeDoubleDollar(fmt.Sprintf("%v", p)))
			}
			startCmd = strings.Join(parts, " ")
		}
	}

	// Resource configuration
	resConfig := models.DefaultResourceConfig()
	if classification == ClassificationInfrastructure {
		resConfig.MemoryMB = 512
		resConfig.CpuMillicores = 1000
	}

	// Build candidates
	var candidates []models.BuildCandidate
	if buildStrategy == "image" {
		candidates = append(candidates, models.BuildCandidate{
			ID:              "image",
			Strategy:        "image",
			Name:            fmt.Sprintf("Docker Image: %s", raw.Image),
			Description:     fmt.Sprintf("Run pre-built image %s directly", raw.Image),
			Confidence:      1.0,
			SuggestedPort:   internalPort,
			HealthStrategy:  healthCheck.Strategy,
			HealthCheckPath: healthCheck.Path,
		})
	} else {
		candidates = append(candidates, models.BuildCandidate{
			ID:              "dockerfile",
			Strategy:        models.BuildStrategyDockerfile,
			Name:            "Compose Build Context",
			Description:     fmt.Sprintf("Build using %s in %s", dockerfilePath, buildContext),
			Confidence:      0.95,
			DockerfilePath:  dockerfilePath,
			SuggestedPort:   internalPort,
			HealthStrategy:  healthCheck.Strategy,
			HealthCheckPath: healthCheck.Path,
		})
	}

	healthEnabled := healthCheck.Strategy != models.HealthStrategyNone && healthCheck.Strategy != "none"

	return DiscoveredService{
		Name:                name,
		Role:                role,
		Classification:      classification,
		SourcePath:          sourcePath,
		Runtime:             "compose",
		RuntimeType:         inferRuntimeType(name, raw.Image, classification),
		Framework:           inferFramework(name, raw.Image, classification),
		PackageManager:      "",
		BuildStrategy:       buildStrategy,
		Image:               raw.Image,
		BuildCandidates:     candidates,
		BuildCommand:        buildCmd,
		StartCommand:        startCmd,
		DockerfilePath:      dockerfilePath,
		BuildContext:        buildContext,
		InternalPort:        internalPort,
		HostPort:            hostPort,
		PublicExposed:       publicExposed,
		HealthCheck:         healthCheck,
		HealthStrategy:      healthCheck.Strategy,
		HealthCheckPath:     healthCheck.Path,
		HealthCheckEnabled:  healthEnabled,
		DependsOn:           dependsOn,
		DependsOnConditions: depConditions,
		Volumes:             volumes,
		Networks:            networks,
		NetworkAliases:      networkAliases,
		Environment:         envVars,
		ResourceConfig:      resConfig,
		User:                strings.TrimSpace(raw.User),
	}
}

// ClassifyService identifies whether a service is application, worker, infrastructure, or job.
func ClassifyService(name, image string, command interface{}, restart string) string {
	lowerName := strings.ToLower(name)
	lowerImage := strings.ToLower(image)
	cmdStr := fmt.Sprintf("%v", command)
	lowerCmd := strings.ToLower(cmdStr)

	// 1. Infrastructure checks
	infraKeywords := []string{
		"postgres", "mysql", "mariadb", "redis", "mongodb", "mongo", "memcached",
		"rabbitmq", "elasticsearch", "opensearch", "minio", "vault", "kafka",
		"zookeeper", "etcd", "consul", "cockroach", "clickhouse", "influxdb",
		"nats", "localstack", "jaeger", "prometheus", "grafana", "mailhog", "smtp",
	}
	for _, kw := range infraKeywords {
		if strings.Contains(lowerImage, kw) || lowerName == kw || strings.HasPrefix(lowerName, kw+"-") || strings.HasSuffix(lowerName, "-"+kw) {
			return ClassificationInfrastructure
		}
	}
	if lowerName == "db" || lowerName == "database" || lowerName == "cache" || lowerName == "mq" || lowerName == "queue" {
		return ClassificationInfrastructure
	}

	// 2. Job checks (one-off tasks, database migrations, seeds)
	if strings.Contains(lowerName, "migrate") || strings.Contains(lowerName, "migration") ||
		strings.Contains(lowerName, "seed") || strings.Contains(lowerName, "setup") ||
		strings.EqualFold(restart, "no") || strings.EqualFold(restart, "never") {
		return ClassificationJob
	}

	// 3. Worker checks
	if strings.Contains(lowerName, "worker") || strings.Contains(lowerName, "celery") ||
		strings.Contains(lowerName, "consumer") || strings.Contains(lowerName, "sidekiq") ||
		strings.Contains(lowerName, "cron") || strings.Contains(lowerCmd, "worker") ||
		strings.Contains(lowerCmd, "celery") || strings.Contains(lowerCmd, "sidekiq") {
		return ClassificationWorker
	}

	// Default
	return ClassificationApplication
}

func inferComposeRole(name string, classification string, raw RawComposeService) string {
	if classification == ClassificationInfrastructure {
		return models.RoleOther
	}
	if classification == ClassificationWorker {
		return models.RoleWorker
	}

	lower := strings.ToLower(name)
	if strings.Contains(lower, "frontend") || strings.Contains(lower, "client") ||
		strings.Contains(lower, "web") || strings.Contains(lower, "ui") {
		return models.RoleFrontend
	}
	if strings.Contains(lower, "backend") || strings.Contains(lower, "api") ||
		strings.Contains(lower, "server") || strings.Contains(lower, "service") {
		return models.RoleBackend
	}

	return models.RoleOther
}

func inferRuntimeType(name, image, classification string) string {
	if classification == ClassificationInfrastructure {
		for _, kw := range []string{"postgres", "mysql", "redis", "mongo", "rabbitmq", "minio"} {
			if strings.Contains(strings.ToLower(image), kw) || strings.Contains(strings.ToLower(name), kw) {
				return kw
			}
		}
		return "infrastructure"
	}
	return "generic"
}

func inferFramework(name, image, classification string) string {
	if classification == ClassificationInfrastructure {
		return "Infrastructure (" + image + ")"
	}
	return "Docker Compose Service"
}

func parseComposePortEntry(entry interface{}) (intPort int, hPort *int, ok bool) {
	switch v := entry.(type) {
	case int:
		if v > 0 {
			return v, nil, true
		}
	case string:
		s := strings.TrimSpace(v)
		if idx := strings.Index(s, "/"); idx != -1 {
			s = s[:idx]
		}
		parts := strings.Split(s, ":")
		switch len(parts) {
		case 1:
			if num, err := strconv.Atoi(parts[0]); err == nil && num > 0 {
				return num, nil, true
			}
		case 2:
			hp, err1 := strconv.Atoi(parts[0])
			ip, err2 := strconv.Atoi(parts[1])
			if err2 == nil && ip > 0 {
				if err1 == nil && hp > 0 {
					return ip, &hp, true
				}
				return ip, nil, true
			}
		case 3:
			hp, err1 := strconv.Atoi(parts[1])
			ip, err2 := strconv.Atoi(parts[2])
			if err2 == nil && ip > 0 {
				if err1 == nil && hp > 0 {
					return ip, &hp, true
				}
				return ip, nil, true
			}
		}
	case map[string]interface{}:
		target, _ := v["target"].(int)
		published, _ := v["published"].(int)
		if target > 0 {
			if published > 0 {
				return target, &published, true
			}
			return target, nil, true
		}
	}
	return 0, nil, false
}

func parsePorts(ports []interface{}, expose []interface{}, classification, role, name, image string) (internalPort int, hostPort *int, publicExposed bool) {
	internalPort = 8080
	if classification == ClassificationInfrastructure {
		if defPort := inferInfrastructureDefaultPort(name, image); defPort > 0 {
			internalPort = defPort
		}
	}

	for _, p := range ports {
		if ip, hp, ok := parseComposePortEntry(p); ok {
			if ip > 0 {
				internalPort = ip
			}
			if hp != nil && *hp > 0 {
				hostPort = hp
				publicExposed = true
			}
			break
		}
	}

	if internalPort == 8080 && classification != ClassificationInfrastructure {
		for _, e := range expose {
			if ip, _, ok := parseComposePortEntry(e); ok && ip > 0 {
				internalPort = ip
				break
			}
		}
	} else if classification == ClassificationInfrastructure {
		// If explicit expose port is defined, prioritize it
		for _, e := range expose {
			if ip, _, ok := parseComposePortEntry(e); ok && ip > 0 {
				internalPort = ip
				break
			}
		}
	}

	// By default, frontends or public applications are exposed; infrastructure and workers are internal
	if classification == ClassificationApplication && (role == models.RoleFrontend || strings.Contains(role, "web")) {
		publicExposed = true
	} else if classification == ClassificationInfrastructure || classification == ClassificationWorker || classification == ClassificationJob {
		publicExposed = false
	}

	return
}

func parseHealthCheck(hc *RawComposeHealthCheck, internalPort int) HealthCheckConfig {
	if hc == nil {
		return HealthCheckConfig{
			Strategy: models.HealthStrategyAuto,
			Path:     "/",
			Port:     internalPort,
		}
	}

	if hc.Disable {
		return HealthCheckConfig{
			Strategy: models.HealthStrategyNone,
			Path:     "/",
			Port:     internalPort,
			Test:     []string{"NONE"},
		}
	}

	var testCmd []string
	switch t := hc.Test.(type) {
	case string:
		testCmd = []string{"CMD-SHELL", envparser.UnescapeDoubleDollar(t)}
	case []interface{}:
		for _, item := range t {
			testCmd = append(testCmd, envparser.UnescapeDoubleDollar(fmt.Sprintf("%v", item)))
		}
	}

	interval := parseDurationSeconds(hc.Interval, 10)
	timeout := parseDurationSeconds(hc.Timeout, 5)
	startPeriod := parseDurationSeconds(hc.StartPeriod, 0)
	retries := hc.Retries
	if retries <= 0 {
		retries = 3
	}

	strat := "docker"
	if len(testCmd) == 0 {
		strat = models.HealthStrategyAuto
	} else if len(testCmd) == 1 && strings.EqualFold(testCmd[0], "none") {
		strat = models.HealthStrategyNone
	}

	return HealthCheckConfig{
		Strategy:           strat,
		Path:               "/",
		Port:               internalPort,
		Test:               testCmd,
		IntervalSeconds:    interval,
		TimeoutSeconds:     timeout,
		Retries:            retries,
		StartPeriodSeconds: startPeriod,
	}
}

func parseDurationSeconds(s string, defaultSec int) int {
	if s == "" {
		return defaultSec
	}
	d, err := time.ParseDuration(s)
	if err == nil && d > 0 {
		return int(d.Seconds())
	}
	return defaultSec
}

func parseDependsOn(dep interface{}) ([]string, map[string]string) {
	var result []string
	conditions := make(map[string]string)
	if dep == nil {
		return result, conditions
	}

	switch d := dep.(type) {
	case []interface{}:
		for _, item := range d {
			if s, ok := item.(string); ok && s != "" {
				result = append(result, s)
				conditions[s] = "service_started"
			}
		}
	case map[string]interface{}:
		for k, v := range d {
			result = append(result, k)
			cond := "service_started"
			if m, ok := v.(map[string]interface{}); ok {
				if c, ok := m["condition"].(string); ok && c != "" {
					cond = c
				}
			}
			conditions[k] = cond
		}
	}
	sort.Strings(result)
	return result, conditions
}

func splitComposeVolumeSpec(spec string) (source, target, mode string) {
	s := strings.TrimSpace(spec)
	if s == "" {
		return "", "", ""
	}

	start := 0
	if len(s) >= 3 && unicode.IsLetter(rune(s[0])) && s[1] == ':' && (s[2] == '\\' || s[2] == '/') {
		start = 2
	}

	firstColon := strings.Index(s[start:], ":")
	if firstColon == -1 {
		return s, "", ""
	}
	actualFirstColon := start + firstColon

	source = s[:actualFirstColon]
	rest := s[actualFirstColon+1:]

	secondColon := strings.Index(rest, ":")
	if secondColon == -1 {
		return source, rest, ""
	}

	return source, rest[:secondColon], rest[secondColon+1:]
}

func isNamedComposeVolume(source string, declaredVolumes map[string]bool) bool {
	if declaredVolumes != nil && declaredVolumes[source] {
		return true
	}
	if strings.HasPrefix(source, ".") || strings.HasPrefix(source, "/") || strings.HasPrefix(source, "\\") || strings.HasPrefix(source, "~") {
		return false
	}
	if len(source) >= 2 && unicode.IsLetter(rune(source[0])) && source[1] == ':' {
		return false
	}
	if strings.Contains(source, "/") || strings.Contains(source, "\\") {
		return false
	}
	return true
}

func normalizeRelativeComposeBind(source, repoRoot, composeDir string) string {
	if filepath.IsAbs(source) {
		return source
	}
	if len(source) >= 2 && unicode.IsLetter(rune(source[0])) && source[1] == ':' {
		return source
	}
	if strings.HasPrefix(source, "/") || strings.HasPrefix(source, "\\") {
		return source
	}

	hadDotSlash := strings.HasPrefix(source, "./") || strings.HasPrefix(source, ".\\")

	if composeDir != "" {
		absSource := filepath.Clean(filepath.Join(composeDir, filepath.FromSlash(source)))
		if repoRoot != "" {
			relToRepo, err := filepath.Rel(repoRoot, absSource)
			if err == nil && !strings.HasPrefix(relToRepo, "..") && relToRepo != ".." {
				res := filepath.ToSlash(relToRepo)
				if hadDotSlash && !strings.HasPrefix(res, "./") && res != "." {
					return "./" + res
				}
				return res
			}
		}
		clean := filepath.ToSlash(filepath.Clean(source))
		if hadDotSlash && !strings.HasPrefix(clean, "./") && clean != "." {
			return "./" + clean
		}
		return clean
	}
	clean := filepath.ToSlash(filepath.Clean(source))
	if clean == "" || clean == "." {
		return "."
	}
	if hadDotSlash && !strings.HasPrefix(clean, "./") {
		return "./" + clean
	}
	return clean
}

func parseVolumes(vols []interface{}, declaredVolumes map[string]bool, repoRoot, composeDir string) []VolumeMountConfig {
	var mounts []VolumeMountConfig
	for _, v := range vols {
		switch item := v.(type) {
		case string:
			source, target, mode := splitComposeVolumeSpec(item)
			if target != "" {
				readOnly := strings.Contains(strings.ToLower(mode), "ro")
				volType := "bind"
				if isNamedComposeVolume(source, declaredVolumes) {
					volType = "volume"
				} else {
					source = normalizeRelativeComposeBind(source, repoRoot, composeDir)
				}
				mounts = append(mounts, VolumeMountConfig{
					Source:   source,
					Target:   target,
					Type:     volType,
					ReadOnly: readOnly,
				})
			} else if source != "" {
				volType := "volume"
				if !isNamedComposeVolume(source, declaredVolumes) {
					volType = "bind"
					source = normalizeRelativeComposeBind(source, repoRoot, composeDir)
				}
				mounts = append(mounts, VolumeMountConfig{
					Source:   source,
					Target:   source,
					Type:     volType,
					ReadOnly: false,
				})
			}
		case map[string]interface{}:
			vType, _ := item["type"].(string)
			source, _ := item["source"].(string)
			target, _ := item["target"].(string)
			readOnly := false
			if ro, ok := item["read_only"].(bool); ok {
				readOnly = ro
			}
			if isNamedComposeVolume(source, declaredVolumes) {
				if vType == "" {
					vType = "volume"
				}
			} else {
				if vType == "" {
					vType = "bind"
				}
				if vType == "bind" {
					source = normalizeRelativeComposeBind(source, repoRoot, composeDir)
				}
			}
			if target != "" {
				mounts = append(mounts, VolumeMountConfig{
					Source:   source,
					Target:   target,
					Type:     vType,
					ReadOnly: readOnly,
				})
			}
		}
	}
	return mounts
}

func parseServiceNetworks(nets interface{}) ([]string, map[string][]string) {
	var result []string
	aliasesMap := make(map[string][]string)
	if nets == nil {
		return result, aliasesMap
	}
	switch n := nets.(type) {
	case string:
		clean := strings.TrimSpace(n)
		if clean != "" {
			result = append(result, clean)
		}
	case []interface{}:
		for _, item := range n {
			switch it := item.(type) {
			case string:
				clean := strings.TrimSpace(it)
				if clean != "" {
					result = append(result, clean)
				}
			case map[string]interface{}:
				for k, v := range it {
					netName := strings.TrimSpace(k)
					if netName != "" {
						result = append(result, netName)
						if vm, ok := v.(map[string]interface{}); ok {
							if rawAliases, hasAliases := vm["aliases"]; hasAliases {
								if aliasSlice, ok := rawAliases.([]interface{}); ok {
									for _, a := range aliasSlice {
										if aStr, ok := a.(string); ok && strings.TrimSpace(aStr) != "" {
											aliasesMap[netName] = append(aliasesMap[netName], strings.TrimSpace(aStr))
										}
									}
								}
							}
						}
					}
				}
			}
		}
	case map[string]interface{}:
		for k, v := range n {
			netName := strings.TrimSpace(k)
			if netName != "" {
				result = append(result, netName)
				if vm, ok := v.(map[string]interface{}); ok {
					if rawAliases, hasAliases := vm["aliases"]; hasAliases {
						if aliasSlice, ok := rawAliases.([]interface{}); ok {
							for _, a := range aliasSlice {
								if aStr, ok := a.(string); ok && strings.TrimSpace(aStr) != "" {
									aliasesMap[netName] = append(aliasesMap[netName], strings.TrimSpace(aStr))
								}
							}
						}
					}
				}
			}
		}
	}
	sort.Strings(result)
	var dedup []string
	seen := make(map[string]bool)
	for _, name := range result {
		if !seen[name] {
			seen[name] = true
			dedup = append(dedup, name)
		}
	}
	return dedup, aliasesMap
}

func parseNetworks(nets interface{}) []string {
	names, _ := parseServiceNetworks(nets)
	return names
}

func parseEnvironment(env interface{}, serviceName string, lookup func(string) (string, bool)) []EnvironmentProvenance {
	var result []EnvironmentProvenance
	if env == nil {
		return result
	}

	switch e := env.(type) {
	case map[string]interface{}:
		for k, v := range e {
			valStr := fmt.Sprintf("%v", v)
			valStr = envparser.UnescapeDoubleDollar(valStr)
			isSecret := IsSecretEnvKey(k)
			val := valStr
			if isSecret {
				val = "[REDACTED]"
			}
			result = append(result, EnvironmentProvenance{
				Key:                k,
				Value:              val,
				RawValue:           valStr,
				IsSecret:           isSecret,
				Scope:              models.EnvScopeRuntime,
				SourceFile:         "compose.yaml",
				ServiceName:        serviceName,
				HasConflict:        false,
				ConflictResolution: "imported",
				ActiveValue:        "source",
			})
		}
	case []interface{}:
		for _, item := range e {
			str := fmt.Sprintf("%v", item)
			parts := strings.SplitN(str, "=", 2)
			key := parts[0]
			val := ""
			if len(parts) > 1 {
				val = parts[1]
			} else if lookup != nil {
				if ev, ok := lookup(key); ok {
					val = ev
				}
			}
			val = envparser.UnescapeDoubleDollar(val)
			isSecret := IsSecretEnvKey(key)
			displayVal := val
			if isSecret {
				displayVal = "[REDACTED]"
			}
			result = append(result, EnvironmentProvenance{
				Key:                key,
				Value:              displayVal,
				RawValue:           val,
				IsSecret:           isSecret,
				Scope:              models.EnvScopeRuntime,
				SourceFile:         "compose.yaml",
				ServiceName:        serviceName,
				HasConflict:        false,
				ConflictResolution: "imported",
				ActiveValue:        "source",
			})
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Key < result[j].Key
	})
	return result
}

func parseEnvFiles(envFile interface{}, repoRoot, composeDir, serviceName string) []EnvironmentProvenance {
	var fileList []string
	switch ef := envFile.(type) {
	case string:
		if strings.TrimSpace(ef) != "" {
			fileList = append(fileList, strings.TrimSpace(ef))
		}
	case []interface{}:
		for _, item := range ef {
			switch it := item.(type) {
			case string:
				if strings.TrimSpace(it) != "" {
					fileList = append(fileList, strings.TrimSpace(it))
				}
			case map[string]interface{}:
				if p, ok := it["path"].(string); ok && strings.TrimSpace(p) != "" {
					fileList = append(fileList, strings.TrimSpace(p))
				}
			}
		}
	}

	var results []EnvironmentProvenance
	for _, rawPath := range fileList {
		candidates := []string{
			filepath.Join(composeDir, rawPath),
			filepath.Join(repoRoot, rawPath),
		}
		var targetPath string
		for _, cand := range candidates {
			if info, err := os.Stat(cand); err == nil && !info.IsDir() {
				targetPath = cand
				break
			}
		}
		if targetPath == "" {
			continue
		}

		relPath, _ := filepath.Rel(repoRoot, targetPath)
		if relPath == "" {
			relPath = rawPath
		}
		relPath = filepath.ToSlash(relPath)

		parsed, err := envparser.ParseFile(targetPath)
		if err != nil {
			continue
		}

		keys := make([]string, 0, len(parsed))
		for k := range parsed {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		for _, k := range keys {
			v := parsed[k]
			isSecret := IsSecretEnvKey(k)
			val := v
			if isSecret {
				val = "[REDACTED]"
			}
			results = append(results, EnvironmentProvenance{
				Key:                k,
				Value:              val,
				RawValue:           v,
				IsSecret:           isSecret,
				Scope:              models.EnvScopeRuntime,
				SourceFile:         relPath,
				ServiceName:        serviceName,
				HasConflict:        false,
				ConflictResolution: "imported",
				ActiveValue:        "source",
			})
		}
	}
	return results
}

func mergeEnvironment(envFileVars, explicitEnvVars []EnvironmentProvenance) []EnvironmentProvenance {
	envMap := make(map[string]EnvironmentProvenance)
	for _, ef := range envFileVars {
		envMap[ef.Key] = ef
	}
	for _, ex := range explicitEnvVars {
		envMap[ex.Key] = ex
	}

	keys := make([]string, 0, len(envMap))
	for k := range envMap {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	res := make([]EnvironmentProvenance, 0, len(keys))
	for _, k := range keys {
		res = append(res, envMap[k])
	}
	return res
}

// IsSecretEnvKey checks if an environment variable key indicates sensitive data.
func IsSecretEnvKey(key string) bool {
	upper := strings.ToUpper(strings.TrimSpace(key))
	if upper == "" {
		return false
	}
	secretKeywords := []string{
		"PASSWORD", "PASSWD", "SECRET", "TOKEN", "API_KEY", "APIKEY",
		"PRIVATE_KEY", "PRIVKEY", "ACCESS_KEY", "AUTH_KEY", "DATABASE_URL",
		"DB_PASS", "DB_PASSWORD", "CREDENTIAL", "CREDENTIALS", "CERTIFICATE",
		"SIGNING_KEY", "ENCRYPTION_KEY", "BEARER", "SECRET_KEY", "CLIENT_SECRET",
	}
	for _, kw := range secretKeywords {
		if strings.Contains(upper, kw) {
			return true
		}
	}
	return false
}

func discoverEnvFiles(repoRoot string) []string {
	var envFiles []string
	candidates := []string{".env", ".env.local", ".env.production", ".env.example"}
	for _, c := range candidates {
		p := filepath.Join(repoRoot, c)
		if _, err := os.Stat(p); err == nil {
			envFiles = append(envFiles, c)
		}
	}
	return envFiles
}

// BuildDAG creates a dependency map and partitions services into ordered execution tiers.
// Tier 0 has 0 dependencies, Tier 1 depends only on Tier 0, etc.
// Returns an error if a cycle, unknown service reference, or unsupported condition is detected.
func BuildDAG(services []DiscoveredService) (map[string][]string, [][]string, error) {
	nodes := make([]ServiceNode, len(services))
	for i, s := range services {
		nodes[i] = ServiceNode{
			Name:                s.Name,
			DependsOn:           s.DependsOn,
			DependsOnConditions: s.DependsOnConditions,
		}
	}
	return ValidateAndBuildDAG(nodes)
}
