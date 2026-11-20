package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/forgelab/backend/internal/models"
)

var (
	ErrServiceNotFound = errors.New("service not found")
)

type ServiceService struct {
	db                                 *pgxpool.Pool
	listServicesForTest                func(ctx context.Context, projectID uuid.UUID) ([]*models.Service, error)
	listServicesByProjectsForTest      func(ctx context.Context, projectIDs []uuid.UUID) (map[uuid.UUID][]*models.Service, error)
	listActiveServicesForTest          func(ctx context.Context) ([]*models.Service, error)
	getServiceForTest                  func(ctx context.Context, serviceID uuid.UUID) (*models.Service, error)
	promoteServiceDeploymentForTest    func(ctx context.Context, serviceID, serviceDeploymentID uuid.UUID, containerID, imageTag string, hostPort *int) error
	updateServiceStatusForTest         func(ctx context.Context, serviceID uuid.UUID, status string, containerID *string, imageTag *string, hostPort *int) error
	updateServiceDeploymentModeForTest func(ctx context.Context, serviceID uuid.UUID, mode string) error
}

func NewServiceService(db *pgxpool.Pool) *ServiceService {
	return &ServiceService{db: db}
}

// SetListServicesForTest configures a test hook for ListServices.
func (s *ServiceService) SetListServicesForTest(fn func(ctx context.Context, projectID uuid.UUID) ([]*models.Service, error)) {
	s.listServicesForTest = fn
}

// SetListServicesByProjectsForTest configures a test hook for ListServicesByProjectIDs.
func (s *ServiceService) SetListServicesByProjectsForTest(fn func(ctx context.Context, projectIDs []uuid.UUID) (map[uuid.UUID][]*models.Service, error)) {
	s.listServicesByProjectsForTest = fn
}

// SetListActiveServicesForTest configures a test hook for ListActiveServices.
func (s *ServiceService) SetListActiveServicesForTest(fn func(ctx context.Context) ([]*models.Service, error)) {
	s.listActiveServicesForTest = fn
}

// SetGetServiceForTest configures a test hook for GetService.
func (s *ServiceService) SetGetServiceForTest(fn func(ctx context.Context, serviceID uuid.UUID) (*models.Service, error)) {
	s.getServiceForTest = fn
}

// SetPromoteServiceDeploymentForTest configures a test hook for PromoteServiceDeployment.
func (s *ServiceService) SetPromoteServiceDeploymentForTest(fn func(ctx context.Context, serviceID, serviceDeploymentID uuid.UUID, containerID, imageTag string, hostPort *int) error) {
	s.promoteServiceDeploymentForTest = fn
}

// SetUpdateServiceStatusForTest configures a test hook for UpdateServiceStatus.
func (s *ServiceService) SetUpdateServiceStatusForTest(fn func(ctx context.Context, serviceID uuid.UUID, status string, containerID *string, imageTag *string, hostPort *int) error) {
	s.updateServiceStatusForTest = fn
}

// SetUpdateServiceDeploymentModeForTest configures a test hook for UpdateServiceDeploymentMode.
func (s *ServiceService) SetUpdateServiceDeploymentModeForTest(fn func(ctx context.Context, serviceID uuid.UUID, mode string) error) {
	s.updateServiceDeploymentModeForTest = fn
}

// HasTestHooks reports whether test service hooks are configured.
func (s *ServiceService) HasTestHooks() bool {
	return s.listServicesForTest != nil || s.listServicesByProjectsForTest != nil || s.listActiveServicesForTest != nil || s.getServiceForTest != nil || s.promoteServiceDeploymentForTest != nil || s.updateServiceStatusForTest != nil || s.updateServiceDeploymentModeForTest != nil
}

// ListServices retrieves all services configured for a project.
func (s *ServiceService) ListServices(ctx context.Context, projectID uuid.UUID) ([]*models.Service, error) {
	if s.listServicesForTest != nil {
		return s.listServicesForTest(ctx, projectID)
	}
	if s.db == nil {
		return []*models.Service{}, nil
	}

	rows, err := s.db.Query(ctx,
		`SELECT id, project_id, source_id, name, role, source_path, runtime_type, framework, package_manager,
		        build_strategy, build_candidates, build_command, start_command, dockerfile_path, build_context,
		        internal_port, host_port, public_exposed, health_strategy, health_check_path, health_check_enabled,
		        status, container_id, image_tag, current_service_deployment_id, created_at, updated_at,
		        cpu_millicores, memory_mb, pids_limit, ephemeral_storage_mb,
		        COALESCE(classification, 'application'), COALESCE(image, ''), COALESCE(depends_on, '[]'::jsonb),
		        COALESCE(depends_on_conditions, '{}'::jsonb),
		        COALESCE(volumes, '[]'::jsonb), COALESCE(networks, '[]'::jsonb), COALESCE(healthcheck_config, '{}'::jsonb),
		        COALESCE(deployment_mode, 'standard')
		 FROM services WHERE project_id = $1 ORDER BY created_at ASC`,
		projectID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query services: %w", err)
	}
	defer rows.Close()

	var services []*models.Service
	for rows.Next() {
		svc := &models.Service{}
		var candidatesJSON, dependsOnJSON, depCondsJSON, volumesJSON, networksJSON, hcJSON []byte

		err := rows.Scan(
			&svc.ID, &svc.ProjectID, &svc.SourceID, &svc.Name, &svc.Role, &svc.SourcePath, &svc.RuntimeType,
			&svc.Framework, &svc.PackageManager, &svc.BuildStrategy, &candidatesJSON, &svc.BuildCommand,
			&svc.StartCommand, &svc.DockerfilePath, &svc.BuildContext, &svc.InternalPort, &svc.HostPort,
			&svc.PublicExposed, &svc.HealthStrategy, &svc.HealthCheckPath, &svc.HealthCheckEnabled,
			&svc.Status, &svc.ContainerID, &svc.ImageTag, &svc.CurrentServiceDeploymentID,
			&svc.CreatedAt, &svc.UpdatedAt,
			&svc.CpuMillicores, &svc.MemoryMB, &svc.PidsLimit, &svc.EphemeralStorageMB,
			&svc.Classification, &svc.Image, &dependsOnJSON, &depCondsJSON, &volumesJSON, &networksJSON, &hcJSON,
			&svc.DeploymentMode,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan service: %w", err)
		}

		if len(candidatesJSON) > 0 {
			if err := json.Unmarshal(candidatesJSON, &svc.BuildCandidates); err != nil {
				return nil, fmt.Errorf("failed to decode build_candidates for service %s: %w", svc.Name, err)
			}
		}
		if svc.BuildCandidates == nil {
			svc.BuildCandidates = []models.BuildCandidate{}
		}
		if len(dependsOnJSON) > 0 {
			if err := json.Unmarshal(dependsOnJSON, &svc.DependsOn); err != nil {
				return nil, fmt.Errorf("failed to decode depends_on for service %s: %w", svc.Name, err)
			}
		}
		if svc.DependsOn == nil {
			svc.DependsOn = []string{}
		}
		if len(depCondsJSON) > 0 {
			if err := json.Unmarshal(depCondsJSON, &svc.DependsOnConditions); err != nil {
				return nil, fmt.Errorf("failed to decode depends_on_conditions for service %s: %w", svc.Name, err)
			}
		}
		if svc.DependsOnConditions == nil {
			svc.DependsOnConditions = make(map[string]string)
		}
		if len(volumesJSON) > 0 {
			if err := json.Unmarshal(volumesJSON, &svc.Volumes); err != nil {
				return nil, fmt.Errorf("failed to decode volumes for service %s: %w", svc.Name, err)
			}
		}
		if svc.Volumes == nil {
			svc.Volumes = []models.VolumeMountConfig{}
		}
		if len(networksJSON) > 0 {
			if err := json.Unmarshal(networksJSON, &svc.Networks); err != nil {
				return nil, fmt.Errorf("failed to decode networks for service %s: %w", svc.Name, err)
			}
		}
		if svc.Networks == nil {
			svc.Networks = []string{}
		}
		if len(hcJSON) > 0 && string(hcJSON) != "{}" {
			if err := json.Unmarshal(hcJSON, &svc.HealthCheckConfig); err != nil {
				return nil, fmt.Errorf("failed to decode healthcheck_config for service %s: %w", svc.Name, err)
			}
		}

		populateServicePreviewURL(svc)
		services = append(services, svc)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating services: %w", err)
	}

	if services == nil {
		services = []*models.Service{}
	}

	return services, nil
}

// ListServicesByProjectIDs retrieves services for multiple projects in a single batch query (avoiding N+1).
func (s *ServiceService) ListServicesByProjectIDs(ctx context.Context, projectIDs []uuid.UUID) (map[uuid.UUID][]*models.Service, error) {
	if s.listServicesByProjectsForTest != nil {
		return s.listServicesByProjectsForTest(ctx, projectIDs)
	}
	result := make(map[uuid.UUID][]*models.Service)
	if s.db == nil || len(projectIDs) == 0 {
		return result, nil
	}

	rows, err := s.db.Query(ctx,
		`SELECT id, project_id, source_id, name, role, source_path, runtime_type, framework, package_manager,
		        build_strategy, build_candidates, build_command, start_command, dockerfile_path, build_context,
		        internal_port, host_port, public_exposed, health_strategy, health_check_path, health_check_enabled,
		        status, container_id, image_tag, current_service_deployment_id, created_at, updated_at,
		        cpu_millicores, memory_mb, pids_limit, ephemeral_storage_mb,
		        COALESCE(classification, 'application'), COALESCE(image, ''), COALESCE(depends_on, '[]'::jsonb),
		        COALESCE(depends_on_conditions, '{}'::jsonb),
		        COALESCE(volumes, '[]'::jsonb), COALESCE(networks, '[]'::jsonb), COALESCE(healthcheck_config, '{}'::jsonb),
		        COALESCE(deployment_mode, 'standard')
		 FROM services WHERE project_id = ANY($1) ORDER BY created_at ASC`,
		projectIDs,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to batch query services: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		svc := &models.Service{}
		var candidatesJSON, dependsOnJSON, depCondsJSON, volumesJSON, networksJSON, hcJSON []byte

		err := rows.Scan(
			&svc.ID, &svc.ProjectID, &svc.SourceID, &svc.Name, &svc.Role, &svc.SourcePath, &svc.RuntimeType,
			&svc.Framework, &svc.PackageManager, &svc.BuildStrategy, &candidatesJSON, &svc.BuildCommand,
			&svc.StartCommand, &svc.DockerfilePath, &svc.BuildContext, &svc.InternalPort, &svc.HostPort,
			&svc.PublicExposed, &svc.HealthStrategy, &svc.HealthCheckPath, &svc.HealthCheckEnabled,
			&svc.Status, &svc.ContainerID, &svc.ImageTag, &svc.CurrentServiceDeploymentID,
			&svc.CreatedAt, &svc.UpdatedAt,
			&svc.CpuMillicores, &svc.MemoryMB, &svc.PidsLimit, &svc.EphemeralStorageMB,
			&svc.Classification, &svc.Image, &dependsOnJSON, &depCondsJSON, &volumesJSON, &networksJSON, &hcJSON,
			&svc.DeploymentMode,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan batch service: %w", err)
		}

		if len(candidatesJSON) > 0 {
			if err := json.Unmarshal(candidatesJSON, &svc.BuildCandidates); err != nil {
				return nil, fmt.Errorf("failed to decode build_candidates for service %s: %w", svc.Name, err)
			}
		}
		if svc.BuildCandidates == nil {
			svc.BuildCandidates = []models.BuildCandidate{}
		}
		if len(dependsOnJSON) > 0 {
			if err := json.Unmarshal(dependsOnJSON, &svc.DependsOn); err != nil {
				return nil, fmt.Errorf("failed to decode depends_on for service %s: %w", svc.Name, err)
			}
		}
		if svc.DependsOn == nil {
			svc.DependsOn = []string{}
		}
		if len(depCondsJSON) > 0 {
			if err := json.Unmarshal(depCondsJSON, &svc.DependsOnConditions); err != nil {
				return nil, fmt.Errorf("failed to decode depends_on_conditions for service %s: %w", svc.Name, err)
			}
		}
		if svc.DependsOnConditions == nil {
			svc.DependsOnConditions = make(map[string]string)
		}
		if len(volumesJSON) > 0 {
			if err := json.Unmarshal(volumesJSON, &svc.Volumes); err != nil {
				return nil, fmt.Errorf("failed to decode volumes for service %s: %w", svc.Name, err)
			}
		}
		if svc.Volumes == nil {
			svc.Volumes = []models.VolumeMountConfig{}
		}
		if len(networksJSON) > 0 {
			if err := json.Unmarshal(networksJSON, &svc.Networks); err != nil {
				return nil, fmt.Errorf("failed to decode networks for service %s: %w", svc.Name, err)
			}
		}
		if svc.Networks == nil {
			svc.Networks = []string{}
		}
		if len(hcJSON) > 0 && string(hcJSON) != "{}" {
			if err := json.Unmarshal(hcJSON, &svc.HealthCheckConfig); err != nil {
				return nil, fmt.Errorf("failed to decode healthcheck_config for service %s: %w", svc.Name, err)
			}
		}

		populateServicePreviewURL(svc)
		result[svc.ProjectID] = append(result[svc.ProjectID], svc)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating batch services: %w", err)
	}

	return result, nil
}

// ListActiveServices retrieves all services that are currently marked as running or deploying, or have an assigned container.
func (s *ServiceService) ListActiveServices(ctx context.Context) ([]*models.Service, error) {
	if s.listActiveServicesForTest != nil {
		return s.listActiveServicesForTest(ctx)
	}
	if s.db == nil {
		return []*models.Service{}, nil
	}

	rows, err := s.db.Query(ctx,
		`SELECT id, project_id, source_id, name, role, source_path, runtime_type, framework, package_manager,
		        build_strategy, build_candidates, build_command, start_command, dockerfile_path, build_context,
		        internal_port, host_port, public_exposed, health_strategy, health_check_path, health_check_enabled,
		        status, container_id, image_tag, current_service_deployment_id, created_at, updated_at,
		        cpu_millicores, memory_mb, pids_limit, ephemeral_storage_mb,
		        COALESCE(classification, 'application'), COALESCE(deployment_mode, 'standard')
		 FROM services WHERE status IN ('running', 'degraded', 'deploying', 'starting', 'health_checking', 'stopped') ORDER BY created_at ASC`,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query active services: %w", err)
	}
	defer rows.Close()

	var services []*models.Service
	for rows.Next() {
		svc := &models.Service{}
		var candidatesJSON []byte

		err := rows.Scan(
			&svc.ID, &svc.ProjectID, &svc.SourceID, &svc.Name, &svc.Role, &svc.SourcePath, &svc.RuntimeType,
			&svc.Framework, &svc.PackageManager, &svc.BuildStrategy, &candidatesJSON, &svc.BuildCommand,
			&svc.StartCommand, &svc.DockerfilePath, &svc.BuildContext, &svc.InternalPort, &svc.HostPort,
			&svc.PublicExposed, &svc.HealthStrategy, &svc.HealthCheckPath, &svc.HealthCheckEnabled,
			&svc.Status, &svc.ContainerID, &svc.ImageTag, &svc.CurrentServiceDeploymentID,
			&svc.CreatedAt, &svc.UpdatedAt,
			&svc.CpuMillicores, &svc.MemoryMB, &svc.PidsLimit, &svc.EphemeralStorageMB,
			&svc.Classification, &svc.DeploymentMode,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan active service: %w", err)
		}

		if len(candidatesJSON) > 0 {
			if err := json.Unmarshal(candidatesJSON, &svc.BuildCandidates); err != nil {
				return nil, fmt.Errorf("failed to decode build_candidates for service %s: %w", svc.Name, err)
			}
		}
		if svc.BuildCandidates == nil {
			svc.BuildCandidates = []models.BuildCandidate{}
		}

		populateServicePreviewURL(svc)
		services = append(services, svc)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating active services: %w", err)
	}

	if services == nil {
		services = []*models.Service{}
	}
	return services, nil
}

// GetService retrieves a service by ID.
func (s *ServiceService) GetService(ctx context.Context, serviceID uuid.UUID) (*models.Service, error) {
	if s.getServiceForTest != nil {
		return s.getServiceForTest(ctx, serviceID)
	}
	if s.db == nil {
		return nil, ErrServiceNotFound
	}

	svc := &models.Service{}
	var candidatesJSON, dependsOnJSON, depCondsJSON, volumesJSON, networksJSON, hcJSON []byte

	err := s.db.QueryRow(ctx,
		`SELECT id, project_id, source_id, name, role, source_path, runtime_type, framework, package_manager,
		        build_strategy, build_candidates, build_command, start_command, dockerfile_path, build_context,
		        internal_port, host_port, public_exposed, health_strategy, health_check_path, health_check_enabled,
		        status, container_id, image_tag, current_service_deployment_id, created_at, updated_at,
		        cpu_millicores, memory_mb, pids_limit, ephemeral_storage_mb,
		        COALESCE(classification, 'application'), COALESCE(image, ''), COALESCE(depends_on, '[]'::jsonb),
		        COALESCE(depends_on_conditions, '{}'::jsonb),
		        COALESCE(volumes, '[]'::jsonb), COALESCE(networks, '[]'::jsonb), COALESCE(healthcheck_config, '{}'::jsonb),
		        COALESCE(deployment_mode, 'standard')
		 FROM services WHERE id = $1`,
		serviceID,
	).Scan(
		&svc.ID, &svc.ProjectID, &svc.SourceID, &svc.Name, &svc.Role, &svc.SourcePath, &svc.RuntimeType,
		&svc.Framework, &svc.PackageManager, &svc.BuildStrategy, &candidatesJSON, &svc.BuildCommand,
		&svc.StartCommand, &svc.DockerfilePath, &svc.BuildContext, &svc.InternalPort, &svc.HostPort,
		&svc.PublicExposed, &svc.HealthStrategy, &svc.HealthCheckPath, &svc.HealthCheckEnabled,
		&svc.Status, &svc.ContainerID, &svc.ImageTag, &svc.CurrentServiceDeploymentID,
		&svc.CreatedAt, &svc.UpdatedAt,
		&svc.CpuMillicores, &svc.MemoryMB, &svc.PidsLimit, &svc.EphemeralStorageMB,
		&svc.Classification, &svc.Image, &dependsOnJSON, &depCondsJSON, &volumesJSON, &networksJSON, &hcJSON,
		&svc.DeploymentMode,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrServiceNotFound
		}
		return nil, fmt.Errorf("failed to query service: %w", err)
	}

	if len(candidatesJSON) > 0 {
		if err := json.Unmarshal(candidatesJSON, &svc.BuildCandidates); err != nil {
			return nil, fmt.Errorf("failed to decode build_candidates for service %s: %w", svc.Name, err)
		}
	}
	if svc.BuildCandidates == nil {
		svc.BuildCandidates = []models.BuildCandidate{}
	}
	if len(dependsOnJSON) > 0 {
		if err := json.Unmarshal(dependsOnJSON, &svc.DependsOn); err != nil {
			return nil, fmt.Errorf("failed to decode depends_on for service %s: %w", svc.Name, err)
		}
	}
	if svc.DependsOn == nil {
		svc.DependsOn = []string{}
	}
	if len(depCondsJSON) > 0 {
		if err := json.Unmarshal(depCondsJSON, &svc.DependsOnConditions); err != nil {
			return nil, fmt.Errorf("failed to decode depends_on_conditions for service %s: %w", svc.Name, err)
		}
	}
	if svc.DependsOnConditions == nil {
		svc.DependsOnConditions = make(map[string]string)
	}
	if len(volumesJSON) > 0 {
		if err := json.Unmarshal(volumesJSON, &svc.Volumes); err != nil {
			return nil, fmt.Errorf("failed to decode volumes for service %s: %w", svc.Name, err)
		}
	}
	if svc.Volumes == nil {
		svc.Volumes = []models.VolumeMountConfig{}
	}
	if len(networksJSON) > 0 {
		if err := json.Unmarshal(networksJSON, &svc.Networks); err != nil {
			return nil, fmt.Errorf("failed to decode networks for service %s: %w", svc.Name, err)
		}
	}
	if svc.Networks == nil {
		svc.Networks = []string{}
	}
	if len(hcJSON) > 0 && string(hcJSON) != "{}" {
		if err := json.Unmarshal(hcJSON, &svc.HealthCheckConfig); err != nil {
			return nil, fmt.Errorf("failed to decode healthcheck_config for service %s: %w", svc.Name, err)
		}
	}

	populateServicePreviewURL(svc)
	return svc, nil
}

// GetServiceByID is an alias for GetService satisfying the websocket.ServiceResolver interface.
func (s *ServiceService) GetServiceByID(ctx context.Context, serviceID uuid.UUID) (*models.Service, error) {
	return s.GetService(ctx, serviceID)
}

func populateServicePreviewURL(svc *models.Service) {
	if svc == nil {
		return
	}
	isInternal := svc.Classification == models.ClassificationInfrastructure ||
		svc.Classification == models.ClassificationWorker ||
		svc.Classification == models.ClassificationJob
	isFrontend := !isInternal && (svc.Role == models.RoleFrontend || strings.Contains(strings.ToLower(svc.Name), "frontend"))
	isPublic := !isInternal && (svc.PublicExposed || isFrontend)

	if isPublic && svc.HostPort != nil && *svc.HostPort > 0 && (svc.Status == models.ServiceStatusRunning || svc.Status == models.ServiceStatusDegraded) {
		host := ResolveAuthoritativeHost()
		url := fmt.Sprintf("http://%s:%d", host, *svc.HostPort)
		svc.PreviewURL = &url
	} else {
		svc.PreviewURL = nil
	}
}

// CreateService inserts a new service.
func (s *ServiceService) CreateService(ctx context.Context, svc *models.Service) error {
	if s.db == nil {
		return nil
	}

	if svc.ID == uuid.Nil {
		svc.ID = uuid.New()
	}
	now := time.Now()
	svc.CreatedAt = now
	svc.UpdatedAt = now

	if svc.CpuMillicores <= 0 {
		svc.CpuMillicores = 1000
	}
	if svc.MemoryMB <= 0 {
		svc.MemoryMB = 1024
	}
	if svc.PidsLimit <= 0 {
		svc.PidsLimit = 256
	}
	if svc.Classification == "" {
		svc.Classification = models.ClassificationApplication
	}
	if svc.DeploymentMode == "" {
		svc.DeploymentMode = models.DeploymentModeStandard
	}

	candidatesJSON, _ := json.Marshal(svc.BuildCandidates)
	if len(candidatesJSON) == 0 {
		candidatesJSON = []byte("[]")
	}
	dependsOnJSON, _ := json.Marshal(svc.DependsOn)
	if len(dependsOnJSON) == 0 {
		dependsOnJSON = []byte("[]")
	}
	depCondsJSON, _ := json.Marshal(svc.DependsOnConditions)
	if len(depCondsJSON) == 0 {
		depCondsJSON = []byte("{}")
	}
	volumesJSON, _ := json.Marshal(svc.Volumes)
	if len(volumesJSON) == 0 {
		volumesJSON = []byte("[]")
	}
	networksJSON, _ := json.Marshal(svc.Networks)
	if len(networksJSON) == 0 {
		networksJSON = []byte("[]")
	}
	var hcJSON []byte
	if svc.HealthCheckConfig != nil {
		hcJSON, _ = json.Marshal(svc.HealthCheckConfig)
	}
	if len(hcJSON) == 0 {
		hcJSON = []byte("{}")
	}

	_, err := s.db.Exec(ctx,
		`INSERT INTO services (
			id, project_id, source_id, name, role, source_path, runtime_type, framework, package_manager,
			build_strategy, build_candidates, build_command, start_command, dockerfile_path, build_context,
			internal_port, host_port, public_exposed, health_strategy, health_check_path, health_check_enabled,
			status, container_id, image_tag, current_service_deployment_id, created_at, updated_at,
			cpu_millicores, memory_mb, pids_limit, ephemeral_storage_mb,
			classification, image, depends_on, depends_on_conditions, volumes, networks, healthcheck_config,
			deployment_mode
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9,
			$10, $11, $12, $13, $14, $15,
			$16, $17, $18, $19, $20, $21,
			$22, $23, $24, $25, $26, $27,
			$28, $29, $30, $31,
			$32, $33, $34, $35, $36, $37, $38,
			$39
		)`,
		svc.ID, svc.ProjectID, svc.SourceID, svc.Name, svc.Role, svc.SourcePath, svc.RuntimeType,
		svc.Framework, svc.PackageManager, svc.BuildStrategy, candidatesJSON, svc.BuildCommand,
		svc.StartCommand, svc.DockerfilePath, svc.BuildContext, svc.InternalPort, svc.HostPort,
		svc.PublicExposed, svc.HealthStrategy, svc.HealthCheckPath, svc.HealthCheckEnabled,
		svc.Status, svc.ContainerID, svc.ImageTag, svc.CurrentServiceDeploymentID,
		svc.CreatedAt, svc.UpdatedAt,
		svc.CpuMillicores, svc.MemoryMB, svc.PidsLimit, svc.EphemeralStorageMB,
		svc.Classification, svc.Image, dependsOnJSON, depCondsJSON, volumesJSON, networksJSON, hcJSON,
		svc.DeploymentMode,
	)
	if err != nil {
		return fmt.Errorf("failed to insert service: %w", err)
	}

	slog.Info("service created", "service_id", svc.ID, "project_id", svc.ProjectID, "name", svc.Name)
	return nil
}

// CreateServiceTx inserts a new service inside an active database transaction.
func (s *ServiceService) CreateServiceTx(ctx context.Context, tx pgx.Tx, svc *models.Service) error {
	if tx == nil {
		return s.CreateService(ctx, svc)
	}

	if svc.ID == uuid.Nil {
		svc.ID = uuid.New()
	}
	now := time.Now()
	svc.CreatedAt = now
	svc.UpdatedAt = now

	if svc.CpuMillicores <= 0 {
		svc.CpuMillicores = 1000
	}
	if svc.MemoryMB <= 0 {
		svc.MemoryMB = 1024
	}
	if svc.PidsLimit <= 0 {
		svc.PidsLimit = 256
	}
	if svc.Classification == "" {
		svc.Classification = models.ClassificationApplication
	}
	if svc.DeploymentMode == "" {
		svc.DeploymentMode = models.DeploymentModeStandard
	}

	candidatesJSON, _ := json.Marshal(svc.BuildCandidates)
	if len(candidatesJSON) == 0 {
		candidatesJSON = []byte("[]")
	}
	dependsOnJSON, _ := json.Marshal(svc.DependsOn)
	if len(dependsOnJSON) == 0 {
		dependsOnJSON = []byte("[]")
	}
	depCondsJSON, _ := json.Marshal(svc.DependsOnConditions)
	if len(depCondsJSON) == 0 {
		depCondsJSON = []byte("{}")
	}
	volumesJSON, _ := json.Marshal(svc.Volumes)
	if len(volumesJSON) == 0 {
		volumesJSON = []byte("[]")
	}
	networksJSON, _ := json.Marshal(svc.Networks)
	if len(networksJSON) == 0 {
		networksJSON = []byte("[]")
	}
	var hcJSON []byte
	if svc.HealthCheckConfig != nil {
		hcJSON, _ = json.Marshal(svc.HealthCheckConfig)
	}
	if len(hcJSON) == 0 {
		hcJSON = []byte("{}")
	}

	_, err := tx.Exec(ctx,
		`INSERT INTO services (
			id, project_id, source_id, name, role, source_path, runtime_type, framework, package_manager,
			build_strategy, build_candidates, build_command, start_command, dockerfile_path, build_context,
			internal_port, host_port, public_exposed, health_strategy, health_check_path, health_check_enabled,
			status, container_id, image_tag, current_service_deployment_id, created_at, updated_at,
			cpu_millicores, memory_mb, pids_limit, ephemeral_storage_mb,
			classification, image, depends_on, depends_on_conditions, volumes, networks, healthcheck_config,
			deployment_mode
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9,
			$10, $11, $12, $13, $14, $15,
			$16, $17, $18, $19, $20, $21,
			$22, $23, $24, $25, $26, $27,
			$28, $29, $30, $31,
			$32, $33, $34, $35, $36, $37, $38,
			$39
		)`,
		svc.ID, svc.ProjectID, svc.SourceID, svc.Name, svc.Role, svc.SourcePath, svc.RuntimeType,
		svc.Framework, svc.PackageManager, svc.BuildStrategy, candidatesJSON, svc.BuildCommand,
		svc.StartCommand, svc.DockerfilePath, svc.BuildContext, svc.InternalPort, svc.HostPort,
		svc.PublicExposed, svc.HealthStrategy, svc.HealthCheckPath, svc.HealthCheckEnabled,
		svc.Status, svc.ContainerID, svc.ImageTag, svc.CurrentServiceDeploymentID,
		svc.CreatedAt, svc.UpdatedAt,
		svc.CpuMillicores, svc.MemoryMB, svc.PidsLimit, svc.EphemeralStorageMB,
		svc.Classification, svc.Image, dependsOnJSON, depCondsJSON, volumesJSON, networksJSON, hcJSON,
		svc.DeploymentMode,
	)
	if err != nil {
		return fmt.Errorf("failed to insert service in tx: %w", err)
	}

	slog.Info("service created in tx", "service_id", svc.ID, "project_id", svc.ProjectID, "name", svc.Name)
	return nil
}

// UpdateServiceStatus updates a service's status and runtime container/port fields.
func (s *ServiceService) UpdateServiceStatus(
	ctx context.Context,
	serviceID uuid.UUID,
	status string,
	containerID *string,
	imageTag *string,
	hostPort *int,
) error {
	if s.updateServiceStatusForTest != nil {
		return s.updateServiceStatusForTest(ctx, serviceID, status, containerID, imageTag, hostPort)
	}
	if s.db == nil {
		return nil
	}

	_, err := s.db.Exec(ctx,
		`UPDATE services SET
		 status = $2,
		 container_id = COALESCE($3, container_id),
		 image_tag = COALESCE($4, image_tag),
		 host_port = COALESCE($5, host_port),
		 updated_at = NOW()
		 WHERE id = $1`,
		serviceID, status, containerID, imageTag, hostPort,
	)
	if err != nil {
		return fmt.Errorf("failed to update service status: %w", err)
	}

	return nil
}

// PromoteServiceDeployment updates the service record after a successful service deployment.
func (s *ServiceService) PromoteServiceDeployment(
	ctx context.Context,
	serviceID uuid.UUID,
	serviceDeploymentID uuid.UUID,
	containerID string,
	imageTag string,
	hostPort *int,
) error {
	if s.promoteServiceDeploymentForTest != nil {
		return s.promoteServiceDeploymentForTest(ctx, serviceID, serviceDeploymentID, containerID, imageTag, hostPort)
	}
	if s.db == nil {
		return nil
	}

	res, err := s.db.Exec(ctx,
		`UPDATE services SET
		 status = $2,
		 current_service_deployment_id = $3,
		 container_id = $4,
		 image_tag = $5,
		 host_port = $6,
		 updated_at = NOW()
		 WHERE id = $1
		   AND (
		       current_service_deployment_id IS NULL
		       OR (
		           SELECT deploy_number FROM service_deployments WHERE id = $3
		       ) >= (
		           SELECT COALESCE(deploy_number, 0) FROM service_deployments WHERE id = services.current_service_deployment_id
		       )
		   )`,
		serviceID, models.ServiceStatusRunning, serviceDeploymentID, containerID, imageTag, hostPort,
	)
	if err != nil {
		return fmt.Errorf("failed to promote service deployment: %w", err)
	}

	if res.RowsAffected() == 0 {
		return fmt.Errorf("service deployment %s cannot be promoted: superseded by newer active deployment", serviceDeploymentID)
	}

	return nil
}

// UpdateServiceInternalPort updates the effective internal port for a service in the database.
func (s *ServiceService) UpdateServiceInternalPort(ctx context.Context, serviceID uuid.UUID, internalPort int) error {
	if s.db == nil || internalPort <= 0 {
		return nil
	}
	_, err := s.db.Exec(ctx, `UPDATE services SET internal_port = $2, updated_at = NOW() WHERE id = $1`, serviceID, internalPort)
	return err
}

// CalculateProjectStatus derives overall project state from individual service coarse statuses.
// Valid coarse service statuses: ServiceStatusInactive, ServiceStatusDeploying, ServiceStatusRunning, ServiceStatusDegraded, ServiceStatusStopped, ServiceStatusFailed.
func CalculateProjectStatus(services []*models.Service) string {
	if len(services) == 0 {
		return models.ProjectStatusInactive
	}

	var runningCount, degradedCount, failedCount, stoppedCount, deployingCount, inactiveCount int
	var nonJobCount, nonJobRunningCount, nonJobDegradedCount int

	for _, svc := range services {
		isJob := svc.Classification == models.ClassificationJob
		if !isJob {
			nonJobCount++
		}

		switch svc.Status {
		case models.ServiceStatusRunning:
			runningCount++
			if !isJob {
				nonJobRunningCount++
			}
		case models.ServiceStatusDegraded:
			degradedCount++
			if !isJob {
				nonJobDegradedCount++
			}
		case models.ServiceStatusDeploying:
			deployingCount++
		case models.ServiceStatusFailed:
			failedCount++
		case models.ServiceStatusStopped:
			stoppedCount++
		case models.ServiceStatusInactive:
			inactiveCount++
		default:
			inactiveCount++
		}
	}

	// 1. Any deploying service makes the project deploying
	if deployingCount > 0 {
		return models.ProjectStatusDeploying
	}

	// 2. Any failed service makes the project failed or partially_running
	if failedCount > 0 {
		if runningCount > 0 || degradedCount > 0 {
			return models.ProjectStatusPartiallyRunning
		}
		return models.ProjectStatusFailed
	}

	// 3. Any degraded service makes the project degraded (when remaining active services are running/degraded) or partially_running
	if degradedCount > 0 {
		if (nonJobCount > 0 && (nonJobRunningCount+nonJobDegradedCount) == nonJobCount) || (runningCount+degradedCount) == len(services) {
			return models.ProjectStatusDegraded
		}
		return models.ProjectStatusPartiallyRunning
	}

	// 4. All non-job services running (and any jobs completed/stopped or no non-jobs) -> running
	if nonJobCount > 0 && nonJobRunningCount == nonJobCount {
		return models.ProjectStatusRunning
	}

	// 5. All running -> running (for cases with only jobs or uniform services)
	if runningCount == len(services) {
		return models.ProjectStatusRunning
	}

	// 6. Partial running (some running, others stopped)
	if runningCount > 0 {
		return models.ProjectStatusPartiallyRunning
	}

	// 7. All stopped -> stopped
	if stoppedCount == len(services) {
		return models.ProjectStatusStopped
	}

	// 8. Inactive default
	return models.ProjectStatusInactive
}

// UpdateServiceResources updates the configurable resource limits for a service.
func (s *ServiceService) UpdateServiceResources(ctx context.Context, serviceID uuid.UUID, cfg models.ResourceConfig) error {
	if s.db == nil {
		return nil
	}

	_, err := s.db.Exec(ctx,
		`UPDATE services SET
		 cpu_millicores = $2,
		 memory_mb = $3,
		 pids_limit = $4,
		 ephemeral_storage_mb = $5,
		 updated_at = NOW()
		 WHERE id = $1`,
		serviceID, cfg.CpuMillicores, cfg.MemoryMB, cfg.PidsLimit, cfg.EphemeralStorageMB,
	)
	if err != nil {
		return fmt.Errorf("failed to update service resources: %w", err)
	}

	slog.Info("service resources updated", "service_id", serviceID, "cpu", cfg.CpuMillicores, "mem", cfg.MemoryMB, "pids", cfg.PidsLimit)
	return nil
}

// UpdateServiceVolumes updates the volumes configuration for a service.
func (s *ServiceService) UpdateServiceVolumes(ctx context.Context, serviceID uuid.UUID, volumes []models.VolumeMountConfig) error {
	if s.db == nil {
		return nil
	}
	volsJSON, err := json.Marshal(volumes)
	if err != nil {
		return fmt.Errorf("failed to marshal volumes: %w", err)
	}
	_, err = s.db.Exec(ctx,
		`UPDATE services SET volumes = $2, updated_at = NOW() WHERE id = $1`,
		serviceID, volsJSON,
	)
	if err != nil {
		return fmt.Errorf("failed to update service volumes: %w", err)
	}
	return nil
}

// UpdateServiceDeploymentMode updates a service's deployment mode ('standard' or 'blue_green').
func (s *ServiceService) UpdateServiceDeploymentMode(ctx context.Context, serviceID uuid.UUID, mode string) error {
	normalized := strings.ToLower(strings.TrimSpace(mode))
	if !models.IsValidDeploymentMode(normalized) {
		return fmt.Errorf("invalid deployment mode %q: must be 'standard' or 'blue_green'", mode)
	}
	if s.updateServiceDeploymentModeForTest != nil {
		return s.updateServiceDeploymentModeForTest(ctx, serviceID, normalized)
	}
	if s.db == nil {
		return nil
	}

	res, err := s.db.Exec(ctx,
		`UPDATE services SET deployment_mode = $2, updated_at = NOW() WHERE id = $1`,
		serviceID, normalized,
	)
	if err != nil {
		return fmt.Errorf("failed to update service deployment mode: %w", err)
	}
	if res.RowsAffected() == 0 {
		return ErrServiceNotFound
	}

	slog.Info("service deployment mode updated", "service_id", serviceID, "deployment_mode", normalized)
	return nil
}
