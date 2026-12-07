# ForgeLAB — Architecture Diagrams

**Status:** Current Implementation Reference  
**Source of Truth:** Derived from `backend/cmd/`, `backend/internal/`, `backend/migrations/`, `frontend/src/`, `infra/caddy/`, and `docker-compose.yml`

---

## Related Documents

- [README.md](../README.md) — Project overview, setup workflows, and feature summary
- [docs/00-current-state.md](00-current-state.md) — Current implementation snapshot and capability matrix
- [docs/04-architecture-decisions.md](04-architecture-decisions.md) — Core architecture, state machine, and data models
- [docs/05-security-trust-boundaries.md](05-security-trust-boundaries.md) — Security model, Docker socket trust, CSP, and secrets
- [docs/06-websocket-contract.md](06-websocket-contract.md) — WebSocket ticket authentication and Redis Pub/Sub contract
- [docs/10-frontend-architecture.md](10-frontend-architecture.md) — Next.js App Router, deployment modes, and API proxy
- [docs/11-development-environment.md](11-development-environment.md) — Docker Compose stack, ports, and environment variables

---

## 1. System Architecture

High-level runtime topology of ForgeLAB in **full self-hosted mode**, showing the Next.js 16 frontend, Go control plane, PostgreSQL 16, Redis 7, Docker Engine, host Local Agent, Caddy reverse proxy, and outbound public sharing providers.

```mermaid
flowchart TB
    Browser["Developer Browser (:3000)"]
    Visitor["External Visitor (:80 / :443)"]

    subgraph Frontend["Next.js 16.4.6 Frontend (:3000)"]
        NextApp["App Router UI (marketing, auth, app)"]
        NextProxy["Same-Origin Proxy (/api/[[...path]])"]
    end

    subgraph HostAgent["Host Desktop Session (Optional)"]
        Agent["forgelab-agent (127.0.0.1:4142)"]
    end

    subgraph ControlPlane["Go Control Plane (cmd/server :8080)"]
        ChiAPI["chi REST API + Auth + RateLimit"]
        WSHub["WebSocket Hub (/api/ws)"]
        Worker["Deployment Queue Worker"]
        Engine["Docker Engine Controller"]
        Monitor["Health, Self-Heal & Metrics Loops"]
        TrafficRouter["TrafficRouter (/proxy/services/{id})"]
        TunnelMgr["TunnelManager / Cloudflared"]
    end

    subgraph DataPlane["State & Messaging"]
        PG["PostgreSQL 16 (pgxpool)"]
        Redis["Redis 7 (Queue, Leases, Pub/Sub, RateLimit)"]
    end

    subgraph Runtime["Container Runtime & Ingress"]
        Docker["Docker Engine SDK (/var/run/docker.sock)"]
        TenantNet["Isolated Tenant & Ingress Networks"]
        AppContainers["Deployed Service Containers (:10000-60000)"]
        Caddy["Caddy 2 Reverse Proxy (:80 / :443, Admin :2019)"]
    end

    subgraph Sharing["Public Preview Sharing (Outbound Only)"]
        CF["Cloudflare Quick Tunnels (trycloudflare.com)"]
        Gateway["Public Gateway (cmd/gateway :8443 Yamux / :443)"]
    end

    Browser -->|HTTP / Same-Origin /api/*| NextApp
    NextApp --> NextProxy
    Browser -->|WS /api/ws?ticket=...| WSHub
    Browser -.->|Loopback Folder Picker| Agent
    Agent -.->|Streaming TAR Build Context| Engine

    NextProxy -->|BACKEND_INTERNAL_URL :8080| ChiAPI
    ChiAPI --> PG
    ChiAPI --> Redis
    ChiAPI -->|Enqueue Job| Redis
    Redis -->|BRPOP + Lease| Worker
    Worker --> Engine
    Engine -->|ImageBuild / ContainerCreate| Docker
    Docker --> TenantNet
    TenantNet --> AppContainers
    Monitor -->|Inspect / Stats / Restart| Docker
    Monitor -->|Sampled Metrics| PG
    Engine -->|Log Streams| WSHub
    WSHub <-->|Pub/Sub| Redis

    Visitor -->|Custom Domain HTTPS| Caddy
    Caddy -->|Admin API Sync :2019| DomainSvc["DomainService"]
    DomainSvc --> ChiAPI
    Caddy --> AppContainers
    Caddy --> TrafficRouter
    TrafficRouter --> AppContainers

    Visitor -->|Public Preview URL| CF
    Visitor -->|Public Preview URL| Gateway
    TunnelMgr -->|Outbound QUIC/HTTP2| CF
    TunnelMgr -->|Outbound Yamux TLS| Gateway
    TunnelMgr --> AppContainers
```

---

## 2. Backend Architecture

Internal Go package organization under `backend/cmd/` and `backend/internal/`, showing entrypoints, HTTP routing/middleware, domain services, background workers, and infrastructure adapters.

```mermaid
flowchart LR
    subgraph Entrypoints["Binaries (backend/cmd/)"]
        ServerCmd["cmd/server"]
        AgentCmd["cmd/agent"]
        GatewayCmd["cmd/gateway"]
        MigrateCmd["cmd/migrate"]
    end

    subgraph Transport["HTTP & Realtime Layer"]
        MW["internal/middleware (TrustedProxy, SecurityHeaders, CORS, Auth, MaxBodySize)"]
        RL["internal/ratelimit (Fixed-Window Redis + Memory Fallback)"]
        Handlers["internal/handlers (Auth, Project, Service, Env, Domain, Volume, Webhook, Integration, Source, Discovery, Share, Diagnostics, Audit, Health)"]
        WS["internal/websocket (Hub, Single-Use Tickets, Redis Pub/Sub)"]
    end

    subgraph Domain["Domain Services (internal/services)"]
        UserSvc["UserService & OAuthService"]
        ProjSvc["ProjectService & ServiceService"]
        DeploySvc["DeploymentService"]
        SecretSvc["SecretService (AES-256-GCM)"]
        GitHubSvc["GitHubService, GitHubAppManager & RepositoryImportService"]
        DomainSvc["DomainService"]
        WebhookSvc["WebhookService"]
        ShareSvc["ShareService"]
        MetricsSvc["MetricsService & AuditService"]
    end

    subgraph CoreEngine["Discovery, Build & Runtime"]
        Discovery["internal/discovery (Compose Parser, Kahn DAG, Fingerprints)"]
        Detector["internal/detector & internal/analyzer"]
        DockerEng["internal/docker (Engine, Build, Health, Lifecycle, SharedBuildCoordinator, Volumes, Metrics)"]
        Queue["internal/queue (DeploymentQueue, Lease Tokens, Lua Recovery)"]
        ProxyPkg["internal/proxy (TrafficRouter, CaddySyncer)"]
        TunnelPkg["internal/tunnel (CloudflareProvider, GatewayProvider, LocalRouter)"]
    end

    subgraph SecurityInfra["Security & Persistence Primitives"]
        AuthPkg["internal/auth (JWTManager)"]
        CryptoPkg["internal/crypto (AES-256-GCM)"]
        SecPkg["internal/security (PathValidator, NTFS/Symlink Canonicalization)"]
        TarPkg["internal/tararchive & internal/dockerignore"]
        NetPkg["internal/network (PortManager 10000-60000)"]
        LogPkg["internal/logging (Secret Redactor)"]
        DBPkg["internal/database (pgxpool & Redis)"]
        Models["internal/models"]
    end

    ServerCmd --> MW --> RL --> Handlers
    ServerCmd --> WS
    Handlers --> Domain
    Handlers --> Discovery
    Handlers --> DockerEng
    Domain --> CoreEngine
    Domain --> SecurityInfra
    CoreEngine --> SecurityInfra
    AgentCmd --> SecPkg
    AgentCmd --> TarPkg
    GatewayCmd --> TunnelPkg
    MigrateCmd --> DBPkg
```

---

## 3. Database Architecture

Entity-relationship diagram derived directly from PostgreSQL migrations `000001` through `000027` in `backend/migrations/`.

```mermaid
erDiagram
    users ||--o{ auth_identities : "has OAuth links"
    users ||--o{ refresh_tokens : "owns sessions"
    users ||--o{ github_integrations : "connects OAuth/PAT"
    users ||--o{ github_app_installations : "links GitHub Apps"
    users ||--o{ source_workspaces : "owns uploads"
    users ||--o{ sources : "owns sources"
    users ||--o{ repository_imports : "initiates imports"
    users ||--o{ projects : "owns projects"
    users ||--o{ audit_logs : "generates events"

    projects ||--o{ services : "contains services"
    projects ||--o{ deployments : "tracks releases"
    projects ||--o{ environment_variables : "stores encrypted secrets"
    projects ||--o{ custom_domains : "binds domains"
    projects ||--o{ public_shares : "exposes previews"
    projects ||--o{ webhook_deliveries : "deduplicates webhooks"
    projects ||--o{ service_metrics_samples : "records telemetry"
    projects ||--o{ audit_logs : "scopes audit trail"

    sources ||--o{ projects : "feeds source"
    sources ||--o{ services : "feeds service"
    repository_imports ||--o| projects : "materializes"

    deployments ||--o{ service_deployments : "orchestrates"
    deployments ||--o{ deployment_logs : "records release logs"
    services ||--o{ service_deployments : "deploys independently"
    services ||--o{ deployment_logs : "scopes service logs"
    services ||--o{ environment_variables : "scopes service env"
    services ||--o{ custom_domains : "routes traffic to"
    services ||--o{ service_metrics_samples : "samples CPU/RAM/IO"
```

---

## 4. Deployment Lifecycle

End-to-end deployment pipeline from source ingestion and discovery through Redis queueing, streaming Docker builds, readiness gating, release promotion, and rollback safety.

```mermaid
flowchart TD
    Source["1. Source Ingestion (local_directory, local_agent, local_upload, github, github_public)"]
    Discover["2. Discovery & Plan (internal/discovery: Compose/Runtime -> Kahn DAG -> POST /api/discovery/plan)"]
    Review["3. User Review & Pinning (Immutable commit SHA or content fingerprint fp_...)"]
    Enqueue["4. Enqueue Release/ServiceDeployment (Redis LPUSH + PG status=QUEUED)"]
    Worker["5. Worker Dequeue (BRPOP + Cryptographic Lease Token + Heartbeat Cancel Check)"]
    Build["6. Build Image (io.Pipe TAR stream + .dockerignore prune + SharedBuildCoordinator)"]
    Create["7. Create Container (CapDrop ALL, allowlist, resource limits, PortManager 10000-60000)"]
    Attach["8. Staging Attachment (forgelab-app-candidate-<deployID> on forgelab-ingress-net)"]
    Health{"9. Health Check Gate (auto / http 2xx-3xx / tcp / docker / none)"}
    Promote["10a. Promote Release (Attach public alias, update current_deployment_id, prune prior container)"]
    KeepPrev["10b. Preserve Previous Healthy Release (Mark FAILED, keep projects.current_deployment_id untouched)"]
    Monitor["11. Continuous Monitor (CheckContinuousRuntimeHealth: self-heal restarts or cooldown auto-rollback)"]

    Source --> Discover --> Review --> Enqueue --> Worker --> Build --> Create --> Attach --> Health
    Health -->|Pass| Promote --> Monitor
    Health -->|Fail| KeepPrev
    Monitor -->|Sustained Unhealthy / Crash Loop| Rollback["Create New Rollback Deployment from Known-Good Image"]
    Rollback --> Create
```

---

## 5. Multi-Service Deployment

How Compose and multi-service repositories are analyzed into deterministic DAG tiers, wired with internal peer URLs, and orchestrated concurrently per tier.

```mermaid
flowchart TB
    Repo["Repository / Compose Manifest (compose.yaml, docker-compose.yml, or multi-dir)"]
    DAG["ValidateAndBuildDAG (Kahn's Algorithm + Cycle Detection)"]
    Preflight["ValidateDeploymentPreflight (Verify shared Docker network for depends_on)"]
    Resolver["Inter-Service Connection Resolver (Percent-encoded URLs, <SERVICE>_URL, DATABASE_URL, REDIS_URL)"]

    subgraph Tier1["DAG Tier 1 (Parallel Semaphore Execution)"]
        DB["postgres (infra image pull, internal net only)"]
        Cache["redis (infra image pull, internal net only)"]
    end

    Gate1{"Wait: service_healthy / service_started"}

    subgraph Tier2["DAG Tier 2 (Parallel Semaphore Execution)"]
        API["backend (build/start, receives DATABASE_URL & REDIS_URL)"]
    end

    Gate2{"Wait: service_healthy"}

    subgraph Tier3["DAG Tier 3"]
        Web["frontend (build-args NEXT_PUBLIC_*, same-origin /api, forgelab-ingress-net)"]
    end

    ReleaseDone["Release Promoted (Each service retains independent logs, status & rollback)"]

    Repo --> DAG --> Preflight --> Resolver --> Tier1 --> Gate1 --> Tier2 --> Gate2 --> Tier3 --> ReleaseDone
```

---

## 6. Authentication & Session Architecture

Registration, password and OAuth 2.0 flows, HttpOnly cookie issuance, atomic refresh token rotation, and server-side ownership checks.

```mermaid
sequenceDiagram
    autonumber
    actor User
    participant Next as Next.js Frontend & /api Proxy
    participant API as Go AuthHandler & UserService
    participant Redis as Redis (OAuth State)
    participant PG as PostgreSQL (users, auth_identities, refresh_tokens)

    alt Password Registration / Login
        User->>Next: Submit email + password
        Next->>API: POST /api/auth/register or /api/auth/login
        API->>PG: Verify bcrypt hash / create user
    else Google / GitHub OAuth 2.0
        User->>Next: Click OAuth Sign-In
        Next->>API: GET /api/auth/{provider}
        API->>Redis: Store CSRF state token
        API-->>User: Redirect to Provider OAuth
        User->>Next: OAuth callback (?code=...&state=...)
        Next->>API: GET /api/auth/{provider}/callback
        API->>Redis: Validate & consume CSRF state
        API->>PG: Link/create user via auth_identities
    end

    API->>PG: Store hashed refresh token (14d default)
    API-->>Next: Set-Cookie: forgelab_access_token (48h, HttpOnly) + forgelab_refresh_token (HttpOnly)
    Next-->>User: Authenticated session (no JWT in localStorage)

    Note over Next,API: Token Refresh & Cross-Tab Coordination
    Next->>API: POST /api/auth/refresh (Web Locks / BroadcastChannel mutex)
    API->>PG: Single-TX atomic rotation & replay detection
    API-->>Next: Rotate HttpOnly cookies
```

---

## 7. Real-Time Communication

Single-use ticket WebSocket authentication, Redis Pub/Sub event fan-out, Docker log demultiplexing with secret redaction, and bounded frontend replay.

```mermaid
sequenceDiagram
    autonumber
    participant UI as Next.js TerminalViewer (useDeploymentWS)
    participant NextAPI as Next.js /api/ws/ticket Proxy
    participant GoAPI as Go Control Plane
    participant Hub as WebSocket Hub (internal/websocket)
    participant Redis as Redis Pub/Sub
    participant Docker as Docker Container Log Collector

    UI->>NextAPI: POST /api/ws/ticket (HttpOnly cookie)
    NextAPI->>GoAPI: Forward request + TrustedProxy IP
    GoAPI->>Hub: Issue 60s single-use UUID ticket
    Hub-->>UI: { ticket }

    UI->>Hub: WS Upgrade GET /api/ws?ticket=<uuid> (Origin checked; ?token= rejected)
    UI->>Hub: Subscribe { channel: "deployment:<id>" | "service-deployment:<id>", last_sequence }
    Hub->>GoAPI: Verify project ownership (owner_id)
    Hub-->>UI: Replay missed logs from PostgreSQL (sequence > last_sequence)

    loop Container Output
        Docker->>GoAPI: DemuxDockerStream (32KB chunks, 64KB max line, secret redactor)
        GoAPI->>Redis: PUBLISH forgelab:pubsub:deployment:<id>
        Redis-->>Hub: Deliver event to subscribed sockets
        Hub-->>UI: Stream log/status frame (UI capped at 2,000 entries)
    end
```

---

## 8. Public Sharing & Custom Domains

Two external exposure paths: (A) verified custom domains with Caddy automatic HTTPS and optional `TrafficRouter` blue-green cutover, and (B) outbound public preview sharing via Cloudflare Quick Tunnels or the self-hosted Yamux Public Gateway.

```mermaid
flowchart LR
    Visitor["Internet Visitor (HTTPS :443)"]

    subgraph CustomDomains["Path A: Verified Custom Domains"]
        DNS["DNS TXT Check (_forgelab-verify.<domain>)"]
        DomainSvc["DomainService"]
        Caddy["Caddy 2 (:80 / :443, Admin :2019)"]
        TrafficRouter["TrafficRouter (/proxy/services/{id} blue/green)"]
    end

    subgraph PublicSharing["Path B: Outbound Public Preview Sharing"]
        CFEdge["Cloudflare Edge (*.trycloudflare.com)"]
        Cloudflared["cloudflared Child Process"]
        Gateway["Public Gateway (cmd/gateway :443 / :8443 Yamux)"]
        TunnelMgr["TunnelManager + LocalRouter (127.0.0.1:0)"]
    end

    App["Deployed Service Container (forgelab-ingress-net / HostPort 10000-60000)"]

    DomainSvc -->|1. Verify TXT| DNS
    DomainSvc -->|2. Provision Route| Caddy
    Visitor -->|HTTPS| Caddy
    Caddy -->|Standard Mode| App
    Caddy -->|Blue-Green Mode| TrafficRouter --> App

    Visitor -->|HTTPS| CFEdge --> Cloudflared --> TunnelMgr
    Visitor -->|HTTPS| Gateway <-->|Outbound Yamux TLS| TunnelMgr
    TunnelMgr -->|Longest-Prefix Route + Port Shielding| App
```

---

## 9. Security Boundaries

Trust boundaries across the public marketing showcase, Next.js proxy boundary, Go control plane, secret storage, host path validation, and hardened container runtime.

```mermaid
flowchart TB
    subgraph PublicWeb["Public Marketing Mode (NEXT_PUBLIC_APP_MODE=marketing)"]
        MarketingUI["Static/Marketing UI Only (Zero backend, zero DB, /api/* returns 503)"]
    end

    subgraph ProxyBoundary["Network & Proxy Boundary"]
        Client["Untrusted Client"]
        NextProxy["Next.js /api Proxy + SecurityHeaders (CSP, X-Frame-Options: DENY)"]
        TrustedProxy["TrustedProxyRealIP + RateLimiter + Auth/Guest Isolation"]
    end

    subgraph ControlIsolation["Control-Plane Isolation"]
        GoServer["Go Control Plane (forgelab UID/GID 10001, no-new-privileges)"]
        Crypto["AES-256-GCM Secret & OAuth Token Encryption + Log Redactor"]
        PathVal["PathValidator (Allowed roots, NTFS/8.3/symlink canonicalization, TAR escape guard)"]
        Quota["Per-Owner Storage & Build Concurrency Quotas"]
    end

    subgraph TenantBoundary["Tenant Container Sandbox"]
        AppContainer["User Container (CapDrop: ALL, allowlist: CHOWN/SETGID/SETUID, no-new-privileges)"]
        Blocked["Blocked: /var/run/docker.sock, host network, container: net, privileged, :8080/:4142/:5432/:6379"]
        TenantNet["forgelab-net-<project> & forgelab-ingress-net (Control plane excluded)"]
    end

    Client --> NextProxy --> TrustedProxy --> GoServer
    GoServer --> Crypto
    GoServer --> PathVal
    GoServer --> Quota
    GoServer -->|Docker SDK| AppContainer
    AppContainer --- TenantNet
    AppContainer -.->|Rejected Fail-Closed| Blocked
```

---

## 10. Deployment Infrastructure (Docker Compose)

Service topology, startup dependency ordering, persistent volumes, and Docker networks defined in `docker-compose.yml`.

```mermaid
flowchart TB
    subgraph ComposeStack["docker-compose.yml Services"]
        PG["postgres (postgres:16-alpine, 127.0.0.1:5432)"]
        Redis["redis (redis:7-alpine, 127.0.0.1:6379)"]
        Migrate["migrate (forgelab-migrate up, restart: no)"]
        Backend["backend (forgelab-server, 127.0.0.1:8080)"]
        Frontend["frontend (Next.js 16.4.6, 127.0.0.1:3000)"]
        Caddy["caddy (caddy:2-alpine, :80 / :443, Admin :2019)"]
    end

    subgraph Volumes["Persistent Volumes & Host Mounts"]
        VPG[("forgelab_pgdata")]
        VRedis[("forgelab_redisdata")]
        VBuilds[("forgelab_builds")]
        VSources[("forgelab_sources")]
        VCaddyData[("forgelab_caddy_data")]
        VCaddyCfg[("forgelab_caddy_config")]
        HostSock["/var/run/docker.sock"]
        HostSrc["FORGELAB_HOST_SOURCE_ROOT -> /host-projects:ro"]
    end

    subgraph Networks["Compose Networks"]
        NetDefault["default"]
        NetIngress["ingress (forgelab-ingress-net)"]
    end

    PG -->|service_healthy| Migrate
    PG -->|service_healthy| Backend
    Redis -->|service_healthy| Backend
    Migrate -->|service_completed_successfully| Backend
    Backend -->|service_healthy| Frontend

    PG --- VPG
    Redis --- VRedis
    Backend --- VBuilds
    Backend --- VSources
    Backend --- HostSock
    Backend --- HostSrc
    Caddy --- VCaddyData
    Caddy --- VCaddyCfg

    Backend --- NetDefault
    Backend --- NetIngress
    Caddy --- NetDefault
    Caddy --- NetIngress
```
