# ForgeLAB — Frontend Architecture & UI Specification

**Status:** Current Implementation Documentation  
**Framework:** Next.js 16.4.6 (App Router) + React 19 + TypeScript  
**Styling:** Tailwind CSS + Lucide Icons (Dark Mode theme)  
**Location:** `frontend/`  

---

## Related Documents

- [INSTRUCTION.md](../INSTRUCTION.md) — Operational memory & architectural constraints
- [docs/00-current-state.md](00-current-state.md) — Current state snapshot & matrix
- [docs/06-websocket-contract.md](06-websocket-contract.md) — WebSocket message formats & isolation
- [docs/09-api-contract.md](09-api-contract.md) — Backend REST and WebSocket contracts
- [docs/11-development-environment.md](11-development-environment.md) — Docker container networking & environment variables
- [docs/12-manual-verification.md](12-manual-verification.md) — Verification procedures for frontend pages
- [docs/13-decisions.md](13-decisions.md) — Architecture Decision Records (including DEC-010)

---

## 1. Architecture Overview & Design Goals

The ForgeLAB frontend was rebuilt from the ground up on **Next.js 16.4.6** using the App Router, React 19, Tailwind CSS, and the Next.js 16 `proxy.ts` convention (which replaces the legacy `middleware.ts`). It supports two deployment modes via `NEXT_PUBLIC_APP_MODE` (`frontend/src/lib/config/deployment-mode.ts`): `full` (self-hosted console, `noindex, nofollow`) and `marketing` (public website only, indexable root with `robots.ts` and `sitemap.ts` gated by `NEXT_PUBLIC_SITE_URL`).

The frontend serves two primary purposes:
1. **Developer SaaS Landing Page:** A polished, production-grade landing page (`/`) showcasing ForgeLAB's architecture, Docker build engine, real-time WebSocket log streaming, health-check gating, and rollback capabilities.
2. **Operational Console:** An authenticated dashboard (`/dashboard`) and project console (`/projects/[id]`) providing complete application lifecycle management, secret configuration, deployment history, and live terminal streaming.

```text
┌────────────────────────────────────────────────────────────────────────┐
│                   Next.js 16.4.6 (App Router)                          │
│                                                                        │
│   ┌────────────────────────────────────────────────────────────────┐   │
│   │               proxy.ts (Route Protection & Session Check)      │   │
│   └────────────────────────────────────────────────────────────────┘   │
│                                │                                       │
│          ┌─────────────────────┼─────────────────────┐                 │
│          ▼                     ▼                     ▼                 │
│   ┌───────────────┐   ┌─────────────────┐   ┌─────────────────┐        │
│   │  (marketing)  │   │     (auth)      │   │      (app)      │        │
│   │       /       │   │ /login /register│   │/dashboard       │        │
│   │  Landing Page │   │ (Google, GitHub,│   │/projects/:id    │        │
│   │               │   │  Password)      │   │                 │        │
│   └───────────────┘   └─────────────────┘   └────────┬────────┘        │
│                                                      │                 │
│                                      ┌───────────────┴────────┐        │
│                                      ▼                        ▼        │
│                              ┌───────────────┐        ┌─────────────┐  │
│                              │  api/client   │        │useDeployment│  │
│                              │ (Credentials: │        │     WS      │  │
│                              │   'include')  │        │ (WebSocket) │  │
│                              └───────┬───────┘        └──────┬──────┘  │
└──────────────────────────────────────┼───────────────────────┼─────────┘
                                       │ /api/* (Proxied)      │ WS (Host)
                                       ▼                       ▼
                        ┌──────────────────────────────────────────────┐
                        │          ForgeLAB Go Backend (8080)          │
                        │       (Auth, API, Workers, WebSocket)        │
                        └──────────────────────────────────────────────┘
```

---

## 2. Directory & Page Structure

```text
frontend/
├── src/
│   ├── app/
│   │   ├── (marketing)/
│   │   │   └── page.tsx              # Developer SaaS landing page
│   │   ├── (auth)/
│   │   │   ├── login/
│   │   │   │   └── page.tsx          # Login page (Google, GitHub, password)
│   │   │   └── register/
│   │   │       └── page.tsx          # Registration page
│   │   ├── (app)/
│   │   │   ├── dashboard/
│   │   │   │   └── page.tsx          # Authenticated project dashboard
│   │   │   └── projects/[id]/
│   │   │       └── page.tsx          # Operational project & deployment console
│   │   ├── api/[[...path]]/
│   │   │   └── route.ts              # Same-origin Next.js API reverse proxy to Go backend
│   │   ├── globals.css               # Design tokens, typography & base styling
│   │   └── layout.tsx                # Root layout with AuthProvider & metadata
│   ├── components/
│   │   ├── ui/                       # Button, Badge, Card, Input, Modal, Alert, Spinner
│   │   ├── layout/                   # Navbar, AppHeader, Footer
│   │   ├── auth/                     # LoginForm, RegisterForm, OAuthButtons
│   │   ├── marketing/                # Hero, Workflow, Features, Architecture, CTA
│   │   └── dashboard/                # ProjectStats, ProjectCard, CreateProjectModal & source sub-components
│   ├── features/
│   │   ├── auth/                     # AuthContext, useAuth hook (session state)
│   │   ├── deployments/              # LifecycleControls, TerminalViewer, History, EnvManager
│   │   └── projects/                 # DomainsPanel, VolumesPanel, RuntimeMetricsPanel, TopologySection, ShareModal
│   ├── lib/
│   │   ├── api/                      # Modular domain API clients (base, auth, projects, services, env, integrations, sources, agent, discovery, observability, client facade)
│   │   ├── auth/                     # Centralized SessionManager (cross-tab Web Locks, BroadcastChannel, upload preflight)
│   │   └── websocket/                # Scoped WebSocket streaming hook (use-deployment-ws)
│   └── proxy.ts                      # Next.js 16 proxy convention for route protection
├── next.config.ts                    # Security headers & tightened Content Security Policy (CSP)
├── tailwind.config.ts                # Tailwind design system configuration
├── eslint.config.mjs                 # Flat ESLint 9 configuration with @next/eslint-plugin-next
├── Dockerfile                        # Multi-stage production build (Node 22 Alpine)
├── package.json
└── tsconfig.json
```

---

## 3. Backend-Owned Authentication & Centralized Session Management

### No Client-Side Token Storage
- Neither access tokens nor refresh tokens are stored in `localStorage`, `sessionStorage`, cookies readable by JavaScript, or client-side URL parameters.
- All tokens are issued by the Go backend as **HttpOnly, SameSite, Secure (configurable)** cookies:
  - `forgelab_access_token` (48-hour default expiry, > 1 day)
  - `forgelab_refresh_token` (dynamically derived from `JWT_REFRESH_TOKEN_EXPIRY`)
- Every API call from the browser sends `credentials: 'include'`. The browser automatically attaches cookies to all requests proxied to the backend.

### Centralized Session Management & Cross-Tab Synchronization
ForgeLAB provides a unified `SessionManager` (`frontend/src/lib/auth/session-manager.ts`) shared across the API client, WebSocket ticket requests, and upload flows:
1. **Web Locks Coordination:** Refreshes acquire `navigator.locks.request('forgelab_auth_refresh_lock', ...)` to serialize refresh attempts across browser tabs.
2. **Recheck on Lock Acquisition:** Peer tabs waiting on the lock re-verify session validity immediately upon acquiring the lock, eliminating duplicate `/api/auth/refresh` calls that rotate and invalidate valid refresh tokens.
3. **Single-Flight Coalescing:** Multiple concurrent requests within the same browser tab share an in-flight refresh promise.
4. **BroadcastChannel Synchronization:** Refreshed tabs notify peer tabs via `BroadcastChannel('forgelab_session_channel')` to reset retry state.
5. **Upload Preflight Check:** Large uploads pre-validate session freshness via `SessionManager.preflightUploadSession()` before initiating multipart streaming; failed transfers are not automatically retried midway.
6. **WebSocket Ticket Recovery:** When WebSocket connections receive authentication or ticket errors, `fetchTicketWithSession()` refreshes the session, fetches a new ticket, and reconnects with `last_sequence` log replay. Genuine resource denial errors are classified to prevent infinite refresh cycles.
7. **Real-Time WebSocket Session Updates:** When active WebSocket connections stream deployment logs, pongs, or status changes, `SessionManager` records active interaction, extends the prolonged 24-hour inactivity timeout, and synchronizes session updates bidirectionally via `touch_session` and `session_updated` messaging without extra HTTP overhead.

### Next.js 16 `proxy.ts` Route Protection
Next.js 16 introduces `proxy.ts` as the standard route interceptor replacing `middleware.ts`.
- `export function proxy(request: NextRequest)` intercepts navigation.
- If an unauthenticated user attempts to visit `/dashboard` or `/projects/*` without a `forgelab_access_token` or `forgelab_refresh_token` cookie, they are redirected to `/login?redirect=...`.
- If an authenticated user navigates to `/login` or `/register`, they are redirected directly to `/dashboard`.

### Multi-Provider Authentication
The UI provides unified authentication across:
1. **Google OAuth 2.0:** Server-side authorization code flow (`/api/auth/google`).
2. **GitHub OAuth:** Server-side web OAuth flow (`/api/auth/github`) requesting minimum `read:user user:email` scopes.
3. **Email / Password:** bcrypt-authenticated email and password credentials.
4. **Isolated Guest Mode:** Unauthenticated sandbox sessions preserved without token leaks or cross-tenant degradation.

---

## 4. Container Networking, Same-Origin API Proxy & Tightened CSP

When running in Docker Compose (or standalone Node):
- The browser accesses ForgeLAB at `http://localhost:3000` (or via Caddy on `:80`/`:443`).
- Same-origin `/api/*` requests are proxied by the Next.js Route Handler **`frontend/src/app/api/[[...path]]/route.ts`** (not `next.config.ts rewrites()`) to `BACKEND_INTERNAL_URL || BACKEND_URL || 'http://localhost:8080'` (`http://backend:8080` in Docker Compose):
  - Transparently preserves incoming `Cookie`, `Authorization`, query parameters, request method, and streaming bodies (`duplex: 'half'`).
  - Preserves multiple backend `Set-Cookie` headers (`response.headers.getSetCookie()`) and OAuth `Location` redirects (`redirect: 'manual'`).
  - Strips client-supplied spoofed forwarding headers (`x-forwarded-for`, `x-real-ip`, `x-forwarded-proto`, `x-forwarded-host`, `x-forwarded-port`, `forwarded`) before setting authoritative proxy headers (`extractClientIp`), ensuring browser requests never need to resolve internal Docker service DNS names such as `http://backend:8080`.
- **Security Headers & Hardened Content Security Policy (`frontend/next.config.ts`):**
  - Applied across `/:path*`:
    - `X-Content-Type-Options: nosniff`
    - `X-Frame-Options: DENY`
    - `Referrer-Policy: strict-origin-when-cross-origin`
    - `Permissions-Policy: camera=(), microphone=(), geolocation=()`
    - `Strict-Transport-Security: max-age=31536000; includeSubDomains` (conditionally emitted when `COOKIE_SECURE === 'true'` or `ENABLE_HSTS === 'true'`).
  - **Content Security Policy:** `default-src 'self'`, `script-src 'self' 'unsafe-inline'` in production (`'unsafe-eval'` included **only** when `NODE_ENV === 'development'` for React Fast Refresh), `style-src 'self' 'unsafe-inline'`, `img-src 'self' data: blob: https://avatars.githubusercontent.com https://lh3.googleusercontent.com`, `font-src 'self' data:`, `connect-src 'self' ws: wss: http://127.0.0.1:4142 http://localhost:4142` (plus configured backend/preview origins), `worker-src 'self' blob:`, `form-action 'self'`, `frame-ancestors 'none'`, `object-src 'none'`, `base-uri 'self'`.

---

## 5. State Synchronization & Realtime Pipeline

- **REST is Authoritative for History:** PostgreSQL via REST endpoints (`/api/projects`, `/api/deployments/:id/logs`, `/api/projects/:id/services/:sid/deployments/:did/logs`) is the authoritative source for project state, deployment state machine transitions, and persistent build logs.
- **WebSocket Streams Live Events with Persistent IDs:** Realtime log lines and state-change notifications stream over WebSocket channels (`service-deployment:<uuid>`, `deployment:<uuid>`, `deployment:<uuid>:service:<uuid>`, and `project:<uuid>`). Each log event contains the persisted database ID (`id`), enabling reliable client-side deduplication.
- **Service Deployment Subscriptions:** The operational console subscribes directly to the active service deployment channel (`service-deployment:<uuid>`) for per-service execution logs, or the parent deployment channel for multi-service release orchestration.
- **Immediate Deployment Selection:** When a new deployment or rollback is triggered via `LifecycleControls`, the returned deployment record is immediately set as the active deployment (`setSelectedDeployment(newDeployment)`). The WebSocket subscription switches to `service-deployment:<id>` without waiting for a later list reload.
- **Unified Log Merge Strategy:** Rather than blindly clearing logs upon REST response completion, `useDeploymentWS` safely merges historical REST logs and live WebSocket logs, deduplicating records by stable database ID and sorting chronologically. In-flight streaming logs are never erased.
- **Stable Socket Lifecycle & Explicit Connection States:** Callbacks (`onStatusChange`, `onLog`, `onError`) are preserved across renders using React refs. The WebSocket lifecycle depends only on the active channel. Connection state transitions through `connecting` → `connected` → `subscribing` → `subscribed` (or `reconnecting` / `offline`).
- **Resilient Reconnection:** Sockets automatically reconnect with exponential backoff (1s, 2s, 4s, 8s, 16s, max 30s) upon unexpected disconnection, re-subscribing to the active deployment channel.
- **Event-Driven Refresh:** When a `status_change` frame arrives via WebSocket, the console automatically re-syncs service status, container IDs, host ports, and deployment history via REST.

### Local Agent Import Architecture
- **Agent Discovery:** The frontend modal (`LocalAgentModal.tsx`) checks whether the ForgeLAB agent is active on `http://127.0.0.1:4142/api/agent/status`.
- **Directory Picker & Session:** Triggers the native OS folder picker via the agent daemon, receiving a session ID and cryptographic session token.
- **Secure Registration:** Registers the session with the central backend via `POST /api/sources/agent/register`.
- **Token Security:** The backend encrypts the token using AES-256-GCM and stores it in `sources.encrypted_session_token`. The frontend only retains the opaque `source_id`, ensuring secret agent tokens are never stored in client-side state, `localStorage`, or URL query parameters.

---

## 6. Resolved Architectural Debt

With this release:
1. **Eliminated `localStorage` Token Risk:** Raw JWTs are no longer stored in client storage. Sessions rely entirely on HttpOnly cookies.
2. **Containerized Multi-Stage Production Build:** Upgraded from `next dev` to a production multi-stage Alpine build with `next build` and `next start`.
3. **Docker Networking Alignment:** Internal Docker communication now points to `http://backend:8080` instead of loopback `http://localhost:8080`.
4. **Resolved WebSocket Batching & Framing Bug:** Replaced newline batching with single-event framing where 1 application event equals 1 WebSocket text message frame.
5. **Eliminated Redis Duplicate Event Delivery:** Replaced dual local+Redis broadcasting with a clean single-delivery architecture mediated by Redis pub/sub.
6. **Eliminated Frontend Deployment Selection & Historical Log Races:** Wired immediate deployment selection on creation and safe chronological log merging without erasing in-flight streaming logs.

---

## 7. Visual Design System & UI Specifications

The frontend was rewritten from the ground up to establish a serious, minimal developer infrastructure aesthetic inspired by the principles behind Vercel/Geist:

### Monochromatic-First Color System
- **Page Background:** Near-black (`#09090b`)
- **Elevated Surfaces:** Flat dark neutral grays (`#111113`, `#18181b`)
- **Borders:** Thin 1px neutral borders (`#27272a`) as the primary boundary separator
- **Primary Text:** Crisp near-white (`#fafafa`)
- **Muted Text:** Neutral grays (`#a1a1aa`, `#71717a`)
- **Primary Action Contrast:** High-contrast solid white buttons (`text-neutral-950`) without decorative glowing gradients

### Typography Hierarchy
- **UI Typography:** Geist Sans (`geist/font/sans`) for layout, headings, and product interface
- **Technical Typography:** Geist Mono (`geist/font/mono`) for repository paths, branch names, dynamic ports, deployment/container IDs, terminal logs, and environment secrets
- **Hierarchy:** Page titles (20–28px), Section headings (14–18px), Card/table titles (13–14px), Body (13–14px), Metadata/Terminal logs (11–12px)

### Component Primitives
- **Button (`ui/button.tsx`):** Restrained variants (`primary`, `secondary`, `outline`, `ghost`, `danger`, `success`), 150ms transition, no scale transforms, no color shadows
- **Input (`ui/input.tsx`):** Clean dark surface (`#0a0a0c`), subtle border, accessible focus ring (`focus-visible:ring-1 focus-visible:ring-neutral-400`)
- **Card (`ui/card.tsx`):** Flat container with 1px border, 6–8px radius, zero backdrop-blur or decorative shadows
- **Badge (`ui/badge.tsx`):** Compact status dot + text label (`● running`, `● deploying`, `● failed`, `● stopped`), animation strictly limited to genuinely live processes
- **Modal (`ui/modal.tsx`):** Accessible dialog with Escape key and backdrop click handling, subtle popover shadow, compact close button
- **Terminal Viewer (`features/deployments/terminal-viewer.tsx`):** Near-black surface (`#070709`), Geist Mono telemetry, copy/clear/scroll controls, live WebSocket status dot
- **Skeleton (`ui/skeleton.tsx`):** Dimension-matched loading states replacing generic centered spinners

---

## 8. Multi-Step Project Import & Detection UI

The obsolete MVP host-path modal has been replaced with a modern, multi-step import modal (`components/dashboard/create-project-modal.tsx`):

### Step 1: Source Ingestion
1. **GitHub Flow:**
   - Evaluates repository permission state (`GET /api/integrations/github`).
   - If not connected, displays an authorization banner explaining required scopes with an "Authorize GitHub Repositories" action.
   - Once authorized, renders a searchable list of the user's GitHub repositories with visibility badges (Public/Private), default branch tags, and timestamps.
   - When a repository is selected, fetches branches via `/branches` and triggers automatic heuristic detection via `/detect`.
2. **Local Computer Flow (`Import from Computer`):**
   - Features a clean sub-mode selector between **`[ Existing Directory ]`** (Primary Workflow) and **`[ Upload Archive ]`** (Fallback Workflow):
   - **Mode A: Existing Directory (`localMode: 'directory'`):**
     - Primary, high-performance workflow for local development.
     - User specifies a directory path accessible to the ForgeLAB backend (e.g. `C:\Users\...\Projects\my-app` or `/host-projects/my-app`).
     - Triggers fast metadata validation via `POST /api/sources/local/validate`.
     - Displays explicit, real-time states:
       - *Path Required:* Prompts user for a valid host directory path.
       - *Validating Directory:* Visual progress indicator while the backend validates canonical boundaries and parses manifests.
       - *Directory Found & Validated:* Rich status card displaying canonical path, project name, detected framework, runtime, build strategy (Dockerfile detected or Auto), build context, suggested port, total file count, and uncompressed size.
       - *Security / Validation Error:* Actionable error explanation if the directory does not exist, is outside `FORGELAB_ALLOWED_SOURCE_ROOTS`, or is unmounted in Docker.
     - Zero browser file enumeration, zero `FormData` construction, and zero source network upload.
   - **Mode B: Upload Archive (`localMode: 'archive'`):**
     - Fallback workflow when direct filesystem access is unavailable.
     - Accepts `.zip`, `.tar.gz`, or `.tgz` archive files (enforcing the 100MB limit).
     - Operates an explicit `ImportPhase` lifecycle state machine:
       - `idle`: Initial dropzone state.
       - `preparing`: Archive validation and packaging.
       - `uploading`: Honest network transfer progress (0–100%, transfer speed, ETA) with user-triggered cancellation (`AbortController`).
       - `processing`: Server-side ingestion and runtime detection monitoring with authentic status display.
       - `ready`: Summary badge displaying detected framework, runtime, and port before advancing to configuration.
       - `failed` / `cancelled`: Actionable error classification and state reset.
     - Uploads via streaming `POST /api/sources/upload` and polls `GET /api/sources/{id}` until status transitions to `ready` or `failed`.

### Step 2: Configuration & Runtime Review
- Summarizes the imported source:
  - For GitHub: repository name and branch.
  - For Direct Local Directory: host path, file count, and `Direct Build` badge.
  - For Local Archive: archive name and file count.
- Allows user to choose between:
  - **Automatic Build Strategy:** Generates a tailored multi-stage container build without requiring a Dockerfile.
  - **Dockerfile Strategy:** Uses the existing Dockerfile in the project.
- Configures internal container listening port (pre-populated by detection: e.g. 3000, 8000, 8080).
- Configures health/readiness check strategy (`auto`, `http`, `tcp`, `none`) and HTTP path.
- Customizes optional build and start commands.


