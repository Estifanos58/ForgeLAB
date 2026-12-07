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
      'Contains the Go control plane, Local Agent CLI, Public Gateway daemon, SQL migrations (000001-000027), Next.js console, and docker-compose.yml.',
    details: ['Clone via git clone', 'Includes .env.example template', 'Bundled Caddy & Compose stack'],
    icon: <GitBranch className="w-4 h-4 text-sky-400" aria-hidden="true" />,
  },
  {
    id: 'user-install',
    step: '03',
    zone: 'self-hosted',
    title: "User's ForgeLAB Instance",
    subtitle: 'Your Machine or VPS',
    endpoint: ':3000 • Agent :4142',
    summary:
      'Your own full-stack ForgeLAB instance. Runs the operational dashboard, authentication (or optional guest mode), and optional Local Agent folder picker.',
    details: ['Browser console on :3000', 'Same-origin /api/* reverse proxy', 'Optional host Local Agent (:4142)'],
    icon: <Laptop className="w-4 h-4 text-emerald-400" aria-hidden="true" />,
  },
  {
    id: 'control-plane',
    step: '04',
    zone: 'self-hosted',
    title: 'Go Control Plane',
    subtitle: 'API, Postgres 16 & Redis 7',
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
    endpoint: 'Docker SDK • 10000–60000',
    summary:
      'Streams .dockerignore-pruned build contexts, enforces CapDrop ALL & capability allowlists, allocates dynamic host ports, and isolates tenant networks.',
    details: ['No-new-privileges & CapDrop ALL', 'Direct TAR symlink escape checks', 'Project-scoped Docker volumes'],
    icon: <Box className="w-4 h-4 text-emerald-400" aria-hidden="true" />,
  },
  {
    id: 'user-apps',
    step: '06',
    zone: 'self-hosted',
    title: 'Deployed Services',
    subtitle: 'Running Apps & Ingress',
    endpoint: 'Caddy TLS • Tunnels',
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
      className="relative z-10 scroll-mt-20 py-20 sm:py-24 border-t border-white/10"
    >
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <RevealOnScroll>
          <div className="flex flex-col lg:flex-row lg:items-end justify-between gap-6 mb-10">
            <div className="max-w-2xl space-y-3">
              <div className="inline-flex items-center gap-2 text-xs font-mono text-emerald-400">
                <Database className="w-3.5 h-3.5" aria-hidden="true" />
                <span>01 / Self-Hosting Architecture</span>
              </div>
              <h2
                id="architecture-heading"
                className="text-2xl sm:text-4xl font-bold tracking-[-0.025em] text-[#F4F6F8] [text-wrap:balance]"
              >
                Clear boundary between public showcase and your runtime.
              </h2>
            </div>
            <p className="text-sm sm:text-[15px] text-neutral-400 leading-relaxed max-w-md">
              This website is strictly informational. Once cloned, the Go control plane, database, queue, and Docker build pipeline execute solely inside hardware you own.
            </p>
          </div>
        </RevealOnScroll>

        <RevealOnScroll delayMs={60}>
          <div className="rounded-lg border border-white/12 bg-[#0a0c11] overflow-hidden shadow-2xl">
            {/* Schematic Top Legend */}
            <div className="flex flex-wrap items-center justify-between gap-3 px-4 sm:px-6 py-3 border-b border-white/10 bg-[#080a0e] text-xs font-mono">
              <div className="flex flex-wrap items-center gap-5">
                <span className="inline-flex items-center gap-2 text-sky-300">
                  <span className="w-2 h-2 rounded-[2px] bg-sky-400" aria-hidden="true" />
                  <span>Public Layer (Static Showcase)</span>
                </span>
                <span className="inline-flex items-center gap-2 text-emerald-300">
                  <span className="w-2 h-2 rounded-[2px] bg-emerald-400" aria-hidden="true" />
                  <span>Self-Hosted Boundary (Your Machine / VPS)</span>
                </span>
              </div>
              <span className="text-neutral-400 text-[11px]">Select any node to inspect boundary</span>
            </div>

            {/* Two-Zone Schematic Surface separated by Trust Boundary */}
            <div className="grid grid-cols-1 xl:grid-cols-12 divide-y xl:divide-y-0 xl:divide-x divide-white/10">
              {/* Public Zone (4 cols) */}
              <div className="xl:col-span-4 p-4 sm:p-6 bg-sky-500/[0.02] space-y-4">
                <div className="flex items-center justify-between text-[11px] font-mono text-sky-300">
                  <span>Public Distribution</span>
                  <span className="text-neutral-500">Zero runtime state</span>
                </div>

                <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-1 gap-3">
                  {ARCH_NODES.slice(0, 2).map((node) => {
                    const selected = node.id === selectedId;
                    return (
                      <button
                        key={node.id}
                        type="button"
                        onClick={() => setSelectedId(node.id)}
                        aria-pressed={selected}
                        className={cn(
                          'text-left p-3.5 rounded-md border transition-colors flex items-start gap-3 touch-manipulation focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-sky-400',
                          selected
                            ? 'border-sky-400/60 bg-sky-500/12'
                            : 'border-white/10 bg-[#0d1017] hover:border-sky-400/35 hover:bg-[#111620]'
                        )}
                      >
                        <div className="w-8 h-8 rounded border border-white/10 bg-[#080a0e] flex items-center justify-center shrink-0 mt-0.5">
                          {node.icon}
                        </div>
                        <div className="min-w-0 flex-1">
                          <div className="flex items-center justify-between gap-2">
                            <span className="text-xs font-semibold text-white truncate">{node.title}</span>
                            <span className="text-[10px] font-mono text-neutral-500 shrink-0">{node.step}</span>
                          </div>
                          <div className="text-[11px] text-neutral-400 mt-0.5">{node.subtitle}</div>
                          <div className="text-[10px] font-mono text-sky-300/80 mt-1.5 truncate">{node.endpoint}</div>
                        </div>
                      </button>
                    );
                  })}
                </div>
              </div>

              {/* Self-Hosted Zone (8 cols) */}
              <div className="xl:col-span-8 p-4 sm:p-6 bg-emerald-500/[0.015] space-y-4">
                <div className="flex flex-wrap items-center justify-between gap-2 text-[11px] font-mono">
                  <span className="inline-flex items-center gap-2 text-emerald-300">
                    <span>Your Infrastructure</span>
                    <span className="text-neutral-600" aria-hidden="true">/</span>
                    <span className="text-neutral-400">git clone &rarr; docker compose up</span>
                  </span>
                  <span className="text-emerald-400/90">100% Local &amp; Private</span>
                </div>

                {/* Animated Signal Flow Connector Bar */}
                <div className="hidden sm:flex items-center gap-2 px-1" aria-hidden="true">
                  <span className="text-[10px] font-mono text-neutral-500 shrink-0">:3000</span>
                  <svg viewBox="0 0 400 14" className="w-full h-3.5" preserveAspectRatio="none">
                    <line
                      x1="0"
                      y1="7"
                      x2="400"
                      y2="7"
                      stroke="rgba(255,255,255,0.08)"
                      strokeWidth="1"
                    />
                    <line
                      x1="0"
                      y1="7"
                      x2="400"
                      y2="7"
                      stroke="#10b981"
                      strokeOpacity="0.65"
                      strokeWidth="1.5"
                      className="animate-forge-flow"
                    />
                    <line
                      x1="0"
                      y1="7"
                      x2="400"
                      y2="7"
                      stroke="#34d399"
                      strokeWidth="2.5"
                      strokeLinecap="round"
                      className="animate-forge-packet"
                    />
                  </svg>
                  <span className="text-[10px] font-mono text-emerald-400 shrink-0">10000&ndash;60000</span>
                </div>

                <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3">
                  {ARCH_NODES.slice(2).map((node) => {
                    const selected = node.id === selectedId;
                    return (
                      <button
                        key={node.id}
                        type="button"
                        onClick={() => setSelectedId(node.id)}
                        aria-pressed={selected}
                        className={cn(
                          'text-left p-3.5 rounded-md border transition-colors flex flex-col justify-between gap-3 touch-manipulation focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-400',
                          selected
                            ? 'border-emerald-400/60 bg-emerald-500/12'
                            : 'border-white/10 bg-[#0d1017] hover:border-emerald-400/35 hover:bg-[#111620]'
                        )}
                      >
                        <div className="flex items-center justify-between gap-2">
                          <div className="w-7 h-7 rounded border border-white/10 bg-[#080a0e] flex items-center justify-center">
                            {node.icon}
                          </div>
                          <span className="inline-flex items-center gap-1.5 text-[10px] font-mono text-neutral-500">
                            {selected && (
                              <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-pulse" aria-hidden="true" />
                            )}
                            <span>{node.step}</span>
                          </span>
                        </div>
                        <div>
                          <div className="text-xs font-semibold text-white leading-snug">{node.title}</div>
                          <div className="text-[11px] text-neutral-400 mt-0.5 leading-snug">{node.subtitle}</div>
                        </div>
                        <div className="pt-2 border-t border-white/[0.06] text-[10px] font-mono text-emerald-300/80 leading-snug break-words">
                          {node.endpoint}
                        </div>
                      </button>
                    );
                  })}
                </div>
              </div>
            </div>

            {/* Active Node Detail Strip */}
            <div className="border-t border-white/10 bg-[#07080b] p-4 sm:p-6 grid grid-cols-1 lg:grid-cols-12 gap-5 items-center">
              <div className="lg:col-span-7 space-y-2">
                <div className="flex flex-wrap items-center gap-2.5">
                  <span
                    className={cn(
                      'px-2 py-0.5 rounded text-[11px] font-mono border',
                      activeNode.zone === 'public'
                        ? 'border-sky-500/35 bg-sky-500/10 text-sky-300'
                        : 'border-emerald-500/35 bg-emerald-500/10 text-emerald-300'
                    )}
                  >
                    {activeNode.zone === 'public' ? 'Public Layer' : 'Self-Hosted Layer'}
                  </span>
                  <span className="text-xs font-mono text-neutral-400">{activeNode.endpoint}</span>
                </div>
                <h3 className="text-base sm:text-lg font-semibold text-white">
                  {activeNode.step}. {activeNode.title}
                </h3>
                <p className="text-xs sm:text-sm text-neutral-300 leading-relaxed max-w-2xl">
                  {activeNode.summary}
                </p>
              </div>

              <div className="lg:col-span-5 space-y-2 lg:border-l lg:border-white/10 lg:pl-6">
                <div className="text-[11px] font-mono text-neutral-400">
                  Verified Responsibilities
                </div>
                <ul className="space-y-1.5">
                  {activeNode.details.map((detail) => (
                    <li key={detail} className="flex items-center gap-2 text-xs text-neutral-200">
                      <ArrowRight
                        className={cn(
                          'w-3.5 h-3.5 shrink-0',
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
