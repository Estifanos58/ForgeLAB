package models

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Shared Guest Identity constants
var (
	GuestUserID    = uuid.MustParse("00000000-0000-0000-0000-000000000001")
	GuestUserEmail = "guest@forgelab.local"

	guestIDsMu sync.RWMutex
	guestIDs   = map[uuid.UUID]bool{
		GuestUserID: true,
	}
)

// RegisterGuestID registers an isolated guest user ID so it is recognized by IsGuest.
func RegisterGuestID(id uuid.UUID) {
	if id == uuid.Nil {
		return
	}
	guestIDsMu.Lock()
	defer guestIDsMu.Unlock()
	guestIDs[id] = true
}

// IsGuest checks if the given user ID matches the shared or an isolated guest identity.
func IsGuest(userID uuid.UUID) bool {
	if userID == GuestUserID {
		return true
	}
	guestIDsMu.RLock()
	defer guestIDsMu.RUnlock()
	return guestIDs[userID]
}

// HasGuestID checks if the given user ID has been registered in memory as a guest.
func HasGuestID(id uuid.UUID) bool {
	if id == GuestUserID {
		return true
	}
	guestIDsMu.RLock()
	defer guestIDsMu.RUnlock()
	return guestIDs[id]
}

// MakeGuestUserEmail returns the standardized email for a guest user ID.
func MakeGuestUserEmail(id uuid.UUID) string {
	if id == GuestUserID {
		return GuestUserEmail
	}
	return fmt.Sprintf("guest-%s@forgelab.local", id.String())
}

// User represents a ForgeLab user account.
// This is completely separate from users of applications deployed onto ForgeLab.
type User struct {
	ID           uuid.UUID `json:"id"`
	Email        string    `json:"email"`
	PasswordHash *string   `json:"-"` // Nullable for OAuth accounts; never serialized to JSON
	DisplayName  string    `json:"display_name"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// AuthIdentity represents an external OAuth identity (Google, GitHub) linked to a user.
type AuthIdentity struct {
	ID              uuid.UUID `json:"id"`
	UserID          uuid.UUID `json:"user_id"`
	Provider        string    `json:"provider"`
	ProviderSubject string    `json:"provider_subject"`
	ProviderEmail   string    `json:"provider_email"`
	EmailVerified   bool      `json:"email_verified"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// GitHubIntegration represents an authorized GitHub connection with repository access.
type GitHubIntegration struct {
	ID                   uuid.UUID `json:"id"`
	UserID               uuid.UUID `json:"user_id"`
	EncryptedAccessToken []byte    `json:"-"` // Never serialized to JSON
	GitHubUserID         string    `json:"github_user_id"`
	GitHubUsername       string    `json:"github_username"`
	Scope                string    `json:"scope"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

// Volume types
const (
	VolumeTypeNamed = "volume"
	VolumeTypeBind  = "bind"
)

// VolumeMountConfig specifies a container volume mount.
type VolumeMountConfig struct {
	Source   string `json:"source"` // volume name or host path
	Target   string `json:"target"` // container mount path
	Type     string `json:"type"`   // "volume" (named) or "bind" (host)
	ReadOnly bool   `json:"read_only,omitempty"`
}

// UnmarshalJSON supports both canonical fields (source, target, type) and UI aliases (name, container_path).
func (v *VolumeMountConfig) UnmarshalJSON(data []byte) error {
	type Alias VolumeMountConfig
	aux := struct {
		Name          string `json:"name"`
		ContainerPath string `json:"container_path"`
		*Alias
	}{
		Alias: (*Alias)(v),
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if v.Source == "" && aux.Name != "" {
		v.Source = aux.Name
	}
	if v.Target == "" && aux.ContainerPath != "" {
		v.Target = aux.ContainerPath
	}
	if v.Type == "" {
		if strings.HasPrefix(v.Source, ".") || strings.HasPrefix(v.Source, "/") || strings.Contains(v.Source, "/") || strings.Contains(v.Source, "\\") {
			v.Type = "bind"
		} else {
			v.Type = "volume"
		}
	}
	return nil
}

// HealthCheckConfig represents detailed healthcheck configuration.
type HealthCheckConfig struct {
	Strategy           string   `json:"strategy"` // "auto", "http", "tcp", "docker", "none"
	Path               string   `json:"path,omitempty"`
	Port               int      `json:"port,omitempty"`
	Test               []string `json:"test,omitempty"` // e.g. ["CMD", "curl", "-f", "http://localhost/"]
	IntervalSeconds    int      `json:"interval_seconds,omitempty"`
	TimeoutSeconds     int      `json:"timeout_seconds,omitempty"`
	Retries            int      `json:"retries,omitempty"`
	StartPeriodSeconds int      `json:"start_period_seconds,omitempty"`
}

// UnmarshalJSON supports canonical integer second fields as well as duration string aliases (interval, timeout, start_period).
func (h *HealthCheckConfig) UnmarshalJSON(data []byte) error {
	type Alias HealthCheckConfig
	aux := struct {
		Interval    interface{} `json:"interval"`
		Timeout     interface{} `json:"timeout"`
		StartPeriod interface{} `json:"start_period"`
		*Alias
	}{
		Alias: (*Alias)(h),
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	parseSec := func(val interface{}) int {
		if val == nil {
			return 0
		}
		switch v := val.(type) {
		case float64:
			return int(v)
		case string:
			v = strings.TrimSpace(v)
			if v == "" {
				return 0
			}
			if d, err := time.ParseDuration(v); err == nil {
				return int(d.Seconds())
			}
			if n, err := strconv.Atoi(v); err == nil {
				return n
			}
		}
		return 0
	}
	if h.IntervalSeconds == 0 && aux.Interval != nil {
		h.IntervalSeconds = parseSec(aux.Interval)
	}
	if h.TimeoutSeconds == 0 && aux.Timeout != nil {
		h.TimeoutSeconds = parseSec(aux.Timeout)
	}
	if h.StartPeriodSeconds == 0 && aux.StartPeriod != nil {
		h.StartPeriodSeconds = parseSec(aux.StartPeriod)
	}
	if h.Strategy == "" {
		if len(h.Test) > 0 {
			if len(h.Test) == 1 && strings.EqualFold(h.Test[0], "none") {
				h.Strategy = "none"
			} else {
				h.Strategy = "docker"
			}
		} else {
			h.Strategy = "auto"
		}
	}
	return nil
}

// Project represents a registered project in ForgeLab.
// A project is an application that ForgeLab manages, containing one or more services.
type Project struct {
	ID                     uuid.UUID       `json:"id"`
	OwnerID                uuid.UUID       `json:"owner_id"`
	SourceID               *uuid.UUID      `json:"source_id,omitempty"`
	Name                   string          `json:"name"`
	Slug                   string          `json:"slug"`
	SourceType             string          `json:"source_type"`      // "local_agent", "local_directory", "local_upload", "github", or legacy "local"
	SourceReference        string          `json:"source_reference"` // repo "owner/repo" or local upload source_id
	RepositoryPath         string          `json:"repository_path"`  // host path for local_directory projects
	Branch                 string          `json:"branch"`
	DeploymentStrategy     string          `json:"deployment_strategy"` // "auto", "compose", "dockerfile", "custom"
	DeploymentMode         string          `json:"deployment_mode"`     // "standard" or "blue_green"
	DeploymentPlan         json.RawMessage `json:"deployment_plan,omitempty"`
	DockerfilePath         string          `json:"dockerfile_path"`
	BuildContext           string          `json:"build_context"`
	BuildStrategy          string          `json:"build_strategy"` // "auto" or "dockerfile"
	BuildCommand           string          `json:"build_command"`
	StartCommand           string          `json:"start_command"`
	RuntimeType            string          `json:"runtime_type"`      // "nextjs", "nodejs", "python-fastapi", "go", etc.
	InternalPort           int             `json:"internal_port"`     // 3000, 8000, 8080, etc.
	HealthCheckPath        *string         `json:"health_check_path"` // Nullable
	HealthCheckEnabled     bool            `json:"health_check_enabled"`
	HealthStrategy         string          `json:"health_strategy"` // "auto", "http", "tcp", "none"
	Status                 string          `json:"status"`          // inactive, deploying, running, degraded, partially_running, stopped, failed
	CurrentDeploymentID    *uuid.UUID      `json:"current_deployment_id"`
	Port                   *int            `json:"port"`
	PreviewURL             *string         `json:"preview_url,omitempty"`
	CustomDomain           *string         `json:"custom_domain,omitempty"`
	AutoDeploy             bool            `json:"auto_deploy"`
	AutoDeployBranch       string          `json:"auto_deploy_branch,omitempty"`
	HasWebhookSecret       bool            `json:"has_webhook_secret"`
	EncryptedWebhookSecret []byte          `json:"-"` // Encrypted HMAC secret; never serialized
	MaxTotalMemoryMB       *int            `json:"max_total_memory_mb,omitempty"`
	MaxTotalCpuMillicores  *int            `json:"max_total_cpu_millicores,omitempty"`
	Services               []*Service      `json:"services,omitempty"`
	CreatedAt              time.Time       `json:"created_at"`
	UpdatedAt              time.Time       `json:"updated_at"`
}

// Source represents an abstracted code origin (local agent session, archive upload, or GitHub repo).
type Source struct {
	ID                    uuid.UUID              `json:"id"`
	OwnerID               uuid.UUID              `json:"owner_id"`
	SourceType            string                 `json:"source_type"` // "local_agent", "local_upload", "github", "local_directory"
	SourceReference       string                 `json:"source_reference"`
	AgentID               string                 `json:"agent_id"`
	Fingerprint           string                 `json:"fingerprint"`
	Metadata              map[string]interface{} `json:"metadata"`
	EncryptedSessionToken []byte                 `json:"-"` // Never serialized in JSON responses
	CreatedAt             time.Time              `json:"created_at"`
	UpdatedAt             time.Time              `json:"updated_at"`
}

// BuildCandidate represents a detected build/start option for a service.
type BuildCandidate struct {
	ID              string  `json:"id"`
	Strategy        string  `json:"strategy"` // "dockerfile", "auto", "custom"
	Name            string  `json:"name"`
	Description     string  `json:"description"`
	Confidence      float64 `json:"confidence"` // 0.0 - 1.0
	BuildCommand    string  `json:"build_command"`
	StartCommand    string  `json:"start_command"`
	DockerfilePath  string  `json:"dockerfile_path,omitempty"`
	PackageManager  string  `json:"package_manager,omitempty"`
	SuggestedPort   int     `json:"suggested_port"`
	HealthCheckPath string  `json:"health_check_path"`
	HealthStrategy  string  `json:"health_strategy"`
}

// ResourceConfig holds per-service resource limits for Docker container creation.
type ResourceConfig struct {
	CpuMillicores      int  `json:"cpu_millicores"`       // 1000 = 1 CPU core
	MemoryMB           int  `json:"memory_mb"`            // megabytes
	PidsLimit          int  `json:"pids_limit"`           // max PIDs in container
	EphemeralStorageMB *int `json:"ephemeral_storage_mb"` // informational; not enforced on all hosts
}

// DefaultResourceConfig returns the default resource limits.
func DefaultResourceConfig() ResourceConfig {
	return ResourceConfig{
		CpuMillicores: 1000,
		MemoryMB:      1024,
		PidsLimit:     256,
	}
}

// ValidateProjectResourceQuota validates cumulative service resource requests against project limits.
func ValidateProjectResourceQuota(services []*Service, maxMemoryMB, maxCpuMillicores *int) error {
	if maxMemoryMB == nil && maxCpuMillicores == nil {
		return nil
	}

	totalMem := 0
	totalCpu := 0
	for _, svc := range services {
		if svc == nil {
			continue
		}
		mem := svc.MemoryMB
		if mem <= 0 {
			mem = DefaultResourceConfig().MemoryMB
		}
		cpu := svc.CpuMillicores
		if cpu <= 0 {
			cpu = DefaultResourceConfig().CpuMillicores
		}
		totalMem += mem
		totalCpu += cpu
	}

	if maxMemoryMB != nil && *maxMemoryMB > 0 && totalMem > *maxMemoryMB {
		return fmt.Errorf("project memory quota exceeded: services request total %d MB, quota limit is %d MB", totalMem, *maxMemoryMB)
	}

	if maxCpuMillicores != nil && *maxCpuMillicores > 0 && totalCpu > *maxCpuMillicores {
		return fmt.Errorf("project CPU quota exceeded: services request total %d millicores, quota limit is %d millicores", totalCpu, *maxCpuMillicores)
	}

	return nil
}

// ValidateOwnerResourceQuota validates cumulative resource usage across all active services of an owner.
func ValidateOwnerResourceQuota(activeServices []*Service, newServices []*Service, maxOwnerMemoryMB, maxOwnerCpuMillicores int) error {
	if maxOwnerMemoryMB <= 0 && maxOwnerCpuMillicores <= 0 {
		return nil
	}

	totalMem := 0
	totalCpu := 0

	for _, svc := range activeServices {
		if svc == nil {
			continue
		}
		mem := svc.MemoryMB
		if mem <= 0 {
			mem = DefaultResourceConfig().MemoryMB
		}
		cpu := svc.CpuMillicores
		if cpu <= 0 {
			cpu = DefaultResourceConfig().CpuMillicores
		}
		totalMem += mem
		totalCpu += cpu
	}

	for _, svc := range newServices {
		if svc == nil {
			continue
		}
		mem := svc.MemoryMB
		if mem <= 0 {
			mem = DefaultResourceConfig().MemoryMB
		}
		cpu := svc.CpuMillicores
		if cpu <= 0 {
			cpu = DefaultResourceConfig().CpuMillicores
		}
		totalMem += mem
		totalCpu += cpu
	}

	if maxOwnerMemoryMB > 0 && totalMem > maxOwnerMemoryMB {
		return fmt.Errorf("owner memory quota exceeded: total active memory %d MB would exceed quota limit of %d MB", totalMem, maxOwnerMemoryMB)
	}

	if maxOwnerCpuMillicores > 0 && totalCpu > maxOwnerCpuMillicores {
		return fmt.Errorf("owner CPU quota exceeded: total active CPU %d millicores would exceed quota limit of %d millicores", totalCpu, maxOwnerCpuMillicores)
	}

	return nil
}

// Service represents an individual deployable service within a parent Project.
type Service struct {
	ID                         uuid.UUID           `json:"id"`
	ProjectID                  uuid.UUID           `json:"project_id"`
	SourceID                   *uuid.UUID          `json:"source_id,omitempty"`
	Name                       string              `json:"name"`
	Role                       string              `json:"role"`           // "frontend", "backend", "worker", "other"
	Classification             string              `json:"classification"` // "application", "worker", "infrastructure", "job"
	Image                      string              `json:"image,omitempty"`
	User                       string              `json:"user,omitempty"`
	DependsOn                  []string            `json:"depends_on,omitempty"`
	DependsOnConditions        map[string]string   `json:"depends_on_conditions,omitempty"`
	Volumes                    []VolumeMountConfig `json:"volumes,omitempty"`
	HealthCheckConfig          *HealthCheckConfig  `json:"healthcheck_config,omitempty"`
	Networks                   []string            `json:"networks,omitempty"`
	SourcePath                 string              `json:"source_path"` // relative path inside repo, e.g. ".", "./frontend"
	RuntimeType                string              `json:"runtime_type"`
	Framework                  string              `json:"framework"`
	PackageManager             string              `json:"package_manager"`
	BuildStrategy              string              `json:"build_strategy"`
	BuildCandidates            []BuildCandidate    `json:"build_candidates"`
	BuildCommand               string              `json:"build_command"`
	StartCommand               string              `json:"start_command"`
	DockerfilePath             string              `json:"dockerfile_path"`
	BuildContext               string              `json:"build_context"`
	InternalPort               int                 `json:"internal_port"`
	HostPort                   *int                `json:"host_port"`
	PublicExposed              bool                `json:"public_exposed"`
	HealthStrategy             string              `json:"health_strategy"`
	HealthCheckPath            *string             `json:"health_check_path"`
	HealthCheckEnabled         bool                `json:"health_check_enabled"`
	DeploymentMode             string              `json:"deployment_mode"` // "standard" or "blue_green"
	Status                     string              `json:"status"`          // inactive, deploying, running, degraded, stopped, failed
	ContainerID                *string             `json:"container_id"`
	ImageTag                   *string             `json:"image_tag"`
	PreviewURL                 *string             `json:"preview_url,omitempty"`
	CustomDomain               *string             `json:"custom_domain,omitempty"`
	CurrentServiceDeploymentID *uuid.UUID          `json:"current_service_deployment_id"`
	ResourceConfig                                 // embedded resource limits
	CreatedAt                  time.Time           `json:"created_at"`
	UpdatedAt                  time.Time           `json:"updated_at"`
}

// ServiceDeployment represents the deployment record of an individual service.
// In a service-only deployment, DeploymentID is nil. In a release deployment, it references the parent release.
type ServiceDeployment struct {
	ID                  uuid.UUID           `json:"id"`
	DeploymentID        *uuid.UUID          `json:"deployment_id,omitempty"`
	ServiceID           uuid.UUID           `json:"service_id"`
	ServiceName         string              `json:"service_name,omitempty"`
	DeployNumber        int                 `json:"deploy_number"`
	Status              string              `json:"status"`
	Classification      string              `json:"classification,omitempty"`
	Image               string              `json:"image,omitempty"`
	User                string              `json:"user,omitempty"`
	DependsOn           []string            `json:"depends_on,omitempty"`
	DependsOnConditions map[string]string   `json:"depends_on_conditions,omitempty"`
	Volumes             []VolumeMountConfig `json:"volumes,omitempty"`
	HealthCheckConfig   *HealthCheckConfig  `json:"healthcheck_config,omitempty"`
	Networks            []string            `json:"networks,omitempty"`
	ImageTag            *string             `json:"image_tag"`
	ImageDigest         *string             `json:"image_digest,omitempty"`
	ContainerID         *string             `json:"container_id"`
	HostPort            *int                `json:"host_port"`
	InternalPort        int                 `json:"internal_port"`
	PreviewURL          *string             `json:"preview_url,omitempty"`
	BuildStrategy       string              `json:"build_strategy"`
	BuildCommand        string              `json:"build_command"`
	StartCommand        string              `json:"start_command"`
	RuntimeType         string              `json:"runtime_type"`
	DockerfilePath      string              `json:"dockerfile_path,omitempty"`
	BuildContext        string              `json:"build_context,omitempty"`
	HealthStrategy      string              `json:"health_strategy,omitempty"`
	HealthCheckPath     *string             `json:"health_check_path,omitempty"`
	ResourceConfig                          // snapshotted resource limits at deploy time
	ExecutionMode       string              `json:"execution_mode,omitempty"`
	SourceRevision      *string             `json:"source_revision,omitempty"`
	EnvConfigHash       *string             `json:"env_config_hash,omitempty"`
	EnvSnapshot         []byte              `json:"-"` // encrypted at rest; never exposed in API responses
	StartedAt           *time.Time          `json:"started_at"`
	BuiltAt             *time.Time          `json:"built_at"`
	DeployedAt          *time.Time          `json:"deployed_at"`
	FinishedAt          *time.Time          `json:"finished_at"`
	DurationMs          *int64              `json:"duration_ms"`
	FailureReason       *string             `json:"failure_reason"`
	LeaseAcquiredAt     *time.Time          `json:"lease_acquired_at,omitempty"`
	LeaseWorkerID       *string             `json:"lease_worker_id,omitempty"`
	CreatedAt           time.Time           `json:"created_at"`
}

// ResolveEffectivePort calculates the authoritative internal container port for a service.
// Precedence:
// 1. Infrastructure services (Postgres, Redis, MySQL, Mongo, RabbitMQ, Elasticsearch):
//    - Database-specific port in environment (e.g. PGPORT, MONGO_PORT, REDIS_PORT, MYSQL_TCP_PORT).
//    - Explicit declared port if > 0 and not the generic 8080 fallback default.
//    - Standard infrastructure default port (Postgres: 5432, Redis: 6379, MySQL: 3306, Mongo: 27017, RabbitMQ: 5672, Elasticsearch: 9200).
//    (Invariant: Generic application PORT, such as PORT=8080 or PORT=3000 in shared .env, must NEVER override database ports!)
// 2. Web server / Ingress services (Nginx, Caddy):
//    - Explicit declared port if > 0 and not 8080.
//    - Explicit PORT in environment if > 0 and not 8080.
//    - Standard HTTP port 80.
// 3. Application & Worker services (Node.js, Go, Python, Spring Boot, etc.):
//    - Explicit valid PORT in any of the provided environment maps (1-65535).
//    - Explicit declared InternalPort if > 0.
//    - Default fallback: 8080.
func ResolveEffectivePort(name, image string, declaredPort int, envMaps ...map[string]string) int {
	lookupEnv := func(keys ...string) (int, bool) {
		for _, envMap := range envMaps {
			if envMap == nil {
				continue
			}
			for _, k := range keys {
				if pStr, ok := envMap[k]; ok {
					pStr = strings.TrimSpace(pStr)
					if pVal, err := strconv.Atoi(pStr); err == nil && pVal > 0 && pVal <= 65535 {
						return pVal, true
					}
				}
			}
		}
		return 0, false
	}

	nameLower := strings.ToLower(name)
	imageLower := strings.ToLower(image)

	// Check if known infrastructure service
	isPostgres := strings.Contains(nameLower, "postgres") || strings.Contains(imageLower, "postgres")
	isRedis := strings.Contains(nameLower, "redis") || strings.Contains(imageLower, "redis") ||
		strings.Contains(nameLower, "valkey") || strings.Contains(imageLower, "valkey")
	isMySQL := strings.Contains(nameLower, "mysql") || strings.Contains(nameLower, "mariadb") ||
		strings.Contains(imageLower, "mysql") || strings.Contains(imageLower, "mariadb")
	isMongo := strings.Contains(nameLower, "mongo") || strings.Contains(imageLower, "mongo")
	isRabbitMQ := strings.Contains(nameLower, "rabbitmq") || strings.Contains(imageLower, "rabbitmq")
	isElasticsearch := strings.Contains(nameLower, "elasticsearch") || strings.Contains(imageLower, "elasticsearch")
	isNginxOrCaddy := strings.Contains(nameLower, "nginx") || strings.Contains(imageLower, "nginx") ||
		strings.Contains(nameLower, "caddy") || strings.Contains(imageLower, "caddy")

	if isPostgres || isRedis || isMySQL || isMongo || isRabbitMQ || isElasticsearch {
		switch {
		case isPostgres:
			if p, ok := lookupEnv("PGPORT", "POSTGRES_PORT"); ok {
				return p
			}
			if declaredPort > 0 && declaredPort != 8080 {
				return declaredPort
			}
			return 5432
		case isRedis:
			if p, ok := lookupEnv("REDIS_PORT"); ok {
				return p
			}
			if declaredPort > 0 && declaredPort != 8080 {
				return declaredPort
			}
			return 6379
		case isMySQL:
			if p, ok := lookupEnv("MYSQL_TCP_PORT", "MYSQL_PORT"); ok {
				return p
			}
			if declaredPort > 0 && declaredPort != 8080 {
				return declaredPort
			}
			return 3306
		case isMongo:
			if p, ok := lookupEnv("MONGO_PORT", "MONGODB_PORT"); ok {
				return p
			}
			if declaredPort > 0 && declaredPort != 8080 {
				return declaredPort
			}
			return 27017
		case isRabbitMQ:
			if p, ok := lookupEnv("RABBITMQ_NODE_PORT", "RABBITMQ_PORT"); ok {
				return p
			}
			if declaredPort > 0 && declaredPort != 8080 {
				return declaredPort
			}
			return 5672
		case isElasticsearch:
			if p, ok := lookupEnv("ELASTICSEARCH_PORT"); ok {
				return p
			}
			if declaredPort > 0 && declaredPort != 8080 {
				return declaredPort
			}
			return 9200
		}
	}

	if isNginxOrCaddy || declaredPort == 80 {
		if p, ok := lookupEnv("PORT"); ok && p != 8080 {
			return p
		}
		if declaredPort > 0 && declaredPort != 8080 {
			return declaredPort
		}
		return 80
	}

	// Application & Worker services:
	// 1. If service declared a custom non-default port (e.g. 80, 3000), preserve it unless
	// an explicit non-8080 custom PORT override was provided. Generic PORT=8080 from shared
	// monorepo root .env must NOT corrupt custom declared ports.
	if declaredPort > 0 && declaredPort != 8080 {
		if p, ok := lookupEnv("PORT"); ok && p != 8080 {
			return p
		}
		return declaredPort
	}

	// 2. Explicit valid PORT in environment (e.g. PORT=4000) overrides default 8080.
	if p, ok := lookupEnv("PORT"); ok {
		return p
	}

	// 3. Declared InternalPort if > 0.
	if declaredPort > 0 {
		return declaredPort
	}

	// 4. Final default fallback for application services: 8080.
	return 8080
}

// ResolveEffectiveInternalPort computes the authoritative internal container port for a Service.
func ResolveEffectiveInternalPort(s *Service, envMaps ...map[string]string) int {
	if s == nil {
		return ResolveEffectivePort("", "", 0, envMaps...)
	}
	return ResolveEffectivePort(s.Name, s.Image, s.InternalPort, envMaps...)
}

// Source provider constants
const (
	SourceTypeLocal          = "local"           // legacy alias
	SourceTypeLocalDirectory = "local_directory" // direct host project directory
	SourceTypeLocalUpload    = "local_upload"    // uploaded zip/tar.gz source workspace
	SourceTypeLocalAgent     = "local_agent"     // connected ForgeLAB local agent
	SourceTypeGitHub         = "github"          // GitHub repository
	SourceTypeGitHubPublic   = "github_public"   // GitHub public repository (no auth required)
)

// Repository import lifecycle statuses
const (
	ImportStatusPending     = "pending"
	ImportStatusVerifying   = "verifying"
	ImportStatusResolving   = "resolving"
	ImportStatusDownloading = "downloading"
	ImportStatusExtracting  = "extracting"
	ImportStatusDiscovering = "discovering"
	ImportStatusReady       = "ready"
	ImportStatusFailed      = "failed"
	ImportStatusCancelled   = "cancelled"
	ImportStatusCompleted   = "completed"
	ImportStatusExpired     = "expired"
)

// IsImportInProgressStatus reports whether a repository import status is actively executing or queued.
func IsImportInProgressStatus(status string) bool {
	switch status {
	case ImportStatusPending, ImportStatusVerifying, ImportStatusResolving,
		ImportStatusDownloading, ImportStatusExtracting, ImportStatusDiscovering:
		return true
	}
	return false
}

// RepositoryImport represents a durable repository import lifecycle record.
type RepositoryImport struct {
	ID                 uuid.UUID       `json:"id"`
	OwnerID            uuid.UUID       `json:"owner_id"`
	SourceType         string          `json:"source_type"` // "github", "github_public"
	RepositoryID       string          `json:"repository_id,omitempty"`
	RepositoryFullName string          `json:"repository_full_name"` // "owner/repo"
	IsPrivate          bool            `json:"is_private"`
	Branch             string          `json:"branch"`
	CommitSHA          string          `json:"commit_sha"`
	RootDir            string          `json:"root_dir"`
	SnapshotPath       string          `json:"-"` // Internal disk path, not exposed in JSON
	Status             string          `json:"status"`
	Progress           int             `json:"progress"`
	Stage              string          `json:"stage"`
	ErrorMessage       string          `json:"error_message,omitempty"`
	ErrorCode          string          `json:"error_code,omitempty"`
	DiscoveryResult    json.RawMessage `json:"discovery_result,omitempty"`
	DeploymentPlan     json.RawMessage `json:"deployment_plan,omitempty"`
	ProjectID          *uuid.UUID      `json:"project_id,omitempty"`
	CreatedAt          time.Time       `json:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at"`
	ExpiresAt          time.Time       `json:"expires_at"`
}

// GitHubAppInstallation represents an authorized GitHub App installation for personal or organization accounts.
type GitHubAppInstallation struct {
	ID                  int64           `json:"id"`
	AccountLogin        string          `json:"account_login"`
	AccountID           int64           `json:"account_id"`
	AccountType         string          `json:"account_type"`
	AccountAvatarURL    string          `json:"account_avatar_url"`
	RepositorySelection string          `json:"repository_selection"`
	Permissions         json.RawMessage `json:"permissions,omitempty"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`
}

// Service roles
const (
	RoleFrontend = "frontend"
	RoleBackend  = "backend"
	RoleWorker   = "worker"
	RoleOther    = "other"
)

// Service classifications
const (
	ClassificationApplication    = "application"
	ClassificationWorker         = "worker"
	ClassificationInfrastructure = "infrastructure"
	ClassificationJob            = "job"
)

// Repository deployment strategy constants
const (
	StrategyCompose     = "compose"
	StrategyDockerfiles = "dockerfile"
	StrategyAuto        = "auto"
	StrategyCustom      = "custom"
)

// Build strategy constants
const (
	BuildStrategyAuto       = "auto"
	BuildStrategyDockerfile = "dockerfile"
	BuildStrategyCustom     = "custom"
	BuildStrategyImage      = "image"
)

// Health strategy constants
const (
	HealthStrategyAuto   = "auto"
	HealthStrategyHTTP   = "http"
	HealthStrategyTCP    = "tcp"
	HealthStrategyDocker = "docker"
	HealthStrategyNone   = "none"
)

// Deployment execution mode constants
const (
	ExecutionModeBuild      = "build"
	ExecutionModeReuseImage = "reuse_image"
)

// Deployment mode constants
const (
	DeploymentModeStandard  = "standard"
	DeploymentModeBlueGreen = "blue_green"
)

// IsValidDeploymentMode validates whether mode is "standard" or "blue_green".
func IsValidDeploymentMode(mode string) bool {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case DeploymentModeStandard, DeploymentModeBlueGreen:
		return true
	}
	return false
}

// ProjectStatus constants (coarse states for display — derived from service states)
const (
	ProjectStatusInactive         = "inactive"
	ProjectStatusDeploying        = "deploying"
	ProjectStatusRunning          = "running"
	ProjectStatusDegraded         = "degraded"
	ProjectStatusPartiallyRunning = "partially_running"
	ProjectStatusStopped          = "stopped"
	ProjectStatusFailed           = "failed"
	ProjectStatusDeleting         = "deleting"
)

// ServiceStatus constants (coarse service-level states)
const (
	ServiceStatusInactive  = "inactive"
	ServiceStatusDeploying = "deploying"
	ServiceStatusRunning   = "running"
	ServiceStatusDegraded  = "degraded"
	ServiceStatusStopped   = "stopped"
	ServiceStatusFailed    = "failed"
)

// IsDeploymentActiveStatus returns true for statuses representing an in-progress deployment.
func IsDeploymentActiveStatus(status string) bool {
	switch status {
	case DeployStatusQueued, DeployStatusCloning, DeployStatusBuilding, DeployStatusStarting, DeployStatusHealthChecking:
		return true
	}
	return false
}

// IsDeploymentTerminalStatus returns true for final/completed deployment statuses.
func IsDeploymentTerminalStatus(status string) bool {
	switch status {
	case DeployStatusRunning, DeployStatusStopped, DeployStatusCrashed, DeployStatusFailed, DeployStatusSkipped:
		return true
	}
	return false
}

// Deployment represents a single deployment release for a project.
// In multi-service projects, a deployment is a parent release containing service deployments.
type Deployment struct {
	ID                 uuid.UUID            `json:"id"`
	ProjectID          uuid.UUID            `json:"project_id"`
	DeployNumber       int                  `json:"deploy_number"`
	Status             string               `json:"status"`
	CommitSHA          *string              `json:"commit_sha"`
	Branch             string               `json:"branch"`
	ImageTag           *string              `json:"image_tag"`
	ContainerID        *string              `json:"container_id"`
	SourceRevision     *string              `json:"source_revision"`
	DeploymentStrategy string               `json:"deployment_strategy,omitempty"`
	DeploymentPlan     json.RawMessage      `json:"deployment_plan,omitempty"`
	BuildStrategy      string               `json:"build_strategy"`
	BuildCommand       string               `json:"build_command"`
	StartCommand       string               `json:"start_command"`
	RuntimeType        string               `json:"runtime_type"`
	InternalPort       int                  `json:"internal_port"`
	HealthStrategy     string               `json:"health_strategy"`
	ImageDigest        *string              `json:"image_digest,omitempty"`
	ExecutionMode      string               `json:"execution_mode,omitempty"`
	EnvConfigHash      *string              `json:"env_config_hash,omitempty"`
	EnvSnapshot        []byte               `json:"-"`
	ServiceDeployments []*ServiceDeployment `json:"service_deployments,omitempty"`
	StartedAt          *time.Time           `json:"started_at"`
	BuiltAt            *time.Time           `json:"built_at"`
	DeployedAt         *time.Time           `json:"deployed_at"`
	FinishedAt         *time.Time           `json:"finished_at"`
	DurationMs         *int64               `json:"duration_ms"`
	FailureReason      *string              `json:"failure_reason"`
	CreatedAt          time.Time            `json:"created_at"`
}

// Deployment status constants — see state machine in docs/04-architecture-decisions.md
const (
	DeployStatusQueued         = "queued"
	DeployStatusCloning        = "cloning"
	DeployStatusBuilding       = "building"
	DeployStatusStarting       = "starting"
	DeployStatusHealthChecking = "health_checking"
	DeployStatusRunning        = "running"
	DeployStatusStopped        = "stopped"
	DeployStatusCrashed        = "crashed"
	DeployStatusFailed         = "failed"
	DeployStatusSkipped        = "skipped"
)

// EnvironmentVariable represents a project environment variable or secret.
type EnvironmentVariable struct {
	ID             uuid.UUID  `json:"id"`
	ProjectID      uuid.UUID  `json:"project_id"`
	ServiceID      *uuid.UUID `json:"service_id,omitempty"` // Nullable: global or service-scoped
	Key            string     `json:"key"`
	EncryptedValue []byte     `json:"-"` // Never serialized
	IsSecret       bool       `json:"is_secret"`
	Scope          string     `json:"scope"` // "runtime", "build", "both"
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// EnvScope represents the visibility and execution scope of an environment variable.
type EnvScope = string

// Environment variable scope constants
const (
	EnvScopeRuntime EnvScope = "runtime"
	EnvScopeBuild   EnvScope = "build"
	EnvScopeBoth    EnvScope = "both"
)

// IsFrontendBuildVariable reports whether an environment variable key is embedded into
// client-side JavaScript bundles at build time (e.g. Next.js, Vite, Create React App, Nuxt, Gatsby).
func IsFrontendBuildVariable(key string) bool {
	upper := strings.ToUpper(strings.TrimSpace(key))
	return strings.HasPrefix(upper, "NEXT_PUBLIC_") ||
		strings.HasPrefix(upper, "VITE_") ||
		strings.HasPrefix(upper, "REACT_APP_") ||
		strings.HasPrefix(upper, "NUXT_PUBLIC_") ||
		strings.HasPrefix(upper, "GATSBY_") ||
		strings.HasPrefix(upper, "PUBLIC_")
}

// DeploymentLog represents a single log entry for a deployment or service deployment.
type DeploymentLog struct {
	ID                  int64      `json:"id"`
	DeploymentID        *uuid.UUID `json:"deployment_id,omitempty"`
	ServiceDeploymentID *uuid.UUID `json:"service_deployment_id,omitempty"`
	ServiceID           *uuid.UUID `json:"service_id,omitempty"`
	Timestamp           time.Time  `json:"timestamp"`
	Phase               string     `json:"phase"`  // source, build, startup, health, runtime
	Stream              string     `json:"stream"` // stdout, stderr, system
	Message             string     `json:"message"`
}

// Log phase constants
const (
	LogPhaseSource  = "source"
	LogPhaseBuild   = "build"
	LogPhaseStartup = "startup"
	LogPhaseHealth  = "health"
	LogPhaseRuntime = "runtime"
)

// Log stream constants
const (
	LogStreamStdout = "stdout"
	LogStreamStderr = "stderr"
	LogStreamSystem = "system"
)

// RefreshToken represents a stored refresh token for JWT rotation.
type RefreshToken struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	TokenHash string    `json:"-"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
	Revoked   bool      `json:"revoked"`
}

// Custom domain TLS status constants.
const (
	DomainTLSStatusPending           = "pending"
	DomainTLSStatusActive            = "active"
	DomainTLSStatusProxyUnconfigured = "proxy_unconfigured"
	DomainTLSStatusError             = "error"
)

// CustomDomain represents a verified or pending custom hostname bound to a project/service.
type CustomDomain struct {
	ID                      uuid.UUID  `json:"id"`
	ProjectID               uuid.UUID  `json:"project_id"`
	ServiceID               *uuid.UUID `json:"service_id,omitempty"`
	Domain                  string     `json:"domain"`
	VerificationToken       string     `json:"verification_token"`
	Verified                bool       `json:"verified"`
	TLSStatus               string     `json:"tls_status"`
	HTTPSActive             bool       `json:"https_active"`
	TargetPort              int        `json:"target_port"`
	VerificationRecordName  string     `json:"verification_record_name"`
	VerificationRecordValue string     `json:"verification_record_value"`
	CNAMEInstruction        string     `json:"cname_instruction,omitempty"`
	LastCheckedAt           *time.Time `json:"last_checked_at,omitempty"`
	LastError               *string    `json:"last_error,omitempty"`
	CreatedAt               time.Time  `json:"created_at"`
	UpdatedAt               time.Time  `json:"updated_at"`
}

// PopulateDNSInstructions fills computed DNS record guidance fields for UI and API consumers.
func (d *CustomDomain) PopulateDNSInstructions(ingressHost string) {
	if d == nil {
		return
	}
	d.HTTPSActive = d.Verified && d.TLSStatus == DomainTLSStatusActive
	d.VerificationRecordName = "_forgelab-verify." + d.Domain
	d.VerificationRecordValue = d.VerificationToken
	host := strings.TrimSpace(ingressHost)
	if host != "" {
		d.CNAMEInstruction = fmt.Sprintf("CNAME %s -> %s", d.Domain, host)
	} else {
		d.CNAMEInstruction = fmt.Sprintf("Point A or CNAME record for %s to your ForgeLAB host", d.Domain)
	}
}
