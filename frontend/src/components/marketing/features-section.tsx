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

interface FeatureItem {
  title: string;
  description: string;
  badge: string;
  accent: 'emerald' | 'sky';
  icon: React.ReactNode;
}

const FEATURES: FeatureItem[] = [
  {
    title: 'Docker-Native App Deployment',
    description:
      'Build from custom Dockerfiles or auto-detected runtimes (Go, Node.js, Python, Java, Rust, PHP, static) directly via the Docker Engine SDK.',
    badge: 'Docker SDK • BuildKit',
    accent: 'emerald',
    icon: <Box className="w-4 h-4 text-emerald-400" aria-hidden="true" />,
  },
  {
    title: 'Local Directory & Local Agent',
    description:
      'Deploy host folders directly with PathValidator or use the loopback Local Agent (:4142) with native OS folder picking—no zip upload required.',
    badge: '127.0.0.1:4142 Agent',
    accent: 'sky',
    icon: <FolderGit2 className="w-4 h-4 text-sky-400" aria-hidden="true" />,
  },
  {
    title: 'GitHub Repository Imports',
    description:
      'Authorize via GitHub App or OAuth, pin deployments to immutable 40-char commit SHAs, and automatically recover interrupted imports.',
    badge: 'SHA-Pinned Imports',
    accent: 'emerald',
    icon: <GitBranch className="w-4 h-4 text-emerald-400" aria-hidden="true" />,
  },
  {
    title: 'Multi-Service Orchestration',
    description:
      'Parse Compose topologies, compute deterministic dependency DAG tiers, enforce service_healthy gates, and inject peer connection URLs.',
    badge: 'DAG Execution Tiers',
    accent: 'sky',
    icon: <Layers className="w-4 h-4 text-sky-400" aria-hidden="true" />,
  },
  {
    title: 'Deployment History & Live Logs',
    description:
      'Stream real-time logs over single-use ticket WebSockets with All, Deployment, and Production phase filters plus cursor pagination.',
    badge: 'Redis Pub/Sub • WS',
    accent: 'emerald',
    icon: <Radio className="w-4 h-4 text-emerald-400" aria-hidden="true" />,
  },
  {
    title: 'Resource Monitoring & Metrics',
    description:
      'Track container CPU, memory, PID, and network I/O with TTL caching, PostgreSQL historical sampling, and system diagnostics.',
    badge: 'Historical Telemetry',
    accent: 'sky',
    icon: <Activity className="w-4 h-4 text-sky-400" aria-hidden="true" />,
  },
  {
    title: 'Health Checks & Auto-Recovery',
    description:
      'Gate promotions behind HTTP, TCP, or Docker probes while background sweeps detect crash loops and run bounded self-heal restarts.',
    badge: 'Self-Heal Guard',
    accent: 'emerald',
    icon: <HeartPulse className="w-4 h-4 text-emerald-400" aria-hidden="true" />,
  },
  {
    title: 'Rollback & Optional Blue-Green',
    description:
      'Failed builds never replace active containers. Trigger instant or auto-rollback, or enable per-service blue-green TrafficRouter cutovers.',
    badge: 'Zero-Downtime Safety',
    accent: 'sky',
    icon: <RefreshCcw className="w-4 h-4 text-sky-400" aria-hidden="true" />,
  },
  {
    title: 'Persistent Volumes',
    description:
      'Inspect project-scoped Docker volumes and disk usage, export streaming .tar.gz backups, and safely restore archives with mount guards.',
    badge: 'Backup & Restore',
    accent: 'emerald',
    icon: <HardDrive className="w-4 h-4 text-emerald-400" aria-hidden="true" />,
  },
  {
    title: 'Custom Domains & Preview Sharing',
    description:
      'Verify domains via DNS TXT with automated Caddy HTTPS provisioning, or share local apps externally via Cloudflare or Gateway tunnels.',
    badge: 'Caddy TLS • Tunnels',
    accent: 'sky',
    icon: <Globe className="w-4 h-4 text-sky-400" aria-hidden="true" />,
  },
  {
    title: 'Encrypted Environment Secrets',
    description:
      'Encrypt runtime and build secrets at rest with AES-256-GCM and automatically mask sensitive values as [REDACTED] in logs.',
    badge: 'AES-256-GCM',
    accent: 'emerald',
    icon: <Lock className="w-4 h-4 text-emerald-400" aria-hidden="true" />,
  },
  {
    title: 'Push-to-Deploy & Audit Trail',
    description:
      'Automate branch deployments via HMAC-SHA256 verified GitHub webhooks while recording redacted operational events in audit logs.',
    badge: 'HMAC-SHA256 • Audit',
    accent: 'sky',
    icon: <Webhook className="w-4 h-4 text-sky-400" aria-hidden="true" />,
  },
];

export function FeaturesSection() {
  return (
    <section
      id="features"
      aria-labelledby="features-heading"
      className="relative z-10 py-20 sm:py-28 border-t border-white/10"
    >
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <RevealOnScroll>
          <div className="max-w-3xl mb-12 space-y-3">
            <div className="inline-flex items-center gap-2 text-[11px] font-mono uppercase tracking-wider text-emerald-400">
              <Box className="w-3.5 h-3.5" aria-hidden="true" />
              <span>Capabilities</span>
            </div>
            <h2
              id="features-heading"
              className="text-2xl sm:text-4xl font-bold tracking-tight text-white"
            >
              Everything needed to run a private deployment platform.
            </h2>
            <p className="text-sm sm:text-base text-neutral-400 leading-relaxed">
              Every capability shown here is built into the ForgeLAB repository—designed for deterministic builds, isolated container boundaries, and local-first control.
            </p>
          </div>
        </RevealOnScroll>

        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {FEATURES.map((feature, idx) => (
            <RevealOnScroll key={feature.title} delayMs={(idx % 3) * 60}>
              <article className="group h-full rounded-xl border border-white/10 bg-[#0a0c10]/80 hover:bg-[#0e1218] hover:border-white/20 p-5 transition-all duration-200 flex flex-col justify-between relative overflow-hidden">
                <div
                  aria-hidden="true"
                  className={
                    feature.accent === 'emerald'
                      ? 'pointer-events-none absolute -top-12 -right-12 w-28 h-28 rounded-full bg-emerald-500/0 group-hover:bg-emerald-500/10 blur-2xl transition-colors duration-300'
                      : 'pointer-events-none absolute -top-12 -right-12 w-28 h-28 rounded-full bg-sky-500/0 group-hover:bg-sky-500/10 blur-2xl transition-colors duration-300'
                  }
                />

                <div className="relative space-y-3">
                  <div className="flex items-center justify-between gap-2">
                    <div className="w-8 h-8 rounded-lg border border-white/10 bg-white/[0.04] group-hover:border-white/20 flex items-center justify-center transition-colors">
                      {feature.icon}
                    </div>
                    <span className="px-2 py-0.5 rounded-full border border-white/10 bg-white/[0.03] text-[10px] font-mono text-neutral-400">
                      {feature.badge}
                    </span>
                  </div>

                  <h3 className="text-sm sm:text-base font-semibold text-white tracking-tight">
                    {feature.title}
                  </h3>
                  <p className="text-xs sm:text-sm text-neutral-400 leading-relaxed">
                    {feature.description}
                  </p>
                </div>
              </article>
            </RevealOnScroll>
          ))}
        </div>
      </div>
    </section>
  );
}
