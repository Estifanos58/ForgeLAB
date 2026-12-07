import React from 'react';
import {
  Activity,
  Box,
  FolderGit2,
  GitBranch,
  Globe,
  HardDrive,
  HeartPulse,
  Layers,
  Lock,
  Radio,
  RefreshCcw,
  Webhook,
} from 'lucide-react';
import { RevealOnScroll } from '@/components/marketing/motion-primitives';

function PillarGraphic({ index }: { index: number }) {
  if (index === 0) {
    // Source Ingestion: Dual path (Local Agent + GitHub SHA) merging into build stream
    return (
      <svg viewBox="0 0 260 32" className="w-full h-8" aria-hidden="true">
        <path d="M 10 8 H 96 L 128 16 H 250" stroke="rgba(255,255,255,0.09)" strokeWidth="1.2" fill="none" />
        <path d="M 10 24 H 96 L 128 16" stroke="rgba(255,255,255,0.09)" strokeWidth="1.2" fill="none" />
        <path
          d="M 10 8 H 96 L 128 16 H 250"
          stroke="#38bdf8"
          strokeOpacity="0.85"
          strokeWidth="1.6"
          fill="none"
          className="animate-forge-flow"
        />
        <path
          d="M 10 24 H 96 L 128 16 H 250"
          stroke="#34d399"
          strokeOpacity="0.85"
          strokeWidth="1.6"
          fill="none"
          className="animate-forge-packet"
        />
        <circle cx="10" cy="8" r="3" fill="#38bdf8" />
        <circle cx="10" cy="24" r="3" fill="#34d399" />
        <circle cx="128" cy="16" r="5" stroke="#34d399" strokeOpacity="0.6" strokeWidth="1" fill="none" className="animate-forge-beacon" />
        <circle cx="128" cy="16" r="2.8" fill="#fafafa" />
        <circle cx="250" cy="16" r="3" fill="#34d399" />
      </svg>
    );
  }
  if (index === 1) {
    // Multi-Service DAG: Tier 1 nodes feeding Tier 2 nodes
    return (
      <svg viewBox="0 0 260 32" className="w-full h-8" aria-hidden="true">
        <path d="M 16 10 L 120 10 L 244 16 M 16 22 L 120 22 L 244 16" stroke="rgba(255,255,255,0.09)" strokeWidth="1.2" fill="none" />
        <path
          d="M 16 10 L 120 10 L 244 16"
          stroke="#34d399"
          strokeOpacity="0.85"
          strokeWidth="1.6"
          fill="none"
          className="animate-forge-flow"
        />
        <path
          d="M 16 22 L 120 22 L 244 16"
          stroke="#38bdf8"
          strokeOpacity="0.85"
          strokeWidth="1.6"
          fill="none"
          className="animate-forge-packet-slow"
        />
        <circle cx="16" cy="10" r="3" fill="#34d399" />
        <circle cx="16" cy="22" r="3" fill="#38bdf8" />
        <circle cx="120" cy="10" r="3" fill="#34d399" />
        <circle cx="120" cy="22" r="3" fill="#38bdf8" />
        <circle cx="244" cy="16" r="5.5" stroke="#34d399" strokeOpacity="0.6" strokeWidth="1" fill="none" className="animate-forge-beacon" />
        <circle cx="244" cy="16" r="3" fill="#34d399" />
      </svg>
    );
  }
  // Health Gates & Blue-Green TrafficRouter switch
  return (
    <svg viewBox="0 0 260 32" className="w-full h-8" aria-hidden="true">
      <path d="M 10 16 H 106 L 146 9 H 250" stroke="rgba(255,255,255,0.08)" strokeWidth="1.2" fill="none" />
      <path d="M 106 16 L 146 23 H 250" stroke="rgba(255,255,255,0.06)" strokeWidth="1.2" strokeDasharray="3 3" fill="none" />
      <path
        d="M 10 16 H 106 L 146 9 H 250"
        stroke="#34d399"
        strokeWidth="1.8"
        fill="none"
        className="animate-forge-packet"
      />
      <circle cx="10" cy="16" r="3" fill="#fafafa" />
      <circle cx="106" cy="16" r="3" fill="#38bdf8" />
      <circle cx="250" cy="9" r="5.5" stroke="#34d399" strokeOpacity="0.7" strokeWidth="1" fill="none" className="animate-forge-beacon" />
      <circle cx="250" cy="9" r="3" fill="#34d399" />
      <circle cx="250" cy="23" r="2.5" fill="#52525b" />
    </svg>
  );
}
interface CorePillar {
  title: string;
  specTag: string;
  description: string;
  points: string[];
  icon: React.ReactNode;
}

interface MatrixCapability {
  title: string;
  description: string;
  spec: string;
  icon: React.ReactNode;
}

const CORE_PILLARS: CorePillar[] = [
  {
    title: 'Local-First & GitHub Source Ingestion',
    specTag: 'Agent :4142 • GitHub SHA',
    description:
      'Deploy local directories directly via PathValidator or the loopback Local Agent without zip uploads, or pin GitHub App/OAuth imports to 40-char commit SHAs.',
    points: [
      'Direct host folder picker with NTFS/symlink canonicalization',
      'Restart-recoverable GitHub imports & archive fallback',
      'Pruned .dockerignore streaming with TAR escape guards',
    ],
    icon: <FolderGit2 className="w-4 h-4 text-sky-400" aria-hidden="true" />,
  },
  {
    title: 'Multi-Service DAG & Docker SDK',
    specTag: 'Docker Engine • DAG Tiers',
    description:
      'Parse Compose topologies, compute deterministic dependency tiers, enforce service_healthy startup gates, and build custom Dockerfiles or auto-detected runtimes.',
    points: [
      'Auto-detects Go, Node.js, Python, Java, Rust, PHP & static',
      'CapDrop ALL, no-new-privileges & capability allowlist',
      'Dynamic host port allocation across 10000-60000',
    ],
    icon: <Layers className="w-4 h-4 text-emerald-400" aria-hidden="true" />,
  },
  {
    title: 'Health Gates & Rollback Safety',
    specTag: 'TrafficRouter • Auto-Rollback',
    description:
      'Failed builds never terminate or replace active containers. Gate releases behind HTTP, TCP, or Docker probes with blue-green slot cutovers and crash-loop recovery.',
    points: [
      'Candidate alias isolated until readiness checks pass',
      'Verified prior-container restoration on sustained failure',
      'Per-service blue-green or standard deployment modes',
    ],
    icon: <RefreshCcw className="w-4 h-4 text-emerald-400" aria-hidden="true" />,
  },
];

const MATRIX_CAPABILITIES: MatrixCapability[] = [
  {
    title: 'Docker-Native App Deployment',
    description:
      'Stream multi-stage builds directly to the Docker Engine SDK with bounded log lines and zero browser context bloat.',
    spec: 'Docker SDK • BuildKit',
    icon: <Box className="w-4 h-4 text-emerald-400" aria-hidden="true" />,
  },
  {
    title: 'GitHub Repository Imports',
    description:
      'Authorize via GitHub App or OAuth, pin immutable commit SHAs, and automatically recover interrupted imports on restart.',
    spec: 'RecoverInterruptedImports',
    icon: <GitBranch className="w-4 h-4 text-sky-400" aria-hidden="true" />,
  },
  {
    title: 'Live WebSocket Logs & History',
    description:
      'Stream logs over single-use ticket WebSockets backed by Redis Pub/Sub with All, Deployment, and Production phase filters.',
    spec: 'WS Tickets • Cursor Paging',
    icon: <Radio className="w-4 h-4 text-emerald-400" aria-hidden="true" />,
  },
  {
    title: 'Resource Monitoring & Metrics',
    description:
      'Sample container CPU, memory, PID, and network I/O with TTL caching, PostgreSQL metrics history, and system diagnostics.',
    spec: 'PG History • /api/diagnostics',
    icon: <Activity className="w-4 h-4 text-sky-400" aria-hidden="true" />,
  },
  {
    title: 'Health Checks & Self-Healing',
    description:
      'Run HTTP, TCP, or Docker probes while background sweeps detect crash loops and perform bounded self-heal restarts.',
    spec: 'Crash-Loop Detection',
    icon: <HeartPulse className="w-4 h-4 text-emerald-400" aria-hidden="true" />,
  },
  {
    title: 'Persistent Volumes & Backups',
    description:
      'Inspect project-scoped Docker volumes and disk usage, export streaming .tar.gz archives, and restore safely with mount guards.',
    spec: '.tar.gz • 409 Mount Guard',
    icon: <HardDrive className="w-4 h-4 text-sky-400" aria-hidden="true" />,
  },
  {
    title: 'Custom Domains & Preview Sharing',
    description:
      'Verify domains via DNS TXT with Caddy HTTPS provisioning, or share local apps via Cloudflare Quick Tunnels or Yamux Gateway.',
    spec: 'Caddy TLS • Tunnels',
    icon: <Globe className="w-4 h-4 text-emerald-400" aria-hidden="true" />,
  },
  {
    title: 'Encrypted Environment Secrets',
    description:
      'Encrypt runtime and build secrets at rest using AES-256-GCM and automatically mask sensitive values as [REDACTED] in logs.',
    spec: 'AES-256-GCM • Masking',
    icon: <Lock className="w-4 h-4 text-sky-400" aria-hidden="true" />,
  },
  {
    title: 'Push-to-Deploy & Audit Trail',
    description:
      'Automate branch deployments via HMAC-SHA256 verified GitHub webhooks while recording redacted operational events in audit logs.',
    spec: 'HMAC-SHA256 • audit_logs',
    icon: <Webhook className="w-4 h-4 text-emerald-400" aria-hidden="true" />,
  },
];

export function FeaturesSection() {
  return (
    <section
      id="features"
      aria-labelledby="features-heading"
      className="relative z-10 scroll-mt-20 py-20 sm:py-24 border-t border-white/10"
    >
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 space-y-10">
        <RevealOnScroll>
          <div className="flex flex-col lg:flex-row lg:items-end justify-between gap-6">
            <div className="max-w-2xl space-y-3">
              <div className="inline-flex items-center gap-2 text-xs font-mono text-emerald-400">
                <Box className="w-3.5 h-3.5" aria-hidden="true" />
                <span>02 / Platform Capabilities</span>
              </div>
              <h2
                id="features-heading"
                className="text-2xl sm:text-4xl font-bold tracking-[-0.025em] text-[#F4F6F8] [text-wrap:balance]"
              >
                Built for deterministic builds and container isolation.
              </h2>
            </div>
            <p className="text-sm sm:text-[15px] text-neutral-400 leading-relaxed max-w-md">
              Every capability listed below ships inside the ForgeLAB repository—with zero cloud lock-in or telemetry dependencies.
            </p>
          </div>
        </RevealOnScroll>

        {/* Tier 1: Three Core Architectural Pillars */}
        <RevealOnScroll delayMs={50}>
          <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
            {CORE_PILLARS.map((pillar, idx) => (
              <article
                key={pillar.title}
                className="group rounded-lg border border-white/12 bg-[#0c0e13] p-6 flex flex-col justify-between gap-5 hover:border-emerald-500/35 transition-colors"
              >
                <div className="space-y-3">
                  <div className="flex items-center justify-between gap-2">
                    <div className="w-8 h-8 rounded border border-white/10 bg-[#080a0e] flex items-center justify-center group-hover:border-white/25 transition-colors">
                      {pillar.icon}
                    </div>
                    <span className="text-[11px] font-mono text-neutral-400">
                      {pillar.specTag}
                    </span>
                  </div>
                  <h3 className="text-base sm:text-lg font-semibold text-white tracking-tight">
                    {pillar.title}
                  </h3>
                  <p className="text-xs sm:text-sm text-neutral-300 leading-relaxed">
                    {pillar.description}
                  </p>

                  {/* Custom animated infrastructure diagram per pillar */}
                  <div className="pt-2 rounded border border-white/[0.06] bg-[#080a0e] px-3 py-1.5">
                    <PillarGraphic index={idx} />
                  </div>
                </div>

                <ul className="pt-4 border-t border-white/[0.08] space-y-1.5 text-xs text-neutral-400 font-mono">
                  {pillar.points.map((pt) => (
                    <li key={pt} className="flex items-start gap-2">
                      <span className="text-emerald-400 shrink-0" aria-hidden="true">+</span>
                      <span className="font-sans text-neutral-300">{pt}</span>
                    </li>
                  ))}
                </ul>
              </article>
            ))}
          </div>
        </RevealOnScroll>

        {/* Tier 2: Hairline-Divided 9-Capability Engineering Matrix */}
        <RevealOnScroll delayMs={90}>
          <div className="rounded-lg border border-white/10 overflow-hidden bg-white/[0.08]">
            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-px">
              {MATRIX_CAPABILITIES.map((cap) => (
                <article
                  key={cap.title}
                  className="group relative bg-[#080a0e] hover:bg-[#0c1018] transition-colors p-5 sm:p-6 flex flex-col justify-between gap-4"
                >
                  <span
                    aria-hidden="true"
                    className="pointer-events-none absolute inset-x-0 top-0 h-px bg-gradient-to-r from-transparent via-emerald-400/60 to-transparent opacity-0 group-hover:opacity-100 transition-opacity"
                  />
                  <div className="space-y-2.5">
                    <div className="flex items-center justify-between gap-2">
                      <div className="inline-flex items-center gap-2.5">
                        {cap.icon}
                        <h3 className="text-sm sm:text-[15px] font-semibold text-white tracking-tight">
                          {cap.title}
                        </h3>
                      </div>
                    </div>
                    <p className="text-xs sm:text-[13px] text-neutral-400 leading-relaxed">
                      {cap.description}
                    </p>
                  </div>

                  <div className="text-[11px] font-mono text-neutral-500 pt-1">
                    {cap.spec}
                  </div>
                </article>
              ))}
            </div>
          </div>
        </RevealOnScroll>
      </div>
    </section>
  );
}
