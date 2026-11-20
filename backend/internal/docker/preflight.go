package docker

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/moby/moby/client"

	"github.com/forgelab/backend/internal/discovery"
	"github.com/forgelab/backend/internal/envparser"
	"github.com/forgelab/backend/internal/models"
	"github.com/forgelab/backend/internal/security"
	"github.com/forgelab/backend/internal/services"
)

var validNetworkNameRegex = regexp.MustCompile(`^[a-zA-Z0-9_\-]+$`)

// PreflightValidationError represents a failure during deployment preflight inspection.
type PreflightValidationError struct {
	ServiceName string
	Field       string
	Message     string
	Err         error
}

func (e *PreflightValidationError) Error() string {
	if e.ServiceName != "" {
		if e.Field != "" {
			return fmt.Sprintf("service '%s' (%s): %s", e.ServiceName, e.Field, e.Message)
		}
		return fmt.Sprintf("service '%s': %s", e.ServiceName, e.Message)
	}
	return e.Message
}

func (e *PreflightValidationError) Unwrap() error {
	return e.Err
}

// PreflightOptions contains parameters for validating a release or service deployment.
type PreflightOptions struct {
	Project             *models.Project
	Deployments         []*models.ServiceDeployment
	ServicesMap         map[string]*models.Service
	PathValidator       *security.PathValidator
	SourceService       *services.SourceService
	SecretService       *services.SecretService
	DockerClient        client.APIClient
	IsServiceDeployment bool
}

// ValidateDeploymentPreflight inspects the entire deployment plan before any build or container action begins.
// It verifies:
// 1. Service name uniqueness
// 2. Dependency existence and absence of cycles
// 3. Build strategy compliance (image vs dockerfile vs auto)
// 4. Dockerfile existence for dockerfile-based builds
// 5. Port validity (1-65535)
// 6. Network name formatting
// 7. Volume syntax and path boundary integrity
func ValidateDeploymentPreflight(ctx context.Context, opts PreflightOptions) error {
	if len(opts.Deployments) == 0 {
		return &PreflightValidationError{Message: "deployment plan contains no services"}
	}

	nameMap := make(map[string]*models.ServiceDeployment, len(opts.Deployments))

	// 1. Service uniqueness and index building
	for _, sd := range opts.Deployments {
		lowerName := strings.ToLower(strings.TrimSpace(sd.ServiceName))
		if lowerName == "" {
			return &PreflightValidationError{
				ServiceName: sd.ServiceName,
				Field:       "name",
				Message:     "service name cannot be empty",
			}
		}
		if _, exists := nameMap[lowerName]; exists {
			return &PreflightValidationError{
				ServiceName: sd.ServiceName,
				Field:       "name",
				Message:     fmt.Sprintf("duplicate service name '%s' in deployment plan", sd.ServiceName),
			}
		}
		nameMap[lowerName] = sd
	}

	// 2 & 3. Authoritative dependency graph validation
	if opts.IsServiceDeployment {
		// Independent service deployment: verify dependencies exist in project and conditions are valid
		for _, sd := range opts.Deployments {
			for _, dep := range sd.DependsOn {
				trimmedDep := strings.TrimSpace(dep)
				if trimmedDep == "" {
					continue
				}
				if strings.EqualFold(trimmedDep, sd.ServiceName) {
					return &PreflightValidationError{
						ServiceName: sd.ServiceName,
						Field:       "depends_on",
						Message:     "self-dependency is not allowed",
					}
				}

				inProject := false
				if opts.ServicesMap != nil {
					_, inProject = opts.ServicesMap[trimmedDep]
					if !inProject {
						for sName := range opts.ServicesMap {
							if strings.EqualFold(sName, trimmedDep) {
								inProject = true
								break
							}
						}
					}
				}
				if !inProject {
					return &PreflightValidationError{
						ServiceName: sd.ServiceName,
						Field:       "depends_on",
						Message:     fmt.Sprintf("dependency '%s' does not exist in project", dep),
					}
				}

				// Validate dependency condition
				if sd.DependsOnConditions != nil {
					if cond, ok := sd.DependsOnConditions[dep]; ok && cond != "" {
						if !discovery.IsSupportedDependencyCondition(cond) {
							return &PreflightValidationError{
								ServiceName: sd.ServiceName,
								Field:       "depends_on_conditions",
								Message:     fmt.Sprintf("unsupported dependency condition '%s' for dependency '%s'", cond, dep),
							}
						}
					}
				}
			}

			// Validate any conditions in DependsOnConditions map
			if sd.DependsOnConditions != nil {
				for condService, cond := range sd.DependsOnConditions {
					if !discovery.IsSupportedDependencyCondition(cond) {
						return &PreflightValidationError{
							ServiceName: sd.ServiceName,
							Field:       "depends_on_conditions",
							Message:     fmt.Sprintf("unsupported dependency condition '%s' for service '%s'", cond, condService),
						}
					}
				}
			}
		}
	} else {
		// Release deployment: use authoritative ValidateAndBuildDAG
		nodes := make([]discovery.ServiceNode, len(opts.Deployments))
		for i, sd := range opts.Deployments {
			nodes[i] = discovery.ServiceNode{
				Name:                sd.ServiceName,
				DependsOn:           sd.DependsOn,
				DependsOnConditions: sd.DependsOnConditions,
			}
		}
		if _, _, err := discovery.ValidateAndBuildDAG(nodes); err != nil {
			var svcName string
			if dge, ok := err.(*discovery.DependencyGraphError); ok && dge.ServiceName != "" {
				svcName = dge.ServiceName
			}
			return &PreflightValidationError{
				ServiceName: svcName,
				Field:       "depends_on",
				Message:     err.Error(),
				Err:         err,
			}
		}
	}

	// Validate service network connectivity for depends_on relationships
	var planJSON []byte
	var projectID uuid.UUID
	if opts.Project != nil {
		planJSON = opts.Project.DeploymentPlan
		projectID = opts.Project.ID
	}
	netConfigMap := ExtractNetworkConfigMap(planJSON)

	deploysByName := make(map[string]*models.ServiceDeployment)
	for _, sd := range opts.Deployments {
		deploysByName[sd.ServiceName] = sd
	}

	for _, sd := range opts.Deployments {
		var sNets []string
		if len(sd.Networks) > 0 {
			sNets = sd.Networks
		} else if svc := opts.ServicesMap[sd.ServiceName]; svc != nil && len(svc.Networks) > 0 {
			sNets = svc.Networks
		}

		for _, depName := range sd.DependsOn {
			var depNets []string
			if depSD, ok := deploysByName[depName]; ok {
				if len(depSD.Networks) > 0 {
					depNets = depSD.Networks
				} else if depSvc := opts.ServicesMap[depName]; depSvc != nil && len(depSvc.Networks) > 0 {
					depNets = depSvc.Networks
				}
			} else if depSvc := opts.ServicesMap[depName]; depSvc != nil {
				depNets = depSvc.Networks
			}

			if !DoServicesShareNetwork(projectID, sNets, depNets, netConfigMap) {
				return &PreflightValidationError{
					ServiceName: sd.ServiceName,
					Field:       "depends_on",
					Message: fmt.Sprintf("invalid dependency relationship: service '%s' depends on '%s', but they do not share an effective Docker network (%v vs %v); attach both services to a shared network (e.g. 'default' or a common custom network) to allow communication",
						sd.ServiceName, depName, sNets, depNets),
				}
			}
		}
	}

	// 4. Service-specific preflight checks
	for _, sd := range opts.Deployments {
		var svc *models.Service
		if opts.ServicesMap != nil {
			svc = opts.ServicesMap[sd.ServiceName]
		}

		buildStrategy := sd.BuildStrategy
		if buildStrategy == "" && svc != nil {
			buildStrategy = svc.BuildStrategy
		}
		classification := sd.Classification
		if classification == "" && svc != nil {
			classification = svc.Classification
		}

		// A. Image strategy validation: strict requirement for non-empty image name
		if buildStrategy == models.BuildStrategyImage || classification == models.ClassificationInfrastructure {
			img := strings.TrimSpace(sd.Image)
			if img == "" && svc != nil {
				img = strings.TrimSpace(svc.Image)
			}
			if img == "" {
				return &PreflightValidationError{
					ServiceName: sd.ServiceName,
					Field:       "image",
					Message:     "build strategy 'image' requires a valid non-empty image reference",
				}
			}
			if strings.ContainsAny(img, " \t\r\n") {
				return &PreflightValidationError{
					ServiceName: sd.ServiceName,
					Field:       "image",
					Message:     fmt.Sprintf("invalid image reference '%s' (contains whitespace)", img),
				}
			}
		}

		// B. Dockerfile strategy validation: requires real Dockerfile and verifies path
		if buildStrategy == models.BuildStrategyDockerfile {
			dockerfilePath := strings.TrimSpace(sd.DockerfilePath)
			if dockerfilePath == "" && svc != nil {
				dockerfilePath = strings.TrimSpace(svc.DockerfilePath)
			}
			if dockerfilePath == "" {
				dockerfilePath = "Dockerfile"
			}

			// If project root is locally available (not remote agent), verify Dockerfile on disk
			if opts.Project != nil && opts.Project.SourceType != models.SourceTypeLocalAgent && opts.Project.RepositoryPath != "" && opts.PathValidator != nil {
				sourcePath := ""
				buildCtx := sd.BuildContext
				if svc != nil {
					sourcePath = svc.SourcePath
					if buildCtx == "" {
						buildCtx = svc.BuildContext
					}
				}
				_, _, err := opts.PathValidator.ValidateServiceBuildPaths(
					opts.Project.RepositoryPath,
					sourcePath,
					buildCtx,
					dockerfilePath,
					false,
				)
				if err != nil {
					return &PreflightValidationError{
						ServiceName: sd.ServiceName,
						Field:       "dockerfile",
						Message:     fmt.Sprintf("Dockerfile validation failed: %v", err),
					}
				}
			}
		}

		// C. Auto strategy validation for Node.js / Next.js services
		if (buildStrategy == models.BuildStrategyAuto || buildStrategy == "") && classification != models.ClassificationInfrastructure {
			rt := sd.RuntimeType
			if rt == "" && svc != nil {
				rt = svc.RuntimeType
			}
			isNode := strings.HasPrefix(rt, "next") || strings.HasPrefix(rt, "node") || strings.Contains(rt, "vite") || rt == "express" || rt == "fastify" || rt == "nestjs" || rt == "react" || rt == "vue" || rt == "svelte"

			if isNode && opts.Project != nil && opts.Project.SourceType != models.SourceTypeLocalAgent && opts.Project.RepositoryPath != "" && opts.PathValidator != nil {
				sourcePath := ""
				buildCtx := sd.BuildContext
				if svc != nil {
					sourcePath = svc.SourcePath
					if buildCtx == "" {
						buildCtx = svc.BuildContext
					}
				}
				svcDir, _, err := opts.PathValidator.ValidateServiceBuildPaths(
					opts.Project.RepositoryPath,
					sourcePath,
					buildCtx,
					"",
					true,
				)
				if err != nil {
					return &PreflightValidationError{
						ServiceName: sd.ServiceName,
						Field:       "service_root",
						Message:     fmt.Sprintf("Service directory validation failed: %v", err),
					}
				}

				pkgPath := filepath.Join(svcDir, "package.json")
				pkgBytes, err := os.ReadFile(pkgPath)
				if err != nil {
					if os.IsNotExist(err) {
						return &PreflightValidationError{
							ServiceName: sd.ServiceName,
							Field:       "package.json",
							Message:     fmt.Sprintf("package.json not found in service directory %q. Verify that the service root directory is set correctly.", sourcePath),
						}
					}
					return &PreflightValidationError{
						ServiceName: sd.ServiceName,
						Field:       "package.json",
						Message:     fmt.Sprintf("failed to read package.json in service directory: %v", err),
					}
				}

				var pkg struct {
					Scripts         map[string]string `json:"scripts"`
					Dependencies    map[string]string `json:"dependencies"`
					DevDependencies map[string]string `json:"devDependencies"`
					Prisma          any               `json:"prisma"`
				}
				if err := json.Unmarshal(pkgBytes, &pkg); err != nil {
					return &PreflightValidationError{
						ServiceName: sd.ServiceName,
						Field:       "package.json",
						Message:     fmt.Sprintf("invalid JSON in package.json: %v", err),
					}
				}

				// Check required scripts for Next.js
				if rt == "nextjs" {
					if _, hasBuild := pkg.Scripts["build"]; !hasBuild {
						return &PreflightValidationError{
							ServiceName: sd.ServiceName,
							Field:       "scripts",
							Message:     "Next.js service requires a 'build' script in package.json (e.g. \"build\": \"next build\").",
						}
					}
				}

				// Check Prisma schema presence when Prisma lifecycle script is configured
				hasPrismaScript := false
				var prismaCmd string
				for scriptName, scriptCmd := range pkg.Scripts {
					if (scriptName == "postinstall" || scriptName == "preinstall" || scriptName == "build") && strings.Contains(scriptCmd, "prisma") {
						hasPrismaScript = true
						prismaCmd = scriptCmd
						break
					}
				}

				if hasPrismaScript {
					var customSchema string
					if pkg.Prisma != nil {
						switch v := pkg.Prisma.(type) {
						case string:
							customSchema = v
						case map[string]any:
							if s, ok := v["schema"].(string); ok {
								customSchema = s
							}
						}
					}

					schemaFound := false
					var checkedPaths []string
					if customSchema != "" {
						customPath := filepath.Join(svcDir, filepath.Clean(customSchema))
						checkedPaths = append(checkedPaths, customSchema)
						if st, err := os.Stat(customPath); err == nil && !st.IsDir() {
							schemaFound = true
						}
					}
					if !schemaFound {
						std1 := filepath.Join(svcDir, "prisma", "schema.prisma")
						checkedPaths = append(checkedPaths, "prisma/schema.prisma")
						if st, err := os.Stat(std1); err == nil && !st.IsDir() {
							schemaFound = true
						}
					}
					if !schemaFound {
						std2 := filepath.Join(svcDir, "schema.prisma")
						checkedPaths = append(checkedPaths, "schema.prisma")
						if st, err := os.Stat(std2); err == nil && !st.IsDir() {
							schemaFound = true
						}
					}
					if !schemaFound {
						prismaDir := filepath.Join(svcDir, "prisma")
						checkedPaths = append(checkedPaths, "prisma/*.prisma")
						if st, err := os.Stat(prismaDir); err == nil && st.IsDir() {
							_ = filepath.Walk(prismaDir, func(p string, fi os.FileInfo, err error) error {
								if err == nil && !fi.IsDir() && strings.HasSuffix(strings.ToLower(fi.Name()), ".prisma") {
									schemaFound = true
									return filepath.SkipAll
								}
								return nil
							})
						}
					}

					if !schemaFound {
						return &PreflightValidationError{
							ServiceName: sd.ServiceName,
							Field:       "prisma",
							Message:     fmt.Sprintf("Prisma lifecycle script detected (%q), but no Prisma schema found at checked paths: %s. Ensure your schema file is committed to the repository and not excluded by .dockerignore.", prismaCmd, strings.Join(checkedPaths, ", ")),
						}
					}
				}
			}
		}

		// D. Port validation
		intPort := sd.InternalPort
		if intPort <= 0 && svc != nil {
			intPort = svc.InternalPort
		}
		if intPort < 0 || intPort > 65535 {
			return &PreflightValidationError{
				ServiceName: sd.ServiceName,
				Field:       "internal_port",
				Message:     fmt.Sprintf("port %d out of valid range (1-65535)", intPort),
			}
		}

		// D. Network validation
		var networks []string
		if len(sd.Networks) > 0 {
			networks = sd.Networks
		} else if svc != nil && len(svc.Networks) > 0 {
			networks = svc.Networks
		}
		for _, netName := range networks {
			trimmedNet := strings.TrimSpace(netName)
			if trimmedNet == "" {
				return &PreflightValidationError{
					ServiceName: sd.ServiceName,
					Field:       "networks",
					Message:     "empty network name is not allowed",
				}
			}
			if !validNetworkNameRegex.MatchString(trimmedNet) {
				return &PreflightValidationError{
					ServiceName: sd.ServiceName,
					Field:       "networks",
					Message:     fmt.Sprintf("invalid network name '%s' (only alphanumeric, dashes, and underscores allowed)", trimmedNet),
				}
			}
		}

		// E. Volume validation
		for _, vol := range sd.Volumes {
			if strings.TrimSpace(vol.Target) == "" {
				return &PreflightValidationError{
					ServiceName: sd.ServiceName,
					Field:       "volumes",
					Message:     "volume target path cannot be empty",
				}
			}

			if isDockerSocketMount(vol.Source) {
				return &PreflightValidationError{
					ServiceName: sd.ServiceName,
					Field:       "volumes",
					Message:     ErrDockerSocketMountRejected.Error(),
					Err:         ErrDockerSocketMountRejected,
				}
			}

			// Validate and resolve volume mount using unified source-aware resolver
			_, err := ResolveAndValidateVolumeMount(ctx, opts.Project, vol, opts.SourceService, opts.PathValidator, opts.DockerClient)
			if err != nil {
				return &PreflightValidationError{
					ServiceName: sd.ServiceName,
					Field:       "volumes",
					Message:     err.Error(),
					Err:         err,
				}
			}
		}

		// F. Environment variable validation: ensures required variables (e.g. ${VAR:?error}) are present
		if opts.SecretService != nil && opts.Project != nil {
			var envMap map[string]string
			if len(sd.EnvSnapshot) > 0 {
				em, _, err := opts.SecretService.GetEnvMapFromSnapshot(sd.EnvSnapshot, "")
				if err == nil {
					envMap = em
				}
			} else {
				var svcID *uuid.UUID
				if svc != nil {
					svcID = &svc.ID
				}
				em, _, err := opts.SecretService.GetDecryptedEnvMap(ctx, opts.Project.ID, svcID, "")
				if err == nil {
					envMap = em
				}
			}

			if len(envMap) > 0 {
				if _, err := envparser.ResolveEnvMap(envMap, true); err != nil {
					return &PreflightValidationError{
						ServiceName: sd.ServiceName,
						Field:       "environment",
						Message:     err.Error(),
						Err:         err,
					}
				}
			}
		}
	}

	return nil
}

// detectDependencyCycle runs depth-first search to find directed cycles in the dependency graph.
func detectDependencyCycle(graph map[string][]string) []string {
	visited := make(map[string]int) // 0: unvisited, 1: visiting (in stack), 2: visited
	var path []string

	var dfs func(node string) []string
	dfs = func(node string) []string {
		visited[node] = 1
		path = append(path, node)

		for _, neighbor := range graph[node] {
			if _, exists := graph[neighbor]; !exists {
				continue
			}
			if visited[neighbor] == 1 {
				// Cycle detected
				cycleStartIdx := 0
				for idx, n := range path {
					if n == neighbor {
						cycleStartIdx = idx
						break
					}
				}
				cycle := append([]string{}, path[cycleStartIdx:]...)
				cycle = append(cycle, neighbor)
				return cycle
			}
			if visited[neighbor] == 0 {
				if cycle := dfs(neighbor); len(cycle) > 0 {
					return cycle
				}
			}
		}

		visited[node] = 2
		path = path[:len(path)-1]
		return nil
	}

	for node := range graph {
		if visited[node] == 0 {
			if cycle := dfs(node); len(cycle) > 0 {
				return cycle
			}
		}
	}

	return nil
}
