# ForgeLAB — Self-Hosted Application Deployment Platform

**A local-first, Docker-native application deployment platform built with a Go control plane, PostgreSQL 16, Redis 7, and Next.js 16.**

ForgeLAB gives developers a single self-hosted control plane to build, deploy, monitor, expose, and roll back containerized applications on their own computer or server—without cloud lock-in, manual reverse-proxy wiring, or browser archive uploads.

> **Engineering Diagrams:** See [docs/16-architecture-diagrams.md](docs/16-architecture-diagrams.md) for Mermaid diagrams covering system topology, Go packages, PostgreSQL schema, deployment lifecycle, multi-service DAG orchestration, authentication, WebSockets, public sharing, security boundaries, and Docker Compose infrastructure.

---

## Why ForgeLAB Exists

Deploying multi-service applications on personal hardware or a self-managed VPS typically means stitching together ad-hoc `docker build` scripts, manual port allocation, `.env` files, reverse-proxy rules, and tailing logs across terminals. ForgeLAB unifies that entire lifecycle into one control plane:

- **Zero-upload local deployments:** Validate and stream local host directories directly to Docker Engine (`io.Pipe()` + `.dockerignore` pruning) or pick folders natively via the loopback Local Agent (`127.0.0.1:4142`).
- **Deterministic multi-service orchestration:** Parse `compose.yaml` / `docker-compose.yml` or multi-service directories into Kahn DAG execution tiers with readiness gates and automatic peer connection string resolution.
- **Health-gated releases & rollback safety:** Failed builds or unhealthy candidates never terminate or replace the currently running deployment (`projects.current_deployment_id` advances only after readiness checks pass).
- **Private by default:** Runs 100% on infrastructure you own, with AES-256-GCM secret encryption, secret-redacted logs, and strict container sandboxing.

---

## Core Features & Technical Capabilities

- **Unified Source Ingestion:**
  - **Direct Local Directory (`local_directory`):** Zero-upload filesystem validation (`PathValidator` with Windows NTFS junction / 8.3 short-path / `\??\` and POSIX symlink canonicalization) and streaming `io.Pipe()` build contexts.
  - **Local Agent CLI (`cmd/agent`, `local_agent`):** Loopback `127.0.0.1:4142` host daemon with interactive desktop folder picker (`start-agent.ps1` / `start-agent.sh`), Session 0 guard, and scrubbed unauthenticated status.
  - **Archive Upload Fallback (`local_upload`):** Streaming multipart `.zip` / `.tar.gz` / `.tgz` uploads up to 100 MB with `0700`/`0600` workspace isolation.
  - **GitHub Integration (`github` / `github_public`):** GitHub App (short-lived installation tokens), GitHub OAuth, fine-grained PAT, or unauthenticated public repo import—pinned to 40-char commit SHAs, restart-recoverable (`RecoverInterruptedImports`), with HMAC-SHA256 push-to-deploy webhooks (`POST /api/webhooks/github`).
- **Multi-Service DAG & Docker SDK:**
  - Authoritative discovery engine (`internal/discovery`) supporting `compose.yaml` / `docker-compose.yml` and heuristic runtime detection (Go, Node.js/Next.js, Python, Java, Rust, PHP, static nginx).
  - Dynamic host port allocation (`10000–60000`) with conflict retries and isolated tenant/ingress Docker networks (`forgelab-net-<project>`, `forgelab-ingress-net`).
- **Health Gating, Blue-Green Cutover & Self-Healing:**
  - Deployment-time readiness strategies (`auto`, `http`, `tcp`, `docker`, `none`) with candidate alias isolation (`forgelab-app-candidate-<deployID>`).
  - Per-service `standard` or opt-in `blue_green` mode via `TrafficRouter` (`/proxy/services/{serviceId}`).
  - Continuous background health monitoring (`CheckContinuousRuntimeHealth`) with bounded self-heal restarts, crash-loop/OOM detection, and cooldown-guarded automatic rollback.
- **Observability, Volumes & Audit Trail:**
  - Live WebSocket log streaming (`gorilla/websocket` + Redis Pub/Sub) with single-use 60s tickets (`POST /api/ws/ticket`), sequence replay, and `All` / `Deployment` / `Production` filters.
  - TTL-cached runtime container metrics (`GET /api/projects/{id}/metrics`), PostgreSQL historical telemetry (`service_metrics_samples`), operational diagnostics (`/api/diagnostics`), and secret-redacted `audit_logs`.
  - Project-scoped persistent Docker volume inspection, disk usage telemetry, and `.tar.gz` backup/restore (`409 Conflict` mount guard).
- **Custom Domains & Secure Public Sharing:**
  - Bundled `caddy:2-alpine` reverse proxy (`infra/caddy/Caddyfile`, Admin API `:2019`) with DNS TXT ownership verification (`_forgelab-verify.<domain>`) and truthful `https_active` / `proxy_unconfigured` reporting.
  - Outbound public preview sharing without port forwarding via **Cloudflare Quick Tunnels** (`trycloudflare.com`, default) or the standalone **Public Gateway** (`cmd/gateway`, Yamux over TLS `:8443`).

---

## Technology Stack & Architecture Overview

| Layer | Technology | Purpose |
| :--- | :--- | :--- |
| **Control Plane** | Go 1.26 (`chi/v5`, `gorilla/websocket`) | REST API, WebSocket Hub, embedded Redis queue worker, health/metrics loops |
| **Database** | PostgreSQL 16 (`pgx/v5`, `golang-migrate`) | Users, OAuth identities, projects, services, deployments, secrets, logs, domains, audit trail (migrations `000001`–`000027`) |
| **Queue & Pub/Sub** | Redis 7 (`go-redis/v9`) | `LPUSH`/`BRPOP` work queue with cryptographic lease tokens, Lua recovery, OAuth state, rate limiting, log Pub/Sub |
| **Container Engine** | Docker Engine SDK (`moby/moby/client`) | Streaming builds, container sandboxing, network isolation, volume backup/restore, runtime stats |
| **Reverse Proxy** | Caddy 2 (`caddy:2-alpine`) | Custom-domain HTTPS/ACME termination and Admin API route synchronization |
| **Frontend** | Next.js 16.4.6 + React 19 + TypeScript + Tailwind CSS | App Router UI, same-origin `/api/[[...path]]` proxy, hardened CSP (`next.config.ts`) |
| **Auxiliary Binaries** | `cmd/agent`, `cmd/gateway`, `cmd/migrate` | Local desktop folder picker/streamer, standalone Yamux public gateway, SQL migration CLI |

---

## Deployment Modes: Marketing-Only vs. Full Self-Hosted

ForgeLAB's frontend (`frontend/src/lib/config/deployment-mode.ts`) enforces an explicit separation between two modes controlled by `NEXT_PUBLIC_APP_MODE`:

| Aspect | `marketing` Mode (`NEXT_PUBLIC_APP_MODE=marketing`) | `full` Mode (`NEXT_PUBLIC_APP_MODE=full`, default) |
| :--- | :--- | :--- |
| **Purpose** | Public showcase website & documentation entry point | Full self-hosted deployment console & control plane |
| **Backend / Docker** | None. `/api/*` returns `503 MARKETING_MODE_ONLY`; WebSockets disabled | Full Go backend (`:8080`), PostgreSQL, Redis, Docker Engine, Local Agent |
| **Auth / Dashboard** | `/dashboard`, `/projects`, `/login`, `/register` render a static self-hosting notice | Full authentication, OAuth, guest mode (if enabled), and operational console |
| **Search Indexing** | Public `/` is indexable (`index, follow`); `/robots.txt` allows `/` and disallows private paths; `/sitemap.xml` emits `/` when `NEXT_PUBLIC_SITE_URL` is set | Entire instance is excluded from search engines (`noindex, nofollow, nocache` + `Disallow: /` in `/robots.txt`; empty `/sitemap.xml`) |

---

## Prerequisites

- **[Docker Desktop](https://www.docker.com/products/docker-desktop/) / Docker Engine 24+ & Compose v2+** (required for all container builds and backing services)
- **[Go 1.26+](https://go.dev/dl/)** (required for host-run backend in Workflow A, running migrations, or building `cmd/agent` / `cmd/gateway`)
- **[Node.js 20+](https://nodejs.org/)** (required for running the Next.js 16 frontend locally in Workflow A)
- **`cloudflared`** *(optional)* — required only if using Cloudflare Quick Tunnels for domainless public preview sharing

---

## Local Installation & Startup

Choose between **Workflow A** (host-run Go backend + Next.js, recommended when deploying arbitrary local directories) and **Workflow B** (full 6-service Docker Compose stack). See [docs/11-development-environment.md](docs/11-development-environment.md) for full details.

### Workflow A: Host-Run Backend + Next.js (Recommended for Local Repos)

```bash
# 1. Clone and configure environment
git clone https://github.com/Estifanos58/ForgeLAB.git
cd ForgeLAB
cp .env.example .env

# 2. Start PostgreSQL and Redis
docker compose up -d postgres redis

# 3. Apply database migrations and start the Go control plane (:8080)
cd backend
go run cmd/migrate/main.go up
go run cmd/server/main.go
```

In a second terminal, start the Next.js console (`:3000`):

```bash
cd frontend
npm install
npm run dev
```

Open [http://localhost:3000](http://localhost:3000), register an account, and create a project pointing to a local directory or GitHub repository.

### Workflow B: Full Docker Compose Stack (6 Services)

```bash
cp .env.example .env
docker compose up --build
```

This boots `postgres`, `redis`, `migrate` (runs `forgelab-migrate up` and exits), `backend` (`127.0.0.1:8080`), `frontend` (`127.0.0.1:3000`), and `caddy` (`:80` / `:443`).

- Set `FORGELAB_HOST_SOURCE_ROOT` in `.env` (e.g., `C:\Users\you\Projects` or `/home/you/projects`) to mount host projects read-only into `/host-projects`.
- To run migrations manually in Compose: `docker compose run --rm migrate up`.

---

## Environment Configuration

Copy `.env.example` to `.env`. Key variables include:

| Variable | Default (`.env.example`) | Description |
| :--- | :--- | :--- |
| `APP_ENV` | `development` | `development`, `staging`, or `production` (non-dev enforces strong secrets, non-default DB passwords, `COOKIE_SECURE`, and `FORGELAB_ALLOWED_SOURCE_ROOTS`) |
| `DATABASE_URL` | `postgres://forgelab:...@localhost:5432/forgelab?sslmode=disable` | PostgreSQL 16 connection string |
| `REDIS_URL` | `redis://localhost:6379/0` | Redis 7 connection string |
| `JWT_SECRET` | dev placeholder | JWT signing secret (must be replaced in production) |
| `FORGELAB_ENCRYPTION_KEY` | dev base64 key | 32-byte base64 AES-256-GCM key for secrets and OAuth tokens |
| `NEXT_PUBLIC_APP_MODE` | `full` | `full` (self-hosted app) or `marketing` (public website only) |
| `NEXT_PUBLIC_SITE_URL` | *(empty)* | Canonical public origin for marketing mode (`sitemap.xml`, `robots.txt`, `metadataBase`) |
| `FORGELAB_ALLOW_GUEST_MODE` | `false` | Enables isolated guest sessions when explicitly set to `true` |
| `FORGELAB_ALLOWED_SOURCE_ROOTS` | *(empty)* | Comma-separated host paths permitted for `local_directory` imports |
| `FORGELAB_SHARING_PROVIDER` | `cloudflare` | `cloudflare` (Quick Tunnels) or `gateway` (self-hosted `cmd/gateway`) |
| `CADDY_ADMIN_URL` | `http://caddy:2019` *(Compose)* | Caddy Admin API URL for verified custom-domain provisioning |

---

## Authentication, GitHub Integration & Local Agent

- **Authentication:** Supports email/password (`bcrypt`), Google OAuth 2.0, and GitHub OAuth 2.0 (`auth_identities`). Sessions use `HttpOnly` cookies (`forgelab_access_token` 48h default, `forgelab_refresh_token` 14d default) with single-transaction atomic refresh rotation and cross-tab Web Locks coordination. Guest mode is disabled by default in `.env.example` and production.
- **GitHub Integration:** Configure a **GitHub App** (`GITHUB_APP_ID`, `GITHUB_APP_PRIVATE_KEY_PATH`/`GITHUB_APP_PRIVATE_KEY`, `GITHUB_APP_SLUG`) for short-lived installation tokens, or **GitHub OAuth** (`GITHUB_CLIENT_ID`, `GITHUB_CLIENT_SECRET`). Supports push-to-deploy webhooks at `POST /api/webhooks/github` with HMAC-SHA256 verification and `X-GitHub-Delivery` deduplication. See [docs/15-github-integration.md](docs/15-github-integration.md).
- **Local Agent (`cmd/agent`):** Run `.\start-agent.ps1` (Windows interactive desktop session) or `./start-agent.sh` (Linux/macOS) to bind `http://127.0.0.1:4142`. Provides a native OS folder picker and streams local build contexts without mounting entire drives into Docker.

---

## Deployment Lifecycle, Monitoring, Custom Domains & Rollback

1. **Lifecycle:** `QUEUED` → `CLONING` → `BUILDING` → `STARTING` → `HEALTH_CHECKING` → `RUNNING` / `FAILED`.
2. **Monitoring & Diagnostics:** Live runtime stats (`GET /api/projects/{id}/metrics`), historical samples (`GET /api/projects/{id}/metrics/history`), system/project diagnostics (`GET /api/diagnostics`), and redacted `audit_logs`.
3. **Custom Domains:** Add a domain, verify ownership via DNS TXT (`_forgelab-verify.<domain>`), and sync routes to Caddy (`POST /api/projects/{id}/domains/{domainId}/verify`). Status reports `https_active: true` only after confirmed Caddy provisioning (`proxy_unconfigured` otherwise).
4. **Public Preview Sharing:** Expose running apps via Cloudflare Quick Tunnels (`trycloudflare.com`) or a self-hosted Yamux Public Gateway (`cmd/gateway`).
5. **Rollback & Self-Healing:** Failed releases never replace active healthy containers. Manual rollbacks create a new deployment from the prior known-good image; `CheckContinuousRuntimeHealth` handles bounded self-heal restarts and cooldown-guarded auto-rollback.

---

## Security Architecture & Important Limitations

- **Container Sandboxing:** Application containers run with `no-new-privileges:true`, `CapDrop: ["ALL"]`, a fail-closed capability allowlist (`CHOWN`, `SETGID`, `SETUID` only), enforced CPU/RAM/PID limits, and strict rejection of `/var/run/docker.sock` mounts, `host` networking, and `container:` namespace sharing.
- **Network & Secret Isolation:** Control-plane containers (`backend`, `postgres`, `redis`) never join tenant Docker networks. Secrets and OAuth tokens are encrypted at rest with AES-256-GCM and redacted from logs and diagnostics.
- **Important Limitations:**
  - Single-node architecture only (multi-node/Kubernetes orchestration is out of scope).
  - The backend requires Docker socket access to build and manage containers (see [SECURITY.md](SECURITY.md) for trust-boundary details).
  - `ephemeral_storage_mb` disk quotas are explicitly rejected as unsupported without host filesystem quota drivers.
  - Automated test suites validate isolated logic; physical manual verification per [docs/12-manual-verification.md](docs/12-manual-verification.md) remains the authoritative verification gate (`NOT RECORDED` until executed by the project owner).

---

## Verification & Automated Tests

```bash
# Backend static checks & unit tests (skipping live Docker daemon tests)
cd backend
go vet ./...
SKIP_DOCKER_LIVE_TEST=1 go test -race -timeout 300s ./...

# Frontend lint, unit/SEO tests & production build
cd frontend
npm run lint
npm test
npm run build
```

---

## Documentation Index

| Document | Description |
| :--- | :--- |
| [docs/00-current-state.md](docs/00-current-state.md) | Implementation audit baseline and capability matrix |
| [docs/01-product-vision.md](docs/01-product-vision.md) | Product scope, principles, and non-goals |
| [docs/02-functional-requirements.md](docs/02-functional-requirements.md) | Implemented vs. future functional requirements |
| [docs/03-technology-decisions.md](docs/03-technology-decisions.md) | Tech stack rationale and rejected alternatives |
| [docs/04-architecture-decisions.md](docs/04-architecture-decisions.md) | Core architecture, state machine, and data models |
| [docs/05-security-trust-boundaries.md](docs/05-security-trust-boundaries.md) | Security model, Docker socket trust, CSP, and secrets |
| [docs/06-websocket-contract.md](docs/06-websocket-contract.md) | Realtime WebSocket specification & single-use tickets |
| [docs/07-implementation-roadmap.md](docs/07-implementation-roadmap.md) | Implementation roadmap & verification tracking |
| [docs/08-open-questions-future.md](docs/08-open-questions-future.md) | Resolved platform architecture & deferred scope |
| [docs/09-api-contract.md](docs/09-api-contract.md) | Complete REST & WebSocket API contract |
| [docs/10-frontend-architecture.md](docs/10-frontend-architecture.md) | Next.js UI structure, deployment modes, and state architecture |
| [docs/11-development-environment.md](docs/11-development-environment.md) | Development setup, ports, environment variables, and troubleshooting |
| [docs/12-manual-verification.md](docs/12-manual-verification.md) | Authoritative physical test procedures |
| [docs/13-decisions.md](docs/13-decisions.md) | Architecture Decision Records (`DEC-001`–`DEC-017`) |
| [docs/14-known-limitations.md](docs/14-known-limitations.md) | Identified limitations, investigation items, and backlog |
| [docs/15-github-integration.md](docs/15-github-integration.md) | GitHub App, OAuth, recoverable imports & push-to-deploy design |
| [docs/16-architecture-diagrams.md](docs/16-architecture-diagrams.md) | 10 Mermaid diagrams (system, backend, DB, lifecycle, auth, security, Compose) |

---

## Security, Contributing & License

- **Security Policy:** [SECURITY.md](SECURITY.md)
- **Contributing Guidelines:** [CONTRIBUTING.md](CONTRIBUTING.md)
- **License:** [LICENSE](LICENSE) — All rights reserved by Estifanos Kebe (@Estifanos58) pending formal open-source release.
