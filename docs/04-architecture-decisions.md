# ForgeLab — Architecture Decisions

**Status:** Current Reference Specification  
**Architecture Model:** Single Control Plane (Go + PostgreSQL + Redis + Docker Engine)  

---

## Related Documents

- [INSTRUCTION.md](../INSTRUCTION.md) — Operational memory & architectural constraints
- [docs/00-current-state.md](00-current-state.md) — Current state snapshot & matrix
- [docs/09-api-contract.md](09-api-contract.md) — Authoritative REST & WebSocket API specification
- [docs/11-development-environment.md](11-development-environment.md) — Development environment setup & ports
- [docs/12-manual-verification.md](12-manual-verification.md) — Physical test procedures
- [docs/13-decisions.md](13-decisions.md) — Architecture Decision Records (ADRs)
- [docs/14-known-limitations.md](14-known-limitations.md) — Known limitations and investigation items

---

## Foundational Architecture Constraint

ForgeLab starts as a **single control-plane application** with PostgreSQL, Redis, and Docker. Not microservices.

Worker separation, multi-node scheduling, and distributed architecture are earned by real engineering requirements (concurrency, workload isolation, scale, failure domains), not by assumption.

## System Overview

```
┌─────────────────────────────────────────────────────────────┐
│                        Browser (Next.js)                     │
│  Dashboard │ Projects │ Deployments │ Logs │ Settings        │
└──────────┬──────────────────────────┬───────────────────────┘
           │ REST API                 │ WebSocket
           ▼                         ▼
┌─────────────────────────────────────────────────────────────┐
│                  ForgeLab Control Plane (Go)                 │
│                                                              │
│  ┌──────────┐  ┌──────────────┐  ┌────────────────────┐     │
│  │ Auth     │  │ Project Mgmt │  │ Deployment Engine  │     │
│  │ Service  │  │ Service      │  │ (Build/Run/Health) │     │
│  └──────────┘  └──────────────┘  └────────────────────┘     │
│                                                              │
│  ┌──────────┐  ┌──────────────┐  ┌────────────────────┐     │
│  │ Log      │  │ WebSocket    │  │ Secret             │     │
│  │ Streamer │  │ Hub          │  │ Manager            │     │
│  └──────────┘  └──────────────┘  └────────────────────┘     │
└──────┬──────────────┬───────────────────┬───────────────────┘
       │              │                   │
       ▼              ▼                   ▼
┌────────────┐  ┌───────────┐    ┌──────────────┐
│ PostgreSQL │  │   Redis   │    │    Docker     │
│            │  │           │    │    Engine     │
│ - Users    │  │ - Deploy  │    │              │
│ - Projects │  │   queue   │    │ - Build      │
│ - Deploys  │  │ - Pub/Sub │    │ - Run        │
│ - Secrets  │  │   events  │    │ - Logs       │
│ - History  │  │           │    │ - Health     │
└────────────┘  └───────────┘    └──────────────┘
```

## Data Model

### Users

| Field | Type | Notes |
|-------|------|-------|
| id | UUID (PK) | Durable unique identifier |
| email | VARCHAR | Unique, login credential |
| password_hash | VARCHAR | bcrypt hashed |
| display_name | VARCHAR | |
| created_at | TIMESTAMPTZ | |
| updated_at | TIMESTAMPTZ | |

### Projects

| Field | Type | Notes |
|-------|------|-------|
| id | UUID (PK) | Durable unique identifier |
| owner_id | UUID (FK→users) | Project ownership |
| name | VARCHAR | Display name (not used as identity) |
| slug | VARCHAR | URL-friendly unique identifier per user |
| source_type | VARCHAR | 'local' or 'github' |
| source_reference | VARCHAR | Repo 'owner/name' or uploaded source UUID |
| repository_path | VARCHAR | Optional legacy host path |
| branch | VARCHAR | Default: 'main' |
| dockerfile_path | VARCHAR | Default: 'Dockerfile' |
| build_context | VARCHAR | Default: '.' |
| build_strategy | VARCHAR | 'auto' or 'dockerfile' |
| build_command | VARCHAR | e.g. 'npm run build' |
| start_command | VARCHAR | e.g. 'npm start' |
| runtime_type | VARCHAR | Detected runtime (e.g. 'nodejs', 'python', 'go') |
| internal_port | INTEGER | Application internal port (default: 8080) |
| health_strategy | VARCHAR | 'auto', 'http', 'tcp', or 'none' |
| health_check_path | VARCHAR | Default: '/health' (nullable) |
| health_check_enabled | BOOLEAN | Default: true |
| status | VARCHAR | 'inactive', 'deploying', 'running', 'stopped', 'failed' |
| current_deployment_id | UUID (FK→deployments, nullable) | Currently active deployment |
| created_at | TIMESTAMPTZ | |
| updated_at | TIMESTAMPTZ | |

### Deployments

| Field | Type | Notes |
|-------|------|-------|
| id | UUID (PK) | Durable unique identifier |
| project_id | UUID (FK→projects) | |
| deploy_number | INTEGER | Sequential per project (1, 2, 3...) |
| status | VARCHAR | See deployment state machine below |
| commit_sha | VARCHAR | Nullable — set when available |
| branch | VARCHAR | Branch at time of deployment |
| image_tag | VARCHAR | Docker image reference |
| container_id | VARCHAR | Docker container ID (nullable until started) |
| build_strategy | VARCHAR | 'auto' or 'dockerfile' |
| runtime_type | VARCHAR | Runtime at deployment time |
| internal_port | INTEGER | Container port bound to host port |
| build_command | VARCHAR | Build command executed |
| start_command | VARCHAR | Container entrypoint/command |
| started_at | TIMESTAMPTZ | When deployment was triggered |
| built_at | TIMESTAMPTZ | When image build completed (nullable) |
| deployed_at | TIMESTAMPTZ | When container started (nullable) |
| finished_at | TIMESTAMPTZ | When deployment reached terminal state |
| duration_ms | BIGINT | Total deployment duration |
| failure_reason | TEXT | Nullable — populated on failure |
| created_at | TIMESTAMPTZ | |

### GitHub Integrations

| Field | Type | Notes |
|-------|------|-------|
| id | UUID (PK) | Unique integration record |
| user_id | UUID (FK→users) | User granting repository authorization |
| encrypted_access_token | BYTEA | AES-256-GCM encrypted token |
| github_user_id | VARCHAR | GitHub account ID |
| github_username | VARCHAR | GitHub handle for display |
| scope | VARCHAR | Granted OAuth scopes (e.g. 'repo,read:user') |
| created_at | TIMESTAMPTZ | |
| updated_at | TIMESTAMPTZ | |

### Environment Variables (Secrets)

| Field | Type | Notes |
|-------|------|-------|
| id | UUID (PK) | |
| project_id | UUID (FK→projects) | |
| key | VARCHAR | e.g., DATABASE_URL |
| encrypted_value | BYTEA | AES-GCM encrypted |
| is_secret | BOOLEAN | If true, value is never exposed in UI/API/logs |
| created_at | TIMESTAMPTZ | |
| updated_at | TIMESTAMPTZ | |

### Deployment Logs

| Field | Type | Notes |
|-------|------|-------|
| id | BIGSERIAL (PK) | |
| deployment_id | UUID (FK→deployments) | |
| timestamp | TIMESTAMPTZ | When the log line was produced |
| phase | VARCHAR | 'source', 'build', 'startup', 'health', 'runtime' |
| stream | VARCHAR | 'stdout', 'stderr', 'system' |
| message | TEXT | Log content (secret-redacted) |

---

## Deployment State Machine

This is a critical design element. Deployments transition through these states:

```
                    QUEUED
                      │
                      ▼
                   CLONING
                      │
              ┌───────┴───────┐
              ▼               ▼
           BUILDING        FAILED
              │
        ┌─────┴─────┐
        ▼            ▼
     STARTING     FAILED
        │
        ▼
   HEALTH_CHECKING
        │
   ┌────┴────┐
   ▼         ▼
RUNNING    FAILED
   │
   ├──► STOPPED (user stop)
   │       │
   │       └──► RUNNING (user start)
   │
   └──► CRASHED (process exit)
           │
           └──► FAILED (after restart threshold)
```

### State Definitions

| State | Description |
|-------|-------------|
| QUEUED | Deployment created, waiting to be processed |
| CLONING | Source code being obtained (copy for local, clone for GitHub) |
| BUILDING | Docker image being built |
| STARTING | Container being created and started |
| HEALTH_CHECKING | Container started, waiting for health check to pass |
| RUNNING | Application is healthy and serving |
| STOPPED | Application manually stopped by user |
| CRASHED | Application process exited unexpectedly |
| FAILED | Terminal failure (build failed, health check failed, unrecoverable crash) |

### State Transition Rules

1. Only forward transitions during deployment: QUEUED → CLONING → BUILDING → STARTING → HEALTH_CHECKING → RUNNING
2. Any deployment phase can transition to FAILED
3. RUNNING can transition to STOPPED (manual) or CRASHED (unexpected exit)
4. STOPPED can transition to RUNNING (manual start)
5. **A FAILED deployment NEVER destroys the previous RUNNING deployment**

### Deployment-Time Health Gating vs. Continuous Monitoring & Restart Behavior

A critical distinction in ForgeLAB's architecture:

- **Deployment-Time Health Gating (CURRENT IMPLEMENTATION — IMPLEMENTED):**
  When a container is started, the deployment worker enters `HEALTH_CHECKING`. It polls the allocated container host port via HTTP (10 attempts, 2-second interval, default endpoint `/health`).
  - If any attempt returns HTTP 2xx or 3xx: the deployment is promoted to `RUNNING`, traffic is active, and the old container is stopped.
  - If 10 attempts fail: the deployment transitions to `FAILED`, the broken container is removed, and the previous running deployment is kept intact.
- **Docker Engine Restart Behavior (CURRENT IMPLEMENTATION — IMPLEMENTED):**
  Deployed containers are configured with `RestartPolicy: { Name: "unless-stopped" }` in [`backend/internal/docker/engine.go`](../backend/internal/docker/engine.go). The underlying Docker daemon automatically restarts stopped or crashed containers at the container-engine layer.
- **ForgeLAB-Level Continuous Health Monitoring, Self-Healing & Auto-Rollback (IMPLEMENTED — CONFIGURABLE):**
  A dedicated background runtime monitor (`CheckContinuousRuntimeHealth` in `engine_runtime_health.go`, running every `FORGELAB_RUNTIME_HEALTH_CHECK_INTERVAL`, default `30s`) inspects running containers via the Docker daemon:
  - Tracks consecutive unhealthy health-check streaks, unexpected exits (distinguishing intentional stops from crashes/exit codes), kernel OOM kills (`insp.State.OOMKilled`), and crash loops (`FORGELAB_CRASH_LOOP_THRESHOLD` / `FORGELAB_CRASH_LOOP_WINDOW`).
  - Attempts bounded container self-healing restarts (`FORGELAB_SELF_HEAL_ENABLED=true`, `FORGELAB_SELF_HEAL_MAX_RESTARTS=3`) when enabled.
  - When sustained failures exceed `FORGELAB_AUTO_ROLLBACK_THRESHOLD` (outside `FORGELAB_AUTO_ROLLBACK_COOLDOWN`), triggers automatic rollback to the prior known-good release (`engine_recovery.go`), preserving and inspect-verifying the previous healthy container before declaring restoration successful.
  - In addition, services can opt into `deployment_mode: "blue_green"` (`TrafficRouter` in `internal/proxy/reverse_proxy.go`), routing HTTP traffic only after the replacement container passes health checks.

---

## Deployment Safety Invariant

When a new deployment fails:

```
Deployment 14: RUNNING (current)
Deployment 15: QUEUED → BUILDING → FAILED

Result:
- Deployment 14 remains RUNNING
- Deployment 15 is recorded as FAILED with failure reason
- project.current_deployment_id still points to deployment 14
```

Traffic switching only happens after the new deployment reaches RUNNING:

```
Deployment 14: RUNNING (current)
Deployment 15: QUEUED → BUILDING → STARTING → HEALTH_CHECKING → RUNNING

Result:
- project.current_deployment_id updated to deployment 15
- Deployment 14 container stopped and marked STOPPED
```

---

## Rollback Behavior

Rollback is modeled as creating a new deployment from a previous known-good deployment's configuration:

```
User requests rollback to deployment 12
→ New deployment 16 is created using deployment 12's image
→ Container started from that image
→ Health check
→ If healthy: deployment 16 becomes current, old deployment stopped
→ If unhealthy: deployment 16 marked FAILED, previous remains current
```

This preserves the deployment safety invariant — rollback follows the same lifecycle as any other deployment.

---

## Project Identity vs. Deployment Identity

| Concept | Identity | Notes |
|---------|----------|-------|
| User | UUID | Durable, globally unique |
| Project | UUID | Durable, globally unique. Name is display-only. |
| Deployment | UUID | Durable, globally unique. deploy_number is sequential per project. |
| Container | Docker container ID | Transient, tied to a specific deployment |
| Image | Docker image tag | `forgelab/<project-id>:<deploy-number>` |

Two projects using the same repository are **completely separate entities** with separate UUIDs, deployments, logs, and WebSocket streams.

### Identifier Format Standard: UUID vs. ULID
Historical architecture discussions evaluated ULIDs for lexicographical sorting. However, **UUIDv4 is the active standard** across the entire platform:
- Generated in PostgreSQL via `gen_random_uuid()`
- Modeled in Go using `github.com/google/uuid`
- Utilized in all REST paths (`/api/projects/:id`) and WebSocket channels (`deployment:<uuid>`)
- Enforced in database unique indexes and ownership checks

ULID migration is explicitly deferred and must not be initiated without an approved Architectural Decision Record.

---

## Local Source Ingestion & Deployment Architecture

ForgeLAB supports three distinct source ingestion models:

### 1. Direct Local Directory Deployment (`source_type: "local_directory"`) — Primary Computer Workflow
- **No Browser Source Upload:** Files are never transferred across the network or enumerated as browser File objects.
- **Backend Host Visibility:** The backend accesses the project directly from disk under configured `FORGELAB_ALLOWED_SOURCE_ROOTS`. In Docker Compose, the backend mounts `${FORGELAB_HOST_SOURCE_ROOT:-./}:/host-projects:ro` as a read-only volume, and the application safely translates host paths to container paths.
- **Fast Metadata Inspection:** `POST /api/sources/local/validate` inspects project manifests and directory structure directly, pruning ignored directories without full-tree walking.
- **Direct Filesystem Build:** The deployment engine builds directly from the validated directory without duplicating tens of thousands of files into `data/builds/<deployment-id>`.
- **Streaming Build Context:** Concurrently streams the Docker build context using `io.Pipe()` and `tar.Writer`, eliminating in-memory `bytes.Buffer` allocation.
- **.dockerignore Early Pruning:** Skips `node_modules`, `.git`, `.next`, cache dirs, etc. before descending into them.
- **Virtual Dockerfiles:** Auto-detected build strategies stream generated Dockerfiles directly into the in-memory TAR stream, leaving the host filesystem pristine and supporting read-only source mounts.

### 2. Local Source Archive Upload (`source_type: "local_upload"`) — Fallback Computer Workflow
- Used when direct filesystem access is unavailable.
- Browser uploads a `.zip`, `.tar.gz`, or `.tgz` archive via `POST /api/sources/upload`.
- Extracted into an isolated, random UUID source workspace (`data/sources/<source-id>`).
- Built from the isolated source workspace.

### 3. GitHub Repository Import (`source_type: "github"`)
- Users authorize GitHub via OAuth.
- Exact commit SHA is resolved via GitHub API (`ResolveCommitSHA`) and pinned to the snapshot.
- Source tarball is fetched into an isolated temporary analysis workspace and strictly cleaned up after analysis.
- Subsequent deployments use the exact pinned commit SHA, guaranteeing zero divergence from analyzed code.

### 4. Local Agent Connected Source (`source_type: "local_agent"`)
- Users connect via the local ForgeLAB agent running on the host.
- Ephemeral credentials encrypted via AES-256-GCM.
- Deterministic SHA-256 source fingerprinting.

---

## Unified Deployment Pipeline Architecture

ForgeLAB implements a unified 7-stage deployment pipeline:

`Source → Immutable Snapshot → Discovery → Deployment Plan → User Review → Release → ServiceDeployments`

1. **Source**: Ingestion from GitHub, Local Directory, Local Agent, or Archive Upload.
2. **Immutable Snapshot**:
   - Materializes an isolated workspace with a deterministic fingerprint or pinned commit SHA.
   - For GitHub: exact 40-character commit SHA is resolved and recorded.
   - Automatic `.env` and environment-file discovery with conflict detection. Existing ForgeLAB secret values are strictly preserved without being overwritten (`overridden_by_forgelab`).
3. **Discovery**:
   - Authoritative discovery engine (`internal/discovery`) inspects topology (`compose`, `monorepo`, `single_service`).
   - Identifies individual deployable services, runtimes, package managers, Dockerfiles, and Docker Compose manifests (`compose.yaml`, `compose.yml`, `docker-compose.yaml`, `docker-compose.yml`).
   - Discovers declared ports, healthchecks, dependencies (`depends_on`), persistent named volumes, and isolated networks.
   - Constructs a Directed Acyclic Graph (DAG) with execution tiers and cycle detection.
4. **Deployment Plan**:
   - Generates an immutable `DeploymentPlan` blueprint capturing source revision, deployment strategy, services, execution tiers, endpoints (public vs internal), volumes, and environment provenance.
5. **User Review**:
   - Frontend provides an interactive plan review step in the project creation workflow.
   - Users inspect execution tiers, service classifications, public/internal endpoints, persistent volumes, and environment variables before committing deployment.
6. **Release**:
   - Orchestration layer (`Deployment`) manages release-level state and orchestrates execution across DAG tiers.
7. **ServiceDeployments**:
   - The fundamental unit of deployment execution. Every service retains independent logs, status, resources, container, deployment history, and rollback.

---

## Deployment Strategies

### Repository-Level Strategies
- **Docker Compose (`compose`)**: Multi-service topology parsed from Compose manifests. Manages internal networking, volumes, service roles, and dependency tiers.
- **Individual Dockerfiles (`dockerfile`)**: Multi-service or single-service topology driven by explicit Dockerfiles in service source directories.
- **ForgeLAB Generated Containers (`auto`)**: Automatic multi-stage container generation based on detected runtimes and package managers.
- **Custom Configuration (`custom`)**: User-overridden build and run commands.

### Service-Level Strategies
- **Dockerfile (`dockerfile`)**: Service built from a designated Dockerfile path.
- **ForgeLAB Auto (`auto`)**: Service built via runtime-specific generated Dockerfile.
- **Custom Commands (`custom`)**: Service built using customized build and start commands.
- **Pre-built Image (`image`)**: Infrastructure services (e.g. PostgreSQL, Redis) pull and run verified pre-built images without build steps.

---

## Compose Execution Foundation

ForgeLAB provides Compose-style execution capabilities natively within its single control-plane architecture:

1. **Per-Project Docker Network & Compose Normalization**:
   - Normalized default Docker bridge network (`forgelab-net-<projectID>`).
   - Implicit (unspecified) networks and explicitly declared `"default"` networks are normalized to map to the identical Docker network name, resolving the disconnect where implicit-network and explicit-default services were unable to communicate.
   - Custom networks, explicit Docker network names (`name:` / `DockerName`), service aliases, and `external: true` attachments are strictly preserved and validated against existing Docker networks for driver and internal isolation compatibility.
   - Strict tenant isolation: services are never attached to a common network just to force connectivity; services on isolated custom networks remain strictly segregated.
2. **Authoritative Internal Port Resolution**:
   - A single authoritative internal-port resolver (`models.ResolveEffectivePort` and `models.ResolveEffectiveInternalPort`) is used across container creation, container startup, the runtime `PORT` variable, generated peer connection URLs (`DATABASE_URL`, `REDIS_URL`, `BACKEND_URL`), health-check probes, project topology diagnostics, upstream resolution, and Caddy ingress.
   - Precedence: explicit `PORT` in service environment or encrypted secrets > declared non-8080 port > infrastructure standard ports (5432 for Postgres, 6379 for Redis, 3306 for MySQL, 27017 for Mongo, 5672 for AMQP, 9200 for Elasticsearch, 80 for Web) > declared port > default 8080.
   - Peer services connecting to a service with a runtime `PORT` override connect to that exact overridden port over Docker internal DNS.
3. **Inter-Service Connectivity & Dependency Preflight Validation**:
   - Preflight validation (`ValidateDeploymentPreflight`) checks all `depends_on` relationships against `DoServicesShareNetwork`, failing closed with actionable diagnostics if dependent services do not share an effective Docker network.
   - Connection variable generation (`resolveInterServiceConnectionEnv`) verifies effective network sharing before emitting peer variables (`DATABASE_URL`, `REDIS_URL`, `BACKEND_URL`, etc.), preventing misleading connection strings for isolated services.
   - Ambiguity prevention: generic backend variables (`BACKEND_URL`, `BACKEND_INTERNAL_URL`, `API_URL`) are emitted only when exactly one reachable backend service exists. Unambiguous per-service variables (`<SERVICE>_URL`, `<SERVICE>_INTERNAL_URL`, `<SERVICE>_HOST`, `<SERVICE>_PORT`) are always generated for all reachable services.
4. **Ingress Reliability & Blue-Green Staging Isolation**:
   - Required ingress network creation and attachment failures are treated as fatal deployment errors triggering container cleanup and stateful rollback.
   - During deployment and health-checking, candidate containers are attached to `forgelab-ingress-net` with a staging candidate alias (`forgelab-app-candidate-<deployID>`).
   - Public routing aliases (`forgelab-app-<serviceID>` and `forgelab-app-<projectPrefix>-<serviceName>`) are attached only after all health checks succeed during promotion. Caddy never routes public traffic to unverified candidate containers.
   - In blue-green rollbacks, failed containers are stopped and pruned before public traffic ever reaches them. Privileged control plane containers (`backend`, `postgres`, `redis`) remain strictly isolated on the control plane network.
5. **Persistent Named Volumes**:
   - Managed Docker named volumes (`forgelab-vol-<projectID>-<volumeName>`) attached to containers with configurable mount points and read-only flags.
   - Preserves state across container restarts and redeployments.
6. **DAG Dependency Ordering**:
   - Services are partitioned into execution tiers (e.g. Tier 1: `db`, `redis` → Tier 2: `backend`, `worker` → Tier 3: `frontend`).
   - Tiers execute sequentially; within each tier, services execute concurrently subject to semaphore limits.
   - If a dependency fails healthcheck gating, downstream dependent services are halted and marked failed.
7. **Endpoint Classification**:
   - **Public Endpoints**: Frontend and designated public services bind host ports from the dynamic port pool (`10000–60000`).
   - **Internal Endpoints**: Infrastructure, worker, and internal backend services do not bind host ports, keeping internal databases and caches isolated from the host network.
8. **Service Role Classification**:
   - `application`: Web user interfaces and API services.
   - `worker`: Background workers and task consumers.
   - `infrastructure`: Pre-built databases, caches, and message queues.
   - `job`: One-off tasks or batch operations.

**Architectural Boundary:** ForgeLAB explicitly avoids Kubernetes, multi-node clustering, distributed scheduling, or VM orchestration. All capabilities are implemented purely on top of the local Docker Engine SDK.

---

## How Deployment Work Is Queued

1. User triggers deployment via REST API
2. A deployment record is created in PostgreSQL with status QUEUED
3. A deployment job is published to Redis (deployment ID as payload)
4. The deployment worker (goroutine in the same process for MVP) picks up the job
5. Worker executes the deployment pipeline: clone → build → start → health check
6. At each phase, status is updated in PostgreSQL and events published to Redis pub/sub
7. WebSocket hub subscribes to Redis pub/sub and forwards scoped events to connected clients

---

## Log Pipeline

```
Docker container stdout/stderr
       │
       ▼
ForgeLab Docker SDK (log stream)
       │
       ▼
Log Processor (secret redaction)
       │
       ├──► PostgreSQL (deployment_logs table — persistence)
       │
       └──► Redis pub/sub (channel: deploy:<deployment-id>:logs)
               │
               ▼
         WebSocket Hub
               │
               ▼
         Browser (scoped to project/deployment)
```

---

## Extensibility Points

The architecture is designed so these future capabilities can be added without rewriting the foundation:

| Capability / Extension Area | Status | Architecture / Extension Point |
|-----------------------------|--------|--------------------------------|
| Worker separation | Future Extension | Redis queue already exists; workers can become separate processes |
| Multi-node scheduling | Future Extension | Deploy queue is Redis-based, not in-process |
| RBAC | Future Extension | `user_id` already on projects; add roles/permissions table |
| Multi-environment targets | Future Extension | Add `environment_id` to deployments and env vars |
| GitHub import & push webhooks | Implemented | `github_service.go`, `repository_import_service.go`, `webhook_service.go` |
| Resource limits | Implemented | `trust_boundary.go` CPU/memory/PIDs enforcement |
| Custom domains & HTTPS | Implemented | `domain_service.go`, `CaddySyncer`, `caddy:2-alpine` via `CADDY_ADMIN_URL` |
| Operational audit logging | Implemented | `AuditService` + PostgreSQL `audit_logs` (`000027_audit_logs`) with key redaction |
| Native telemetry & diagnostics | Implemented | `engine_metrics.go`, `MetricsService` (`000026_metrics_history`), `engine_diagnostics.go` |

---

## Hardening & Security Architecture Specifications

### 1. Redis Queue Atomicity & Lease-Fencing
All mutations involving job lease tokens, attempt counters, dead-letter queues (DLQ), and processing set removals are implemented via atomic Lua scripts in `backend/internal/queue/redis_queue.go`. A worker holding an expired or mismatched lease token cannot alter queue state or evict replacement workers, eliminating lease-fencing races under concurrent timeouts.

### 2. Rate Limiting Model
Rate limiting operates via a **Fixed-Window Counter** with Redis backing (and in-memory fallback). Reverse proxy client-IP extraction strictly enforces trusted proxy allowlists (`RATE_LIMIT_TRUSTED_PROXIES`), stripping untrusted forwarded headers at ingress to prevent spoofing.

### 3. Deployment Rollback Immutability
Rollbacks operate under `execution_mode = "reuse_image"`. The control plane reuses the immutable image referenced by `image_digest` or `image_tag` and snapshotted environment configuration without recloning or rebuilding from current repository source. If the target image is absent in Docker daemon, the rollback fails closed.

### 4. Build Secrets Isolation
Variables flagged `is_secret = true` are isolated from Docker `BuildArgs` and image layer history (`docker history`). Only non-secret build arguments are provided to the build context. Secret values are passed directly into the active log redactor and encrypted at rest with AES-256-GCM.

### 5. Docker Runtime Isolation & Authoritative Quotas
Container configuration is validated through authoritative unified boundaries in `trust_boundary.go`:
- CPU limits: 100m to 16,000m (nanocpus enforced).
- Memory limits: 64MB to 32,768MB.
- PIDs limits: 16 to 4,096.
- Defense-in-depth isolation: `CapDrop: ["ALL"]`, `SecurityOpt: ["no-new-privileges:true"]`, `Tmpfs: {"/tmp": "rw,noexec,nosuid,size=64m"}`, `LogConfig: {"max-size": "10m", "max-file": "3"}`.
- Host mounts are restricted strictly to configured allowlist prefixes; sensitive mounts (`/var/run/docker.sock`, `/etc`, `/proc`, `/sys`) are unconditionally rejected.

### 6. Daemon Container & Port Reconciliation vs. Image Garbage Collection
- **Separation of Responsibilities:** Container and port reconciliation is strictly decoupled from Docker image garbage collection:
  - **Container & Port Reconciliation:** Runs immediately at server startup and repeats frequently (every 2 minutes) to detect exited or crashed containers, clean up orphaned containers in terminal states, and reconcile the in-memory `PortManager` with active host port allocations. It does NOT invoke Docker image pruning.
  - **Periodic Garbage Collection:** Pruning expired build directories in `workDir` and dangling Docker images runs on a separate, less frequent background schedule (configurable via `FORGELAB_IMAGE_PRUNE_INTERVAL`, defaulting to 1 hour). Image pruning is never run directly inside the rapid 2-minute container reconciliation loop.
  - **Observable Diagnostics:** Failures during workspace removal or Docker image pruning (`dockerClient.ImagesPrune`) are explicitly logged with context and returned rather than silently swallowed.

### 7. Docker Build Concurrency, Slot Lifecycle & BuildKit Reliability
- **Decoupled Concurrency:** ForgeLAB separates service deployment concurrency from Docker image build concurrency. Service deployments (source resolution, staging, container launch, and health checking) run concurrently, while `ImageBuild` calls are gated through a thread-safe `BuildSemaphore`.
- **Upfront Build Slot Acquisition Ordering:** Build capacity MUST be acquired BEFORE opening expensive or unbuffered context generation/streaming connections (such as the Local Agent `/stream-context` HTTP response stream). Opening an HTTP response stream prior to acquiring the build slot results in idle network timeouts, TCP socket drops, and `unexpected EOF` errors when build slots are contested.
- **Structured Queue Diagnostics & Ownership:** The `BuildSemaphore` tracks structured owner metadata (`deployment_id`, `service_deployment_id`, `service_name`, `phase`, `entered_queue_at`, `acquired_at`) and provides real-time progress reporting (`position`, `wait_duration`, current slot owner). Services waiting for build slots surface their position and current owner rather than hanging silently.
- **Windows Named Pipe & BuildKit Context Submission Invariant:**
  - On Windows hosts with Docker Desktop, the Docker client communicates via the named pipe `//./pipe/docker_engine`.
  - Go's `net/http` client only populates `Request.ContentLength` when the request body is a `*bytes.Reader`, `*bytes.Buffer`, or `*strings.Reader`. When an `*os.File` or unseekable streaming wrapper is passed to `cli.ImageBuild`, `net/http` transmits the request body using `Transfer-Encoding: chunked`.
  - Docker Desktop's named pipe proxy / BuildKit daemon on Windows frequently fails to unpack chunked tar request streams, reporting `failed to read dockerfile: archive/tar: invalid tar header`.
  - Staging the completed, validated archive to disk and submitting it to `ImageBuild` as a memory-buffered `*bytes.Reader` (for contexts <= 512 MB) ensures `Content-Length` is explicitly set and chunked transfer encoding is disabled, guaranteeing 100% reliable BuildKit context parsing.
- **Configurable Phase Timeouts:**
  - Docker image compilation is governed by `FORGELAB_DOCKER_BUILD_TIMEOUT` (default: 45 minutes), replacing previous hardcoded 15-minute limits.
  - Context staging, transfer deadlines, and queue waiting operate under independent timeouts, allowing actionable differentiation between source network aborts, Docker daemon timeouts, and application compilation failures.
- **Exact Dockerfile Resolution:**
  - `tararchive.ValidateTarArchive` and `extractDockerfileFromTar` enforce exact normalized relative path matching (e.g. `backend/Dockerfile` vs `frontend/Dockerfile` vs root `Dockerfile`), preventing collisions caused by basename matching.
- **DAG Status Discrimination:**
  - Downstream services whose prerequisites fail or do not meet required dependency conditions are marked as `models.DeployStatusSkipped` with the exact failing dependency and condition, never reported as failed builds.
- **Configurable Concurrency Limit:** Build concurrency is configured via `FORGELAB_MAX_CONCURRENT_BUILDS` or `FORGELAB_MAX_DOCKER_BUILDS`. For local development and Docker Desktop environments, it defaults conservatively to `1` to avoid containerd snapshotter layer export collisions (`io.containerd.content.v1.content/ingest/` rename races).
- **Safe Semaphore Lifecycles:** The `BuildSemaphore` guarantees slots are released on build success, daemon failure, timeout, or context cancellation without deadlocks or slot leaks.
- **Mutual Build / Prune Synchronization Invariant:**
  - Docker image builds (`ImageBuild`) and Docker image pruning (`ImagesPrune`) are mutually synchronized at the Docker engine level using a shared/exclusive lock (`buildMaintenanceMu sync.RWMutex`).
  - **Shared/Read Access for Builds:** `buildImage` acquires the read lock before acquiring `BuildSemaphore` and holds it across the entire lifecycle of the build, including response stream parsing until `io.EOF`, ensuring containerd layer ingestion and blob commit are complete before any pruning can run.
  - **Exclusive/Write Access for Maintenance:** `PruneDanglingResources` acquires the exclusive lock before calling `ImagesPrune` and releases it once the prune report is returned.
  - **Core Invariant:** NO `ImagesPrune` may execute while ANY `ImageBuild` is in-flight. NO new `ImageBuild` may begin while `ImagesPrune` is actively executing.
  - **Prevention of Containerd Layer Ingest Collisions:** This synchronization directly eliminates the containerd error: `failed to export layer: CreateDiff: mount callback failed ... failed to commit: rename .../io.containerd.content.v1.content/ingest/<id>/data .../io.containerd.content.v1.content/blobs/sha256/<digest>: no such file or directory`, which occurred when the 2-minute maintenance loop triggered `ImagesPrune` concurrently with an active multi-minute Docker build.
- **Error Classification & Diagnostics:** Errors returned during layer export (e.g. `CreateDiff`, `mount callback failed`, `io.containerd.content.v1.content`, `no such file or directory`) are classified as storage/daemon failures (`CategoryStorageDaemon`). The engine logs clear actionable diagnostics (inspecting Docker Desktop health, storage, and disk space) and queries non-sensitive Docker daemon info (Ping, ServerVersion, OS/Arch, StorageDriver) without leaking credentials or environment variables.

### 8. Local Agent Automatic `.env` Import & Precedence Rules
- **Automatic Import:** During project creation from a local repository (via Local Agent), ForgeLAB inspects `.env` files and imports missing environment variables into the project's Environment Settings.
- **Precedence Hierarchy:**
  1. Service-specific `.env` (`<repo_root>/<service_source_path>/.env`) overrides root-level variables.
  2. Root `.env` (`<repo_root>/.env`) provides default variables for all services.
  3. Existing user-configured ForgeLAB variables ALWAYS take precedence over imported values (`existing > imported`).
- **Secret Classification & Encryption:** Variables matching credential patterns (`*PASSWORD*`, `*SECRET*`, `*TOKEN*`, `*API_KEY*`, `*PRIVATE_KEY*`, `*DATABASE_URL*`) are classified as `is_secret = true`, unless prefixed with public indicators (such as `NEXT_PUBLIC_`). ALL imported variables are immediately encrypted at rest using AES-256-GCM.
- **Docker Build Context Isolation:** `.env` and `.env.*` are strictly excluded from Docker build context archives via `dockerignore.DefaultIgnorePatterns`. Environment variables are injected only at container runtime or via explicit BuildKit secret mounts, never baked into Docker images.
- **Parser Security Limits:** The `.env` parser enforces strict limits (maximum 512KB file size, 500 variables, 256 char key length, 8192 char value length) and literal parsing without executing shell expressions or subshells.

### 9. Idempotent Project Deletion Cleanup & Image Ownership
- **Two-Phase Error-Aware Deletion:** Project deletion is an error-aware, transactional, and retryable lifecycle operation rather than a best-effort blind deletion:
  1. **Deletion State Transition & Deployment Drain:** The project is locked and its status transitioned to `models.ProjectStatusDeleting` (`"deleting"`). Any active or queued deployments are immediately cancelled with reason `"Project deletion in progress"`.
  2. **Concurrency Invariant:** Both `CreateDeployment` and `CreateServiceDeployment` check the parent project's status under `FOR UPDATE` transaction locks. If the project is `deleting`, requests are rejected with `ErrProjectDeleting` (HTTP 409 Conflict), preventing new deployment pipelines from recreating containers or images during cleanup.
  3. **Docker Resource Cleanup (`CleanUpProjectResources`):**
     - Collects all containers owned by the project via Docker label `forgelab.project_id=<id>` as well as database deployment/service records. Orphaned containers not tracked in PostgreSQL are discovered and stopped/removed safely.
     - Handles already-removed resources safely (treating Docker `NotFound` / 404 as non-fatal).
     - Protects persistent volumes: Container removal specifies `RemoveVolumes: false` to guarantee persistent volumes are never wiped during project deletion.
     - Removes project bridge networks (`forgelab-net-<id>`).
     - Removes only project-owned images tagged with `forgelab.project_id=<id>` label or matching repo tag prefix `forgelab/<id>`, including rollback snapshots, without invoking global `ImagesPrune`. Never touches base images or other projects' images.
     - Clears host port bindings in `PortManager`.
  4. **Failure Atomicity & Retryability:** If any Docker cleanup step encounters an unrecoverable failure, the project record is NOT deleted from PostgreSQL. Its status is updated to `models.ProjectStatusFailed` and the error is returned to the client. The user can retry the deletion operation at any time. The database record is permanently removed (`DELETE FROM projects`) only after Docker cleanup completes with zero errors.

### 10. Startup & Continuous Runtime State Reconciliation
- **Synchronous Startup Initialization:** To fix the startup race condition where the frontend dashboard displays stale `running` states before background reconciliation completes, the control plane executes `ReconcileDaemonContainers` and `CheckContinuousRuntimeHealth` synchronously with a 15-second budget BEFORE starting the HTTP server listener.
- **Continuous Runtime Health & Exit Classification:**
  - Background ticker monitors container state continuously via Docker daemon inspection.
  - Distinguishes intentional stops (exit code 0 -> `models.ServiceStatusStopped`) from crashes (exit code != 0 or OOMKilled -> `models.ServiceStatusFailed`).
  - Missing containers are marked as `models.ServiceStatusFailed` with diagnostic reason `"container missing or removed from Docker daemon"`.
- **Automatic Parent Status Recalculation:** Whenever individual service containers exit, crash, or are removed, the engine immediately derives the parent project status using `CalculateProjectStatus` and broadcasts `project_status` WebSocket events on channel `project:<id>` so browser dashboards update in real time without requiring manual page reloads.

### 11. Redeploy vs. Start Semantics & Preview URL Consistency
- **Strict Preview URL Gating:** Preview URLs are strictly suppressed unless the corresponding service or project container is confirmed running (`status === 'running'`). Stopped, deploying, and failed services display their allocated port or `—`, but never an active preview link.
- **Redeploy vs. Start:**
  - If a container is stopped and its container definition remains intact on the Docker daemon, the user can use `Start` to resume execution without rebuilding.
  - If a service or project was previously deployed and is currently inactive (e.g. stopped, crashed, failed), the dashboard and service cards expose a prominent **Redeploy** action that triggers the deployment pipeline.
  - Previous successful deployment history (`current_deployment_id`, `image_digest`, historical configurations) is preserved, ensuring rollback guarantees are retained.

### 12. Session Reliability & Cross-Tab Refresh Coordination
- **Cross-Tab Refresh Synchronization:** Frontend session refreshes are coordinated across multiple browser tabs using the Web Locks API (`navigator.locks.request('forgelab_auth_refresh_lock', ...)`) with a safe in-memory fallback.
- **Recheck After Lock Acquisition:** When multiple tabs encounter an expired access token simultaneously, only the lock-winning tab executes the refresh HTTP call (`/api/auth/refresh`). Waiting tabs recheck session freshness immediately upon acquiring the lock, skipping redundant token rotation and preventing accidental cookie invalidation.
- **BroadcastChannel Notification:** Successful refreshes broadcast a synchronization message over `new BroadcastChannel('forgelab_session_channel')` notifying peer tabs to reset their failure counts and synchronize timestamps.
- **WebSocket Ticket Authentication:** `CreateTicketHandler` validates incoming access tokens and strictly rejects expired tokens with HTTP 401 instead of silently degrading authenticated sessions to Guest mode. Guest sessions remain isolated and are enabled by default for local development (`isDev`), but disabled by default in production (`APP_ENV=production`) unless explicitly configured via `FORGELAB_ALLOW_GUEST_MODE=true`.
- **WebSocket Reconnection with Session Recovery & Bidirectional Session Updates:** When WebSocket connections receive authentication or ticket expiration errors, the client recovers the session via `SessionManager.fetchTicketWithSession()`, requests a fresh single-use ticket, and reconnects while strictly preserving `last_sequence` to replay missed logs without infinite refresh loops on resource-denied errors. During active WebSocket communication (incoming logs, status updates, pongs, or explicit `touch_session` / `session_update` frames), the session is continuously touched and extended, synchronizing session timestamps across tabs without extra HTTP overhead.
- **Upload Authentication Preflight:** Large source archives execute `SessionManager.preflightUploadSession()` prior to beginning file transmission. If transmission fails midway, the upload is never blindly retried without explicit user action.
- **Dynamic Cookie Expiration & Prolonged Sessions:** Refresh cookie `MaxAge` is derived dynamically from backend configuration `JWT_REFRESH_TOKEN_EXPIRY` (default 14 days) and access cookie from `JWT_ACCESS_TOKEN_EXPIRY` (default 48 hours), with frontend session inactivity limits extended to 24 hours (`INACTIVITY_TIMEOUT_MS = 24 * 60 * 60 * 1000`).

### 13. Subsystem Modularization & Separation of Responsibilities
To maintain maintainability and clean boundaries, oversized files across the backend and frontend are refactored into cohesive modules targeting ~300–500 lines:
- **Docker Engine:**
  - `engine.go`: Core struct, constructor, build semaphore, active execution registry.
  - `engine_deploy.go`: Release deployment DAG orchestration and multi-service lifecycle.
  - `engine_service_deploy.go`: Single service deployment execution pipeline.
  - `engine_app_control.go`: Application start, stop, and restart operations.
  - `engine_log_collectors.go`: Continuous container runtime log streaming, secret redaction, and WebSocket broadcasting.
  - `engine_cleanup.go`: Safe container, image, and network pruning.
  - `engine_reconcile.go`: Synchronous daemon container startup reconciliation.
  - `engine_networks.go`: Docker network creation, options, and cleanup.
  - `engine_runtime_health.go`: Periodic container inspection, self-healing restarts, crash-loop detection, and cooldown-guarded auto-rollback triggers.
  - `engine_recovery.go`: Previous container preservation and inspect-verified release/service restoration during recovery/rollback.
  - `engine_metrics.go`: TTL-cached, single-flight live Docker container metrics (`GetProjectRuntimeMetricsWithOptions`) and background sampling (`SampleActiveProjectsMetrics`).
  - `engine_volumes.go`: Persistent volume enumeration, disk usage reporting, `.tar.gz` backup streaming, and traversal-safe bounded restores.
  - `engine_diagnostics.go`: System & project operational diagnostics across Docker connectivity, failed deployments, resource pressure, and imports.
  - `engine_status.go`: Project and service status recalculation and status mapping.
  - `engine_stream.go`: Docker multiplexed log stream demuxing and timestamp stripping.
- **Services, Proxy & Queues:**
  - `deployment_service`: Modularized into `create`, `service_deploy`, `rollback`, `get`, `logs`, `reconcile`, and `status`.
  - `project_service`: Modularized into `crud`, `status`, and `env`.
  - `source_service`: Modularized into `credentials` and `ingest`.
  - `github_service`: Modularized into `auth`, `repos`, and `tarball`, paired with `repository_import_service.go` (restart recovery) and `webhook_service.go`.
  - `domain_service.go`, `metrics_service.go`, `audit_service.go`, `share_service.go`: Domain DNS/Caddy sync, historical telemetry retention, redacted audit logging, and tunnel shares.
  - `proxy/reverse_proxy.go`: Internal `TrafficRouter` for `blue_green` services and `CaddySyncer` Admin API integration.
  - `agent/server`: Modularized into `auth`, `folders`, and `sources` (paired with `tararchive` & `security` Windows canonicalization).
  - `queue/redis_queue`: Modularized into `leases`, `recovery`, `scripts`, and `worker`.
  - `websocket/hub`: Modularized into `tickets`, `subscriptions`, and `events`.
- **Frontend API & Console Architecture:**
  - `lib/api/`: Domain clients (`auth-client`, `projects-client`, `services-client`, `env-client`, `integrations-client`, `sources-client`, `agent-client`, `discovery-client`, `observability-client`) built on `base.ts`, exported through `client.ts`.
  - `features/projects/`: Dedicated panels for domains (`domains-panel.tsx`), volumes & disk usage (`volumes-panel.tsx`), cached/historical runtime metrics (`runtime-metrics-panel.tsx`), service topology (`topology-section.tsx`), and sharing (`share-modal.tsx`).

### 14. Control-Plane Isolation, Gateway Security & Container Hardening
- **Control-Plane Network Isolation & Ingress Data Plane:**
  - The privileged ForgeLAB backend container is never attached to tenant application Docker networks or the tenant ingress network, preserving Invariants 4 & 6.
  - Dedicated Ingress Data Plane (`forgelab-ingress-net`): Public and custom-domain application containers attach to `forgelab-ingress-net` with aliases (`forgelab-app-<id>`, `forgelab-app-<proj[:8]>-<name>`).
  - Containerized Ingress Resolution: In Docker environments, Caddy connects directly to container aliases on `forgelab-ingress-net` at `service.InternalPort`, completely eliminating the loopback-published host port reachability mismatch. In host-native environments, Caddy routes to published `HostPort` bindings (`127.0.0.1:<hp>`).
  - Same-Origin `/api` by Default: Browser-facing variables (`NEXT_PUBLIC_API_URL`, `VITE_API_URL`, `API_URL`) default to same-origin `"/api"`. `healLocalhostEnvironment` auto-heals localhost targets to same-origin paths, ensuring shared links work from any remote visitor device without targeting the visitor's local machine.
  - Upstream resolution strictly validates and blocks routing to management services (:8080, :4142, :3000, :5432, :6379, the Docker socket, `forgelab-backend`, and `forgelab-frontend`).
  - Consistent Tunnel Routers: `LocalRouter` (Yamux tunnel) and `ShareScopedRouter` (Cloudflare) enforce identical `StripPrefix`, `Location` redirect rewriting (re-mapping internal host/port to `https://<publicHost>`), and `Set-Cookie` domain sanitization.
- **Proxy Trust & Dynamic CORS Security:**
  - Untrusted client requests have all forwarding headers (`X-Forwarded-For`, `X-Forwarded-Proto`, `X-Forwarded-Host`) stripped before reaching routing middleware. Forwarding headers are parsed right-to-left exclusively when originating from configured trusted proxies (`RATE_LIMIT_TRUSTED_PROXIES`).
  - HSTS headers are applied strictly to direct TLS connections or verified trusted-proxy HTTPS requests.
  - Preview origin validation in CORS uses a dynamic thread-safe host registry (`RegisterPreviewHost`, `UnregisterPreviewHost`), rejecting arbitrary `*.trycloudflare.com` wildcards.
- **Gateway & Tunnel Reliability:**
  - Verified TLS is mandatory for gateway connections in production (`!isDev`). `GATEWAY_TLS_SKIP_VERIFY=true` is rejected during configuration validation, and automatic TLS-to-plaintext fallback is eliminated.
  - Cloudflare Quick Tunnel child process lifecycles use `cmd.Cancel` with graceful `os.Interrupt`, 3-second wait delays, and synchronized `sync.WaitGroup` process reaping on `Close()`.
  - Ephemeral stale shares from previous runs are reconciled and marked revoked upon server startup.
- **Container Capability Allowlist & Quotas:**
  - Capabilities use a strict **allowlist** (`ValidateCapabilities`) permitting only `["CAP_CHOWN", "CHOWN", "SETGID", "SETUID"]` alongside `CapDrop: ["ALL"]`; any requested capability outside the allowlist is rejected with `ErrCapabilityNotAllowed`.
  - Support for declared non-root `user` execution profiles in Compose manifests and service definitions is propagated to `containerConfig.User`.
  - Owner-level cumulative resource quotas (`ValidateOwnerResourceQuota`) and a 1GB cumulative source upload quota (`MaxOwnerStorageQuotaBytes`) prevent resource exhaustion across multi-project tenant workloads.
- **Extended Token Lifespans & Concurrent Refresh Recovery:**
  - JWT access tokens last more than a day (default 48 hours / 2 days) and refresh tokens last more than a week (default 14 days / 2 weeks), supporting both standard duration strings (`"48h"`, `"2d"`, `"14d"`, `"30d"`) and numeric values (`2880`, `14`).
  - Refresh token rotation includes bounded retry cache spin on revocation checks to tolerate concurrent in-flight requests, and the frontend includes a 150ms grace recovery before emitting session expiration.
  - Active WebSocket streams update and prolong user sessions seamlessly via `touch_session` and `session_updated` messaging.




