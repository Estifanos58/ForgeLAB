'use client';

import React, { useState } from 'react';
import {
  ArrowRight,
  Box,
  Database,
  GitBranch,
  Globe,
  Laptop,
  Layers,
  Server,
} from 'lucide-react';
import { RevealOnScroll } from '@/components/marketing/motion-primitives';
import { cn } from '@/lib/utils/cn';

interface ArchNode {
  id: string;
  step: string;
  zone: 'public' | 'self-hosted';
  title: string;
  subtitle: string;
  endpoint: string;
  summary: string;
  details: string[];
  icon: React.ReactNode;
}

const ARCH_NODES: ArchNode[] = [
  {
    id: 'public-site',
    step: '01',
    zone: 'public',
    title: 'Public Website',
    subtitle: 'Marketing & Docs Intro',
    endpoint: 'Frontend-only (no backend)',
    summary:
      'Static/marketing Next.js frontend introducing ForgeLAB. Never connects to localhost:8080, holds no user credentials, and executes zero deployments.',
    details: ['Public product overview', 'Architecture & Quick Start guide', 'Zero backend or DB dependency'],
    icon: <Globe className="w-4 h-4 text-sky-400" aria-hidden="true" />,
  },
  {
    id: 'github-repo',
    step: '02',
    zone: 'public',
    title: 'GitHub Repository',
    subtitle: 'Source & Compose Stack',
    endpoint: 'github.com/Estifanos58/ForgeLAB',
    summary:
      'Contains the Go control plane, Local Agent CLI, Public Gateway daemon, SQL migrations (000001–000027), Next.js console, and docker-compose.yml.',
    details: ['Clone via git clone', 'Includes .env.example template', 'Bundled Caddy & Compose stack'],
    icon: <GitBranch className="w-4 h-4 text-sky-400" aria-hidden="true" />,
  },
  {
    id: 'user-install',
    step: '03',
    zone: 'self-hosted',
    title: "User's ForgeLAB Installation",
    subtitle: 'Your Machine or VPS',
    endpoint: 'http://localhost:3000 • Agent :4142',
    summary:
      'Your own full-stack ForgeLAB instance. Runs the operational dashboard, authentication (or optional guest mode), and optional Local Agent folder picker.',
    details: ['Browser console on :3000', 'Same-origin /api/* reverse proxy', 'Optional host Local Agent (:4142)'],
    icon: <Laptop className="w-4 h-4 text-emerald-400" aria-hidden="true" />,
  },
  {
    id: 'control-plane',
    step: '04',
    zone: 'self-hosted',
    title: 'Go Backend / Postgres / Redis',
    subtitle: 'Single Control Plane',
    endpoint: 'Go :8080 • PG 16 • Redis 7',
    summary:
      'Coordinates REST/WebSocket APIs, discovery & DAG planning, AES-256-GCM secret encryption, Redis lease queues, metrics sampling, and audit logging.',
    details: ['PostgreSQL 16 durable state', 'Redis 7 FIFO queue & Pub/Sub', 'Continuous health & auto-rollback'],
    icon: <Server className="w-4 h-4 text-emerald-400" aria-hidden="true" />,
  },
  {
    id: 'docker-engine',
    step: '05',
    zone: 'self-hosted',
    title: 'Docker Engine',
    subtitle: 'Isolated Container Runtime',
    endpoint: 'Docker SDK • Ports 10000–60000',
    summary:
      'Streams .dockerignore-pruned build contexts, enforces CapDrop ALL & capability allowlists, allocates dynamic host ports, and isolates tenant networks.',
    details: ['No-new-privileges & CapDrop ALL', 'Direct TAR symlink escape checks', 'Project-scoped Docker volumes'],
    icon: <Box className="w-4 h-4 text-emerald-400" aria-hidden="true" />,
  },
  {
    id: 'user-apps',
    step: '06',
    zone: 'self-hosted',
    title: 'User Applications',
    subtitle: 'Running Services & Ingress',
    endpoint: 'Localhost / Caddy TLS / Tunnels',
    summary:
      'Your deployed multi-service apps running on isolated Docker networks with health-gated promotion, optional Caddy HTTPS domains, and preview sharing.',
    details: ['Multi-service Compose stacks', 'Optional blue-green TrafficRouter', 'Cloudflare or Gateway tunnels'],
    icon: <Layers className="w-4 h-4 text-emerald-400" aria-hidden="true" />,
  },
];

export function ArchitectureSection() {
  const [selectedId, setSelectedId] = useState<string>('control-plane');
  const activeNode = ARCH_NODES.find((n) => n.id === selectedId) ?? ARCH_NODES[3];

  return (
    <section
      id="architecture"
      aria-labelledby="architecture-heading"
      className="relative z-10 py-20 sm:py-28 border-t border-white/10"
    >
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <RevealOnScroll>
          <div className="max-w-3xl mb-12 space-y-3">
            <div className="inline-flex items-center gap-2 text-[11px] font-mono uppercase tracking-wider text-emerald-400">
              <Database className="w-3.5 h-3.5" aria-hidden="true" />
              <span>Self-Hosting Architecture</span>
            </div>
            <h2
              id="architecture-heading"
              className="text-2xl sm:text-4xl font-bold tracking-tight text-white"
            >
              Clear boundary between public introduction and your runtime.
            </h2>
            <p className="text-sm sm:text-base text-neutral-400 leading-relaxed">
              This website is strictly a public showcase. When you clone ForgeLAB, the entire control plane, database, queue, and Docker build pipeline run inside infrastructure you own. Click any node below to inspect its boundary.
            </p>
          </div>
        </RevealOnScroll>

        <RevealOnScroll delayMs={80}>
          <div className="rounded-2xl border border-white/10 bg-[#0a0c10]/85 backdrop-blur-xl p-5 sm:p-7 space-y-6 shadow-2xl">
            {/* Zone Legend */}
            <div className="flex flex-wrap items-center justify-between gap-3 pb-4 border-b border-white/10 text-xs font-mono">
              <div className="flex flex-wrap items-center gap-4">
                <span className="inline-flex items-center gap-2 text-sky-300">
                  <span className="w-2.5 h-2.5 rounded-sm bg-sky-500/20 border border-sky-400/60" aria-hidden="true" />
                  <span>Public Layer (Informational Only)</span>
                </span>
                <span className="inline-flex items-center gap-2 text-emerald-300">
                  <span className="w-2.5 h-2.5 rounded-sm bg-emerald-500/20 border border-emerald-400/60" aria-hidden="true" />
                  <span>Your Self-Hosted Machine or Server</span>
                </span>
              </div>
              <span className="text-neutral-500 text-[11px]">Interactive topology &bull; Select a node</span>
            </div>

            {/* Horizontal Pipeline Nodes */}
            <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-11 gap-3 items-stretch">
              {/* Public Zone Wrapper (cols 1-3 on xl) */}
              <div className="xl:col-span-4 rounded-xl border border-sky-500/25 bg-sky-500/[0.03] p-3 sm:p-4 flex flex-col justify-between gap-3">
                <div className="text-[10px] font-mono uppercase tracking-wider text-sky-300">
                  Public Distribution
                </div>
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-3 items-stretch flex-1">
                  {ARCH_NODES.slice(0, 2).map((node, idx) => {
                    const selected = node.id === selectedId;
                    return (
                      <React.Fragment key={node.id}>
                        <button
                          type="button"
                          onClick={() => setSelectedId(node.id)}
                          aria-pressed={selected}
                          className={cn(
                            'text-left p-3.5 rounded-lg border transition-all flex flex-col justify-between gap-2 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-sky-400',
                            selected
                              ? 'border-sky-400/60 bg-sky-500/15 shadow-[0_0_24px_rgba(56,189,248,0.16)]'
                              : 'border-white/10 bg-[#0d1016] hover:border-sky-400/35 hover:bg-white/[0.04]'
                          )}
                        >
                          <div className="flex items-center justify-between">
                            {node.icon}
                            <span className="text-[10px] font-mono text-neutral-500">
                              {idx === 0 ? 'Step 01 →' : 'Step 02'}
                            </span>
                          </div>
                          <div>
                            <div className="text-xs font-semibold text-white">{node.title}</div>
                            <div className="text-[11px] text-neutral-400 mt-0.5">{node.subtitle}</div>
                          </div>
                        </button>
                      </React.Fragment>
                    );
                  })}
                </div>
              </div>

              {/* Animated Bridge Connector */}
              <div className="hidden xl:flex xl:col-span-1 flex-col items-center justify-center gap-1 text-center">
                <span className="text-[10px] font-mono text-neutral-400">git clone</span>
                <svg viewBox="0 0 80 20" className="w-16 h-5" aria-hidden="true">
                  <line
                    x1="2"
                    y1="10"
                    x2="70"
                    y2="10"
                    stroke="#34d399"
                    strokeWidth="1.5"
                    className="animate-forge-flow"
                  />
                  <polygon points="68,6 77,10 68,14" fill="#34d399" />
                </svg>
                <span className="text-[10px] font-mono text-emerald-400">self-host</span>
              </div>

              {/* Self-Hosted Zone Wrapper (cols 6-11 on xl) */}
              <div className="xl:col-span-6 rounded-xl border border-emerald-500/25 bg-emerald-500/[0.03] p-3 sm:p-4 flex flex-col justify-between gap-3">
                <div className="flex items-center justify-between text-[10px] font-mono uppercase tracking-wider text-emerald-300">
                  <span>Your Own Infrastructure (Laptop, Workstation, or VPS)</span>
                  <span className="hidden sm:inline text-emerald-400/80">100% Private Control</span>
                </div>
                <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-2.5 flex-1">
                  {ARCH_NODES.slice(2).map((node, idx) => {
                    const selected = node.id === selectedId;
                    return (
                      <button
                        key={node.id}
                        type="button"
                        onClick={() => setSelectedId(node.id)}
                        aria-pressed={selected}
                        className={cn(
                          'text-left p-3 rounded-lg border transition-all flex flex-col justify-between gap-2 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-400',
                          selected
                            ? 'border-emerald-400/60 bg-emerald-500/15 shadow-[0_0_24px_rgba(16,185,129,0.18)]'
                            : 'border-white/10 bg-[#0d1016] hover:border-emerald-400/35 hover:bg-white/[0.04]'
                        )}
                      >
                        <div className="flex items-center justify-between">
                          {node.icon}
                          <span className="text-[10px] font-mono text-neutral-500">
                            {idx < 3 ? `${node.step} →` : node.step}
                          </span>
                        </div>
                        <div>
                          <div className="text-xs font-semibold text-white leading-snug">{node.title}</div>
                          <div className="text-[11px] text-neutral-400 mt-0.5 leading-snug">{node.subtitle}</div>
                        </div>
                      </button>
                    );
                  })}
                </div>
              </div>
            </div>

            {/* Active Node Detail Inspector */}
            <div className="rounded-xl border border-white/10 bg-[#07090d] p-4 sm:p-5 grid grid-cols-1 lg:grid-cols-12 gap-4 items-center">
              <div className="lg:col-span-7 space-y-2">
                <div className="flex flex-wrap items-center gap-2.5">
                  <span
                    className={cn(
                      'px-2 py-0.5 rounded-full text-[10px] font-mono uppercase tracking-wider border',
                      activeNode.zone === 'public'
                        ? 'border-sky-500/30 bg-sky-500/10 text-sky-300'
                        : 'border-emerald-500/30 bg-emerald-500/10 text-emerald-300'
                    )}
                  >
                    {activeNode.zone === 'public' ? 'Public Layer' : 'Self-Hosted Layer'}
                  </span>
                  <span className="text-xs font-mono text-neutral-400">{activeNode.endpoint}</span>
                </div>
                <h3 className="text-base sm:text-lg font-semibold text-white">
                  {activeNode.step}. {activeNode.title}
                </h3>
                <p className="text-xs sm:text-sm text-neutral-400 leading-relaxed">{activeNode.summary}</p>
              </div>

              <div className="lg:col-span-5 space-y-2 lg:border-l lg:border-white/10 lg:pl-5">
                <div className="text-[10px] font-mono uppercase tracking-wider text-neutral-500">
                  Verified Responsibilities
                </div>
                <ul className="space-y-1.5">
                  {activeNode.details.map((detail) => (
                    <li key={detail} className="flex items-center gap-2 text-xs text-neutral-300">
                      <ArrowRight
                        className={cn(
                          'w-3 h-3 shrink-0',
                          activeNode.zone === 'public' ? 'text-sky-400' : 'text-emerald-400'
                        )}
                        aria-hidden="true"
                      />
                      <span>{detail}</span>
                    </li>
                  ))}
                </ul>
              </div>
            </div>
          </div>
        </RevealOnScroll>
      </div>
    </section>
  );
}
