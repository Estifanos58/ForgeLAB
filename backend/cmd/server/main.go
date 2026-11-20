package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
	dockerclient "github.com/moby/moby/client"

	"github.com/forgelab/backend/internal/auth"
	"github.com/forgelab/backend/internal/config"
	"github.com/forgelab/backend/internal/crypto"
	"github.com/forgelab/backend/internal/database"
	"github.com/forgelab/backend/internal/docker"
	"github.com/forgelab/backend/internal/handlers"
	"github.com/forgelab/backend/internal/middleware"
	"github.com/forgelab/backend/internal/models"
	"github.com/forgelab/backend/internal/network"
	"github.com/forgelab/backend/internal/proxy"
	"github.com/forgelab/backend/internal/queue"
	"github.com/forgelab/backend/internal/ratelimit"
	"github.com/forgelab/backend/internal/security"
	"github.com/forgelab/backend/internal/services"
	"github.com/forgelab/backend/internal/tunnel"
	ws "github.com/forgelab/backend/internal/websocket"
)

var (
	Version   = "1.0.0"
	CommitSHA = "dev"
	BuildTime = "unknown"
)

func main() {
	versionFlag := flag.Bool("version", false, "Print version and exit")
	flag.Parse()
	if *versionFlag {
		fmt.Printf("forgelab-server v%s (commit: %s, built: %s)\n", Version, CommitSHA, BuildTime)
		return
	}

	// Load .env file if it exists
	if err := godotenv.Load("../.env"); err != nil {
		godotenv.Load(".env")
	}

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	// Configure logging
	var logLevel slog.Level
	switch cfg.Log.Level {
	case "debug":
		logLevel = slog.LevelDebug
	case "info":
		logLevel = slog.LevelInfo
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel}))
	slog.SetDefault(logger)

	fmt.Printf("====================================================\n")
	fmt.Printf("   ForgeLAB Backend Server v%s (commit: %s, built: %s)\n", Version, CommitSHA, BuildTime)
	fmt.Printf("   Listening on: http://%s:%d\n", cfg.Server.Host, cfg.Server.Port)
	fmt.Printf("   Environment:  %s\n", cfg.App.Environment)
	fmt.Printf("====================================================\n")
	slog.Info("starting ForgeLAB backend server", "version", Version, "commit", CommitSHA, "build_time", BuildTime, "env", cfg.App.Environment)

	// Connect to database
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := database.Connect(ctx, cfg.Database.URL)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	// Connect to Redis
	redisClient, err := database.ConnectRedis(ctx, cfg.Redis.URL)
	if err != nil {
		slog.Warn("redis connection failed — running with fallback", "error", err)
	}
	if redisClient != nil {
		defer redisClient.Close()
	}

	// Initialize Docker Client
	dockerCli, err := dockerclient.New(dockerclient.FromEnv, dockerclient.WithHTTPRequestHook(docker.BuildStreamRequestHook))
	if err != nil {
		slog.Warn("docker client initialization warning", "error", err)
	}
	if dockerCli != nil {
		defer dockerCli.Close()
	}

	// Initialize helpers and security primitives
	var allowedRoots []string
	if cfg.Docker.AllowedSourceRoots != "" {
		allowedRoots = strings.Split(cfg.Docker.AllowedSourceRoots, ",")
	}

	// Auto-detect host source root from Docker container mount metadata if running in container and not explicitly configured
	var daemonSourceRoot string
	if cfg.Docker.HostSourceRoot == "" && dockerCli != nil {
		if mountInfo, err := docker.DetectBackendContainerMount(ctx, dockerCli, cfg.Docker.ContainerSourceRoot); err == nil && mountInfo != nil {
			slog.Info("auto-detected host source root from Docker container mount metadata",
				"daemon_source_root", mountInfo.DaemonSource,
				"container_source_root", mountInfo.ContainerTarget,
			)
			daemonSourceRoot = mountInfo.DaemonSource
			cfg.Docker.HostSourceRoot = docker.DaemonPathToHostPath(mountInfo.DaemonSource)
		}
	} else if cfg.Docker.HostSourceRoot != "" {
		daemonSourceRoot = docker.HostPathToDaemonPath(cfg.Docker.HostSourceRoot, "")
	}

	pathValidator := security.NewPathValidatorWithMapping(
		allowedRoots,
		cfg.Docker.HostSourceRoot,
		cfg.Docker.ContainerSourceRoot,
	)
	if daemonSourceRoot != "" {
		pathValidator.SetDaemonSourceRoot(daemonSourceRoot)
	}
	portManager := network.NewPortManager(10000, 60000)

	encryptor, err := crypto.NewEncryptor(cfg.Encryption.Key)
	if err != nil {
		slog.Error("failed to initialize secret encryptor", "error", err)
		os.Exit(1)
	}

	// Initialize services
	jwtManager := auth.NewJWTManager(
		cfg.JWT.Secret,
		cfg.JWT.AccessTokenExpiry,
		cfg.JWT.RefreshTokenExpiry,
	)

	sourceService := services.NewSourceService(pool, cfg.Docker.SourcesDir, encryptor)
	githubService := services.NewGitHubService(pool, encryptor, cfg.GitHub, redisClient)
	githubAppManager := services.NewGitHubAppManager(cfg.GitHubApp, pool, nil)
	if redisClient != nil {
		githubAppManager.SetRedisClient(redisClient)
	}
	githubService.SetGitHubAppManager(githubAppManager)
	repositoryImportService := services.NewRepositoryImportService(pool, cfg.Docker.SourcesDir, githubService)

	userService := services.NewUserService(pool, jwtManager)
	userService.SetEncryptor(encryptor)
	if redisClient != nil {
		userService.SetRedisClient(redisClient)
	}
	if cfg.App.AllowGuestMode {
		if err := userService.EnsureGuestUser(ctx); err != nil {
			slog.Error("failed to ensure guest user identity during startup", "error", err)
			os.Exit(1)
		}
		middleware.SetGuestEnsurer(userService.EnsureGuestUserWithID)
		slog.Info("ensured shared guest user identity in database", "guest_user_id", models.GuestUserID)
	}
	serviceService := services.NewServiceService(pool)
	projectService := services.NewProjectService(pool, pathValidator, sourceService, githubService)
	projectService.SetServiceService(serviceService)
	projectService.SetImportService(repositoryImportService)
	deploymentService := services.NewDeploymentService(pool)
	secretService := services.NewSecretService(pool, encryptor, projectService)
	deploymentService.SetSecretService(secretService)
	deploymentService.SetGitHubService(githubService)
	projectService.SetSecretService(secretService)
	projectService.SetDeploymentService(deploymentService)
	metricsService := services.NewMetricsService(pool, cfg.Metrics.RetentionDays, cfg.Metrics.SampleInterval)
	auditService := services.NewAuditService(pool)

	// Public Project Sharing Service
	shareService := services.NewShareService(
		pool,
		projectService,
		serviceService,
		cfg.Share.Enabled,
		cfg.Share.GatewayPublicURL,
		cfg.Share.GatewayTunnelURL,
	)

	// Initialize WebSocket Hub
	wsHub := ws.NewHub(jwtManager, projectService, deploymentService, redisClient, cfg.App.AllowedOriginsList()...)
	wsHub.SetServiceDeploymentResolver(deploymentService)
	wsHub.SetServiceResolver(serviceService)
	wsHub.SetAllowGuestMode(cfg.App.AllowGuestMode)

	// Initialize Docker Engine
	dockerEngine := docker.NewEngine(
		dockerCli,
		projectService,
		deploymentService,
		secretService,
		sourceService,
		githubService,
		portManager,
		pathValidator,
		wsHub,
		cfg.Docker.WorkDir,
	)
	dockerEngine.SetServiceService(serviceService)
	dockerEngine.SetStreamingHookConfigured(dockerCli != nil)
	dockerEngine.SetLocalBuildMode(cfg.Docker.LocalBuildMode)
	dockerEngine.SetMaxConcurrentBuilds(cfg.Docker.MaxConcurrentBuilds)
	dockerEngine.SetPublicHost(cfg.App.PublicHostName())
	dockerEngine.SetAutoRollbackConfig(cfg.Health.AutoRollbackEnabled, cfg.Health.AutoRollbackThreshold, cfg.Health.AutoRollbackCooldown)
	dockerEngine.SetSelfHealConfig(cfg.Health.SelfHealEnabled, cfg.Health.SelfHealMaxRestarts)
	dockerEngine.SetCrashLoopConfig(cfg.Health.CrashLoopThreshold, cfg.Health.CrashLoopWindow)
	dockerEngine.SetMetricsService(metricsService)
	dockerEngine.SetAuditService(auditService)
	dockerEngine.SetMetricsCacheTTL(cfg.Metrics.CacheTTL)
	if cfg.Share.AppHostIP != "" {
		dockerEngine.SetAppHostIP(cfg.Share.AppHostIP)
	}
	if cfg.Docker.PruneFilterLabel != "" {
		dockerEngine.SetPruneFilterLabel(cfg.Docker.PruneFilterLabel)
	}
	trafficRouter := proxy.NewTrafficRouter()
	dockerEngine.SetTrafficRouter(trafficRouter)
	caddySyncer := proxy.NewCaddySyncer(cfg.Proxy.CaddyAdminURL, cfg.Proxy.ACMEEmail, nil)
	domainService := services.NewDomainService(pool, serviceService, trafficRouter, caddySyncer, cfg.Proxy.IngressHost, cfg.Proxy.TargetHost)
	dockerEngine.SetDomainRouteSyncer(domainService)
	dockerEngine.SetOnRouteChange(func(syncCtx context.Context) {
		if !domainService.IsCaddyConfigured() {
			return
		}
		if err := domainService.SyncAllVerifiedRoutes(syncCtx); err != nil {
			slog.Warn("failed to sync custom domain routes after service cutover", "error", err)
		}
	})
	defer dockerEngine.StopAllLogCollectors()

	// Initialize Public Sharing Provider & Local Router
	dockerUpstreamResolver := tunnel.NewDockerUpstreamResolver(dockerCli)
	shareService.SetUpstreamResolver(dockerUpstreamResolver)

	if cfg.Share.Provider == models.ProviderGateway {
		localRouter := tunnel.NewLocalRouter(shareService, serviceService, dockerUpstreamResolver)
		tunnelManager := tunnel.NewTunnelManager(tunnel.TunnelManagerConfig{
			Enabled:          cfg.Share.Enabled,
			GatewayTunnelURL: cfg.Share.GatewayTunnelURL,
			GatewayAuthToken: cfg.Share.GatewayAuthToken,
			TLSSkipVerify:    cfg.Share.TLSSkipVerify,
			InstallationID:   cfg.Server.Host,
		}, localRouter, shareService)
		gatewayProvider := tunnel.NewGatewayProvider(
			tunnelManager,
			cfg.Share.Enabled,
			cfg.Share.GatewayPublicURL,
			cfg.Share.GatewayTunnelURL,
			cfg.Share.GatewayAuthToken,
		)
		shareService.SetProvider(gatewayProvider)
		shareService.SetTunnelRegistrar(tunnelManager)
		tunnelManager.Start(ctx)
		defer tunnelManager.Stop()
	} else {
		// Default provider: Cloudflare Quick Tunnels (domainless sharing)
		cfProvider := tunnel.NewCloudflareProvider(cfg.Share.Enabled, cfg.Share.CloudflaredPath)
		shareService.SetProvider(cfProvider)
	}
	defer func() {
		_ = shareService.Close()
	}()

	// Reconcile stale shares from prior runs (e.g. terminated cloudflared processes)
	if err := shareService.ReconcileStaleShares(ctx); err != nil {
		slog.Warn("failed to reconcile stale public shares on startup", "error", err)
	}

	// Initialize Redis deployment queue & worker
	var deployQueue *queue.DeploymentQueue
	if redisClient != nil {
		deployQueue = queue.NewDeploymentQueue(redisClient)
		deployQueue.SetWorkerCount(cfg.Docker.QueueWorkerCount)
		deployQueue.SetTerminalChecker(func(ctx context.Context, job queue.Job) (bool, error) {
			if job.Type == queue.JobTypeServiceDeployment {
				sd, err := deploymentService.GetServiceDeployment(ctx, job.ID)
				if err != nil {
					return false, err
				}
				if models.IsDeploymentTerminalStatus(sd.Status) {
					return true, nil
				}
				if superseded, _ := deploymentService.IsServiceDeploymentSuperseded(ctx, sd.ServiceID, sd.DeployNumber); superseded {
					return true, nil
				}
				return false, nil
			}
			dep, err := deploymentService.GetDeployment(ctx, job.ID)
			if err != nil {
				return false, err
			}
			if models.IsDeploymentTerminalStatus(dep.Status) {
				return true, nil
			}
			if superseded, _ := deploymentService.IsDeploymentSuperseded(ctx, dep.ProjectID, dep.DeployNumber); superseded {
				return true, nil
			}
			return false, nil
		})
		defer deployQueue.Stop()
		dockerEngine.SetQueueEnqueuer(deployQueue)
	}

	// Startup reconciliation for Docker containers and orphaned / missing deployments
	reconcileFn := func() {
		// Reconcile Docker containers and host port bindings
		if err := dockerEngine.ReconcileDaemonContainers(ctx); err != nil {
			slog.Warn("failed to reconcile daemon containers", "error", err)
		}

		if deployQueue != nil {
			// Periodic recovery of abandoned/expired Redis queue jobs
			if recCount, err := deployQueue.RecoverAbandonedJobs(ctx); err != nil {
				slog.Warn("failed to recover abandoned queue jobs during reconciliation", "error", err)
			} else if recCount > 0 {
				slog.Info("reconciled abandoned queue jobs", "count", recCount)
			}

			if reconciled, err := deploymentService.ReconcileOrphanedDeploymentsWithQueue(ctx, deployQueue, 10*time.Minute, queue.DefaultMaxRetries); err != nil {
				slog.Warn("failed to reconcile orphaned deployments", "error", err)
			} else if reconciled > 0 {
				slog.Info("reconciled orphaned deployments with queue recovery", "count", reconciled)
			}
		} else {
			if reconciled, err := deploymentService.ReconcileOrphanedDeployments(ctx, 30*time.Minute); err != nil {
				slog.Warn("failed to reconcile orphaned deployments on startup", "error", err)
			} else if reconciled > 0 {
				slog.Info("reconciled orphaned deployments on startup", "count", reconciled)
			}
		}
	}

	// Run initial startup reconciliation synchronously before accepting HTTP traffic and starting queue workers
	// to fix startup races where workers or dashboard requests could see stale states.
	slog.Info("running initial container and runtime status reconciliation...")
	startupReconcileCtx, startupCancel := context.WithTimeout(ctx, 15*time.Second)
	if err := dockerEngine.ReconcileDaemonContainers(startupReconcileCtx); err != nil {
		slog.Warn("initial daemon container reconciliation failed", "error", err)
	}
	if err := dockerEngine.CheckContinuousRuntimeHealth(startupReconcileCtx); err != nil {
		slog.Warn("initial runtime container health check failed", "error", err)
	}
	if domainService.IsCaddyConfigured() {
		if err := domainService.SyncAllVerifiedRoutes(startupReconcileCtx); err != nil {
			slog.Warn("initial custom domain Caddy route sync failed", "error", err)
		}
	}
	if _, err := repositoryImportService.PruneExpiredImports(startupReconcileCtx); err != nil {
		slog.Warn("initial expired repository imports prune failed", "error", err)
	}
	if recovered, err := repositoryImportService.RecoverInterruptedImports(startupReconcileCtx); err != nil {
		slog.Warn("initial repository import recovery failed", "error", err)
	} else if recovered > 0 {
		slog.Info("resumed interrupted repository imports on startup", "count", recovered)
	}
	startupCancel()
	slog.Info("initial container and runtime status reconciliation complete")

	// Start deployment queue workers AFTER initial Docker and runtime reconciliation completes
	if deployQueue != nil {
		deployQueue.StartJobWorker(ctx, func(workerCtx context.Context, job queue.Job) error {
			if job.Type == queue.JobTypeServiceDeployment {
				return dockerEngine.ExecuteServiceDeployment(workerCtx, job.ID)
			}
			return dockerEngine.ExecuteDeployment(workerCtx, job.ID)
		})
	}

	// Launch periodic background reconciliation for container/deployment state
	go func() {
		ticker := time.NewTicker(2 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				reconcileFn()
			}
		}
	}()

	// Launch dedicated runtime health, self-healing, and auto-rollback monitor loop
	if cfg.Health.RuntimeCheckInterval > 0 {
		go func() {
			healthTicker := time.NewTicker(cfg.Health.RuntimeCheckInterval)
			defer healthTicker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-healthTicker.C:
					if err := dockerEngine.CheckContinuousRuntimeHealth(ctx); err != nil {
						slog.Warn("failed to inspect continuous runtime container health", "error", err)
					}
				}
			}
		}()
	}

	// Launch periodic garbage collection on a separate, less frequent schedule
	// Protected by the exclusive build-maintenance lock inside dockerEngine to prevent overlap with builds
	pruneInterval := cfg.Docker.PruneInterval
	if pruneInterval <= 0 {
		pruneInterval = 1 * time.Hour
	}
	go func() {
		pruneTicker := time.NewTicker(pruneInterval)
		defer pruneTicker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-pruneTicker.C:
				if err := dockerEngine.PruneDanglingResources(ctx, 2*time.Hour); err != nil {
					slog.Warn("failed to prune dangling build resources", "error", err)
				}
			}
		}
	}()

	// Launch periodic log retention cleanup
	logCleanupInterval := cfg.Log.CleanupInterval
	if logCleanupInterval <= 0 {
		logCleanupInterval = 1 * time.Hour
	}
	if cfg.Log.RetentionDays > 0 || cfg.Log.MaxLogsPerDeployment > 0 {
		go func() {
			logTicker := time.NewTicker(logCleanupInterval)
			defer logTicker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-logTicker.C:
					pruned, err := deploymentService.PruneLogs(ctx, cfg.Log.RetentionDays, cfg.Log.MaxLogsPerDeployment)
					if err != nil {
						slog.Warn("failed to prune deployment logs", "error", err)
					} else if pruned > 0 {
						slog.Info("pruned expired/excess deployment logs", "count", pruned)
					}
				}
			}
		}()
	}

	// Launch periodic expired repository imports cleanup
	go func() {
		importTicker := time.NewTicker(30 * time.Minute)
		defer importTicker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-importTicker.C:
				repositoryImportService.PruneExpiredImports(ctx)
			}
		}
	}()

	// Launch periodic cleanup for expired public shares and expired refresh tokens
	go func() {
		janitorTicker := time.NewTicker(5 * time.Minute)
		defer janitorTicker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-janitorTicker.C:
				if prunedShares, err := shareService.CleanupExpiredShares(ctx); err != nil {
					slog.Warn("failed to clean up expired public shares", "error", err)
				} else if prunedShares > 0 {
					slog.Info("cleaned up expired public shares", "count", prunedShares)
				}
				if prunedTokens, err := userService.PruneExpiredRefreshTokens(ctx); err != nil {
					slog.Warn("failed to prune expired refresh tokens", "error", err)
				} else if prunedTokens > 0 {
					slog.Info("pruned expired refresh tokens", "count", prunedTokens)
				}
			}
		}
	}()

	// Launch periodic background runtime metrics sampler (caches latest snapshots and records historical metrics)
	if cfg.Metrics.SampleInterval > 0 {
		go func() {
			metricsTicker := time.NewTicker(cfg.Metrics.SampleInterval)
			defer metricsTicker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-metricsTicker.C:
					if err := dockerEngine.SampleActiveProjectsMetrics(ctx); err != nil && ctx.Err() == nil {
						slog.Warn("failed to sample active project runtime metrics", "error", err)
					}
				}
			}
		}()
	}

	// Launch periodic retention cleanup for historical runtime metrics
	if cfg.Metrics.RetentionDays > 0 {
		go func() {
			if pruned, err := metricsService.PruneOldSamples(ctx, cfg.Metrics.RetentionDays); err != nil && ctx.Err() == nil {
				slog.Warn("initial runtime metrics retention cleanup failed", "error", err)
			} else if pruned > 0 {
				slog.Info("pruned expired runtime metrics samples", "count", pruned)
			}
			pruneTicker := time.NewTicker(1 * time.Hour)
			defer pruneTicker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-pruneTicker.C:
					if pruned, err := metricsService.PruneOldSamples(ctx, cfg.Metrics.RetentionDays); err != nil && ctx.Err() == nil {
						slog.Warn("failed to prune expired runtime metrics samples", "error", err)
					} else if pruned > 0 {
						slog.Info("pruned expired runtime metrics samples", "count", pruned)
					}
				}
			}
		}()
	}

	// Rate Limiting (Fixed-Window Counter with Trusted Proxy validation)
	rateLimiter := ratelimit.NewLimiter(redisClient, cfg.RateLimit.Enabled, cfg.RateLimit.TrustedProxies...)
	wsHub.SetRateLimiter(rateLimiter, cfg.RateLimit.WSSubscriptionLimit)

	var deployEnqueuer services.DeploymentEnqueuer
	if deployQueue != nil {
		deployEnqueuer = deployQueue
	}
	webhookService := services.NewWebhookService(pool, encryptor, projectService, deploymentService, deployEnqueuer, "")

	// Initialize handlers
	oauthService := services.NewOAuthService(cfg.Google, cfg.GitHub, redisClient)
	authHandler := handlers.NewAuthHandler(userService, oauthService, cfg.App.FrontendURL, cfg.App.CookieSecure)
	authHandler.SetAllowGuestMode(cfg.App.AllowGuestMode)
	projectHandler := handlers.NewProjectHandler(projectService, deploymentService, dockerEngine, deployQueue)
	projectHandler.SetAuditService(auditService)
	projectHandler.SetMetricsService(metricsService)
	serviceHandler := handlers.NewServiceHandler(serviceService, projectService, deploymentService, dockerEngine, deployQueue)
	serviceHandler.SetAuditService(auditService)
	volumeHandler := handlers.NewVolumeHandler(projectService, dockerEngine)
	volumeHandler.SetAuditService(auditService)
	domainHandler := handlers.NewDomainHandler(domainService, projectService)
	domainHandler.SetAuditService(auditService)
	webhookHandler := handlers.NewWebhookHandler(webhookService, projectService)
	envHandler := handlers.NewEnvHandler(secretService, projectService)
	envHandler.SetAuditService(auditService)
	envHandler.SetDeploymentInfrastructure(deploymentService, deployQueue)
	integrationHandler := handlers.NewIntegrationHandler(githubService, githubAppManager, repositoryImportService, cfg.App.FrontendURL, cfg.App.CookieSecure)
	integrationHandler.SetAuditService(auditService)
	auditHandler := handlers.NewAuditHandler(auditService, projectService)
	diagnosticsHandler := handlers.NewDiagnosticsHandler(projectService, repositoryImportService, dockerEngine)
	sourceHandler := handlers.NewSourceHandler(sourceService, pathValidator)
	discoveryHandler := handlers.NewDiscoveryHandler(githubService, sourceService, pathValidator, secretService)
	shareHandler := handlers.NewShareHandler(shareService, projectService)
	healthHandler := handlers.NewHealthHandler(pool, redisClient, dockerCli)
	healthHandler.SetSecurityContext(jwtManager, cfg.RateLimit.TrustedProxies)
	healthHandler.SetQueueDiagnosticsProvider(deployQueue)
	healthHandler.SetBuildQueueDiagnosticsProvider(dockerEngine)
	healthHandler.SetLogCollectorDiagnosticsProvider(dockerEngine)
	healthHandler.SetReconciliationProvider(dockerEngine)

	// Setup router
	r := chi.NewRouter()

	// Global middleware
	r.Use(chimiddleware.RequestID)
	r.Use(middleware.TrustedProxyRealIP(cfg.RateLimit.TrustedProxies...))
	r.Use(middleware.SecurityHeadersWithTrustedProxies(cfg.RateLimit.TrustedProxies))
	r.Use(middleware.RequestLogger)
	r.Use(middleware.MaxBodySize(10*1024*1024, 105*1024*1024))
	r.Use(middleware.CORSWithTrustedProxies(cfg.RateLimit.TrustedProxies, cfg.App.AllowedOriginsList()...))
	r.Use(chimiddleware.Recoverer)

	// Health and readiness checks (unauthenticated)
	r.Get("/health", healthHandler.Liveness)
	r.Get("/ready", healthHandler.Readiness)
	r.Get("/health/ready", healthHandler.Readiness)
	r.Get("/health/queue", healthHandler.QueueDiagnostics)
	r.Get("/health/logs", healthHandler.LogCollectorDiagnostics)

	// Blue-Green Service Traffic Proxy
	serveServiceProxy := func(w http.ResponseWriter, r *http.Request) {
		serviceID, err := uuid.Parse(chi.URLParam(r, "serviceId"))
		if err != nil {
			http.Error(w, "invalid service ID", http.StatusBadRequest)
			return
		}
		prefix := "/proxy/services/" + serviceID.String()
		rCopy := r.Clone(r.Context())
		trimmed := strings.TrimPrefix(r.URL.Path, prefix)
		if trimmed == "" {
			trimmed = "/"
		}
		rCopy.URL.Path = trimmed
		trafficRouter.ServeServiceHTTP(serviceID, w, rCopy)
	}
	r.HandleFunc("/proxy/services/{serviceId}", serveServiceProxy)
	r.HandleFunc("/proxy/services/{serviceId}/*", serveServiceProxy)

	// Throttles for sensitive endpoints
	authThrottle := ratelimit.Middleware(rateLimiter, "auth", cfg.RateLimit.AuthLimit, time.Minute)
	sourceThrottle := ratelimit.Middleware(rateLimiter, "source", cfg.RateLimit.SourceLimit, time.Minute)
	deployThrottle := ratelimit.Middleware(rateLimiter, "deploy", cfg.RateLimit.DeployLimit, time.Minute)
	wsConnThrottle := ratelimit.Middleware(rateLimiter, "ws_conn", cfg.RateLimit.WSConnLimit, time.Minute)

	// WebSocket endpoint & ticket generation
	r.With(wsConnThrottle).Get("/api/ws", wsHub.ServeWS)
	r.With(wsConnThrottle, middleware.AuthOrGuestMiddlewareWithTrustedProxies(jwtManager, cfg.App.AllowGuestMode, cfg.RateLimit.TrustedProxies, cfg.App.AllowedOriginsList()...)).Post("/api/ws/ticket", wsHub.CreateTicketHandler)

	// API routes
	r.Route("/api", func(r chi.Router) {
		r.Use(middleware.ContentTypeJSON)

		// Public GitHub OAuth & GitHub App integration callbacks
		r.Get("/integrations/github/callback", integrationHandler.GitHubCallback)
		r.Get("/integrations/github/app/callback", integrationHandler.GitHubAppCallback)

		// Public GitHub Push-to-Deploy Webhook Receiver (HMAC-SHA256 verified)
		r.Post("/webhooks/github", webhookHandler.ReceiveGitHub)

		// Agent session validation (token-authenticated by agent)
		r.Post("/sources/agent/session/validate", sourceHandler.ValidateAgentSession)

		// Auth routes (public)
		r.Route("/auth", func(r chi.Router) {
			r.Get("/mode", authHandler.Mode)
			r.With(authThrottle).Post("/register", authHandler.Register)
			r.With(authThrottle).Post("/login", authHandler.Login)
			r.With(authThrottle).Post("/refresh", authHandler.Refresh)
			r.Post("/touch", authHandler.Touch)
			r.Post("/logout", authHandler.Logout)

			// OAuth routes (public)
			r.Get("/google", authHandler.GoogleLogin)
			r.Get("/google/callback", authHandler.GoogleCallback)
			r.Get("/github", authHandler.GitHubLogin)
			r.Get("/github/callback", authHandler.GitHubCallback)

			// Protected auth routes
			r.Group(func(r chi.Router) {
				r.Use(middleware.AuthMiddleware(jwtManager))
				r.Get("/me", authHandler.Me)
			})
		})

		// GitHub Integrations & Imports (accessible to registered and guest users; permissions enforced per-repo)
		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthOrGuestMiddlewareWithTrustedProxies(jwtManager, cfg.App.AllowGuestMode, cfg.RateLimit.TrustedProxies, cfg.App.AllowedOriginsList()...))

			// Integrations (GitHub Repository Access)
			r.Route("/integrations", func(r chi.Router) {
				r.Route("/github", func(r chi.Router) {
					r.Get("/", integrationHandler.GetGitHubStatus)
					r.Get("/connect", integrationHandler.ConnectGitHub)
					r.Post("/connect", integrationHandler.ConnectGitHub)
					r.Post("/token", integrationHandler.ConnectGitHubPAT)
					r.Get("/app/install", integrationHandler.GetAppInstallURL)
					r.Get("/orgs", integrationHandler.ListOrganizations)
					r.Post("/disconnect", integrationHandler.DisconnectGitHub)
					r.Get("/repositories", integrationHandler.ListRepositories)
					r.Get("/repositories/{owner}/{repo}", integrationHandler.GetRepository)
					r.Get("/repositories/{owner}/{repo}/branches", integrationHandler.ListBranches)
					r.Get("/repositories/{owner}/{repo}/detect", integrationHandler.DetectRepository)
					r.Post("/repositories/{owner}/{repo}/detect", integrationHandler.DetectRepository)
					r.Get("/imports", integrationHandler.ListImports)
					r.Post("/imports", integrationHandler.StartImport)
					r.Get("/imports/{id}", integrationHandler.GetImport)
					r.Post("/imports/{id}/cancel", integrationHandler.CancelImport)
					r.Post("/imports/{id}/retry", integrationHandler.RetryImport)
				})
			})
		})

		// Protected or Guest routes (Local Deployments)
		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthOrGuestMiddlewareWithTrustedProxies(jwtManager, cfg.App.AllowGuestMode, cfg.RateLimit.TrustedProxies, cfg.App.AllowedOriginsList()...))

			// Source Management & Uploads
			r.Route("/sources", func(r chi.Router) {
				r.With(sourceThrottle).Post("/upload", sourceHandler.Upload)
				r.Post("/agent/session", sourceHandler.CreateAgentSession)
				r.Post("/agent/session/revoke", sourceHandler.RevokeAgentSession)
				r.Post("/agent/register", sourceHandler.RegisterAgentSource)
				r.With(sourceThrottle).Post("/local/validate", sourceHandler.ValidateLocalPath)
				r.Get("/local/validate/{sessionId}", sourceHandler.GetLocalValidationStatus)
				r.Get("/{id}", sourceHandler.GetStatus)
				r.Delete("/{id}", sourceHandler.Delete)
			})

			// Discovery & Deployment Plan
			r.Route("/discovery", func(r chi.Router) {
				r.With(sourceThrottle).Post("/plan", discoveryHandler.GeneratePlan)
			})

			// Operational Audit Trail & Diagnostics
			r.Get("/audit-logs", auditHandler.ListUserLogs)
			r.Get("/diagnostics", diagnosticsHandler.GetSystemDiagnostics)

			// Projects
			r.Route("/projects", func(r chi.Router) {
				r.Post("/", projectHandler.Create)
				r.Get("/", projectHandler.List)
				r.Get("/{id}", projectHandler.Get)
				r.Get("/{id}/topology", projectHandler.GetTopology)
				r.Get("/{id}/metrics", projectHandler.GetRuntimeMetrics)
				r.Get("/{id}/metrics/history", projectHandler.GetRuntimeMetricsHistory)
				r.Get("/{id}/audit-logs", auditHandler.ListProjectLogs)
				r.Get("/{id}/diagnostics", diagnosticsHandler.GetProjectDiagnostics)
				r.Patch("/{id}", projectHandler.Update)
				r.Delete("/{id}", projectHandler.Delete)

				// Service Lifecycle Controls & Listing
				r.Get("/{id}/services", serviceHandler.List)
				r.With(deployThrottle).Post("/{id}/services/{serviceId}/deploy", serviceHandler.Deploy)
				r.With(deployThrottle).Post("/{id}/services/{serviceId}/rollback", serviceHandler.Rollback)
				r.Get("/{id}/services/{serviceId}/deployments", serviceHandler.ListDeployments)
				r.Get("/{id}/services/{serviceId}/deployments/{deploymentId}", serviceHandler.GetDeployment)
				r.Post("/{id}/services/{serviceId}/deployments/{deploymentId}/cancel", serviceHandler.CancelDeployment)
				r.Get("/{id}/services/{serviceId}/deployments/{deploymentId}/logs", serviceHandler.GetLogs)
				r.Post("/{id}/services/{serviceId}/stop", serviceHandler.Stop)
				r.Post("/{id}/services/{serviceId}/start", serviceHandler.Start)
				r.Post("/{id}/services/{serviceId}/restart", serviceHandler.Restart)
				r.Patch("/{id}/services/{serviceId}/resources", serviceHandler.UpdateResources)
				r.Patch("/{id}/services/{serviceId}/deployment-mode", serviceHandler.UpdateDeploymentMode)

				// Application Lifecycle Controls
				r.Post("/{id}/stop", projectHandler.Stop)
				r.Post("/{id}/start", projectHandler.Start)
				r.Post("/{id}/restart", projectHandler.Restart)
				r.With(deployThrottle).Post("/{id}/rollback", projectHandler.Rollback)

				// Environment Variables / Secrets
				r.Get("/{id}/env", envHandler.List)
				r.Post("/{id}/env", envHandler.Set)
				r.Post("/{id}/env/import", envHandler.ImportLocalEnv)
				r.Delete("/{id}/env/{key}", envHandler.Delete)

				// Project-level logs
				r.Get("/{id}/logs", projectHandler.GetProjectLogs)

				// Public Sharing
				r.Get("/{id}/share", shareHandler.Get)
				r.Post("/{id}/share", shareHandler.Create)
				r.Delete("/{id}/share", shareHandler.Revoke)

				// Custom Domains & Automatic HTTPS
				r.Get("/{id}/domains", domainHandler.List)
				r.Post("/{id}/domains", domainHandler.Add)
				r.Delete("/{id}/domains/{domainId}", domainHandler.Remove)
				r.Post("/{id}/domains/{domainId}/verify", domainHandler.Verify)

				// Persistent Volumes & Disk Usage
				r.Get("/{id}/volumes", volumeHandler.List)
				r.Post("/{id}/volumes/{volumeName}/backup", volumeHandler.Backup)
				r.Post("/{id}/volumes/{volumeName}/restore", volumeHandler.Restore)

				// Push-to-Deploy Webhook Settings
				r.Get("/{id}/webhook", webhookHandler.GetConfig)
				r.Patch("/{id}/webhook", webhookHandler.UpdateConfig)

				// Deployments
				r.With(deployThrottle).Post("/{id}/deployments", projectHandler.Deploy)
				r.Get("/{id}/deployments", projectHandler.ListDeployments)
				r.Get("/{id}/deployments/{deploymentId}", projectHandler.GetDeployment)
				r.Post("/{id}/deployments/{deploymentId}/cancel", projectHandler.CancelDeployment)
				r.Get("/{id}/deployments/{deploymentId}/services", projectHandler.ListServiceDeployments)
				r.Get("/{id}/deployments/{deploymentId}/logs", projectHandler.GetDeploymentLogs)
			})
		})
	})

	// Start server
	// Start server with safe timeouts:
	// - ReadHeaderTimeout prevents Slowloris attacks by requiring request headers within 15 seconds.
	// - Global ReadTimeout and WriteTimeout are omitted to allow large authenticated source uploads
	//   and persistent WebSocket connections to stream without mid-stream socket termination.
	// - Upload body sizes are strictly guarded at the HTTP boundary via http.MaxBytesReader in SourceHandler.
	server := &http.Server{
		Addr:              cfg.Server.Addr(),
		Handler:           r,
		ReadHeaderTimeout: 15 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		slog.Info("shutting down server...")

		shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancelShutdown()

		if err := repositoryImportService.Stop(shutdownCtx); err != nil {
			slog.Warn("repository import worker shutdown warning", "error", err)
		}
		if err := server.Shutdown(shutdownCtx); err != nil {
			slog.Error("server shutdown error", "error", err)
		}
	}()

	slog.Info("ForgeLab API server starting",
		"addr", cfg.Server.Addr(),
		"log_level", cfg.Log.Level,
	)

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("server error", "error", err)
		os.Exit(1)
	}

	slog.Info("server stopped")
}
