'use client';

import React, { useEffect, useState } from 'react';
import { Activity, CheckCircle2, GitBranch, Layers, Pause, Play, ShieldCheck } from 'lucide-react';
import { RevealOnScroll, useReducedMotion } from '@/components/marketing/motion-primitives';
import { cn } from '@/lib/utils/cn';

interface WorkflowStage {
  step: string;
  tabTitle: string;
  title: string;
  description: string;
  guarantees: string[];
  terminalLabel: string;
  terminalLines: string[];
  icon: React.ReactNode;
}

const WORKFLOW_STAGES: WorkflowStage[] = [
  {
    step: '01',
    tabTitle: 'Connect Source',
    title: 'Connect your repository or host folder',
    description:
      'Pick a local directory via the desktop Local Agent (:4142), supply a validated host path, upload an archive fallback, or import a commit-SHA pinned GitHub repository.',
    guarantees: [
      'Loopback 127.0.0.1:4142 agent avoids browser zip uploads',
      'PathValidator enforces allowed source roots and junction safety',
      'GitHub imports persist recovery state across restarts',
    ],
    terminalLabel: 'source-ingestion',
    terminalLines: [
      '$ forgelab-agent --listen 127.0.0.1:4142',
      '[agent] canonicalized root C:\\dev\\commerce-stack',
      '[source] pinned source strategy: direct-host-stream',
    ],
    icon: <GitBranch className="w-4 h-4 text-emerald-400" aria-hidden="true" />,
  },
  {
    step: '02',
    tabTitle: 'Analyze & Build',
    title: 'Analyze topology and stream the build',
    description:
      'ForgeLAB inspects Compose files and runtimes, computes deterministic DAG execution tiers, presents the deployment plan for review, and streams pruned Docker build contexts.',
    guarantees: [
      '.dockerignore pruning & TAR symlink-escape enforcement',
      'Automatic multi-stage Dockerfile generation if needed',
      'Redis 7 work queue with cryptographic execution leases',
    ],
    terminalLabel: 'dag-planner & build',
    terminalLines: [
      '[plan] tier 1: postgres-db, redis-cache (service_healthy)',
      '[plan] tier 2: api-gateway -> frontend-web',
      '[build] streaming context via Docker SDK (142 paths pruned)',
    ],
    icon: <Layers className="w-4 h-4 text-sky-400" aria-hidden="true" />,
  },
  {
    step: '03',
    tabTitle: 'Deploy & Gate',
    title: 'Deploy isolated containers and verify health',
    description:
      'Containers boot on dynamic host ports (10000-60000) with CapDrop ALL and no-new-privileges. Traffic promotes only after HTTP, TCP, or Docker readiness checks pass.',
    guarantees: [
      'Strict capability allowlist (CHOWN, SETGID, SETUID only)',
      'Candidate alias isolated until probes report healthy',
      'Failed candidate builds never stop active containers',
    ],
    terminalLabel: 'health-gate & router',
    terminalLines: [
      '[runtime] CapDrop=ALL, host_port=10005, net=forgelab-ingress-net',
      '[health] GET http://127.0.0.1:10005/health -> 200 OK (14ms)',
      '[router] TrafficRouter cutover complete -> release #14',
    ],
    icon: <ShieldCheck className="w-4 h-4 text-emerald-400" aria-hidden="true" />,
  },
  {
    step: '04',
    tabTitle: 'Monitor & Recover',
    title: 'Observe telemetry, share previews, and auto-recover',
    description:
      'Stream phase-filtered WebSocket logs with secret redaction, inspect PostgreSQL metrics history, back up persistent volumes, or trigger instant and automatic rollbacks.',
    guarantees: [
      'AES-256-GCM secrets automatically masked as [REDACTED]',
      'Crash-loop detection with verified container rollback',
      'Optional Cloudflare Quick Tunnels or Caddy HTTPS domains',
    ],
    terminalLabel: 'observability & self-heal',
    terminalLines: [
      '[ws] subscribed channel=service-deployment:14 (ticket verified)',
      '[metrics] cpu=18.4% mem=142MB/512MB interval=15s',
      '[guard] prior release #13 preserved & verified for rollback',
    ],
    icon: <Activity className="w-4 h-4 text-sky-400" aria-hidden="true" />,
  },
];

export function WorkflowSection() {
  const reducedMotion = useReducedMotion();
  const [activeStep, setActiveStep] = useState(0);
  const [autoAdvance, setAutoAdvance] = useState(true);

  useEffect(() => {
    if (reducedMotion || !autoAdvance) return;
    const timer = setInterval(() => {
      setActiveStep((prev) => (prev + 1) % WORKFLOW_STAGES.length);
    }, 4000);
    return () => clearInterval(timer);
  }, [reducedMotion, autoAdvance]);

  const current = WORKFLOW_STAGES[activeStep];

  return (
    <section
      id="how-it-works"
      aria-labelledby="workflow-heading"
      className="relative z-10 scroll-mt-20 py-20 sm:py-24 border-t border-white/10"
    >
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 space-y-10">
        <RevealOnScroll>
          <div className="flex flex-col lg:flex-row lg:items-end justify-between gap-6">
            <div className="max-w-2xl space-y-3">
              <div className="inline-flex items-center gap-2 text-xs font-mono text-sky-400">
                <Layers className="w-3.5 h-3.5" aria-hidden="true" />
                <span>03 / Deployment Workflow</span>
              </div>
              <h2
                id="workflow-heading"
                className="text-2xl sm:text-4xl font-bold tracking-[-0.025em] text-[#F4F6F8] [text-wrap:balance]"
              >
                Four deterministic stages from source to verified release.
              </h2>
            </div>

            <div className="flex items-center gap-3">
              <button
                type="button"
                onClick={() => setAutoAdvance((v) => !v)}
                aria-label={autoAdvance ? 'Pause workflow stage cycling' : 'Resume workflow stage cycling'}
                className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded border border-white/12 bg-[#0c0e13] hover:border-white/25 text-xs font-mono text-neutral-300 hover:text-white transition-colors touch-manipulation focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-400"
              >
                {autoAdvance && !reducedMotion ? (
                  <>
                    <Pause className="w-3 h-3" aria-hidden="true" />
                    <span>Pause cycle</span>
                  </>
                ) : (
                  <>
                    <Play className="w-3 h-3" aria-hidden="true" />
                    <span>Auto-cycle</span>
                  </>
                )}
              </button>
            </div>
          </div>
        </RevealOnScroll>

        <RevealOnScroll delayMs={60}>
          <div className="rounded-lg border border-white/12 bg-[#0a0c11] overflow-hidden">
            {/* Stepper Selector Strip */}
            <div
              role="tablist"
              aria-label="Deployment workflow stages"
              className="grid grid-cols-2 lg:grid-cols-4 border-b border-white/10 divide-y sm:divide-y-0 sm:divide-x divide-white/10 bg-[#080a0e]"
            >
              {WORKFLOW_STAGES.map((stage, idx) => {
                const active = idx === activeStep;
                return (
                  <button
                    key={stage.step}
                    type="button"
                    role="tab"
                    id={`workflow-tab-${stage.step}`}
                    aria-selected={active}
                    aria-controls="workflow-stage-panel"
                    onClick={() => {
                      setAutoAdvance(false);
                      setActiveStep(idx);
                    }}
                    className={cn(
                      'relative px-4 py-3.5 text-left transition-colors flex items-center gap-3 touch-manipulation focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-emerald-400',
                      active ? 'bg-[#0e1219] text-white' : 'text-neutral-400 hover:text-neutral-200 hover:bg-[#0c0e13]'
                    )}
                  >
                    <span
                      className={cn(
                        'px-2 py-0.5 rounded text-[11px] font-mono font-semibold border shrink-0',
                        active
                          ? 'border-emerald-500/50 bg-emerald-500/15 text-emerald-300'
                          : 'border-white/10 bg-[#0c0e13] text-neutral-500'
                      )}
                    >
                      {stage.step}
                    </span>
                    <span className="text-xs sm:text-sm font-medium truncate">{stage.tabTitle}</span>
                    {active && (
                      <>
                        <span
                          aria-hidden="true"
                          className="absolute inset-x-0 bottom-0 h-0.5 bg-emerald-500/20"
                        />
                        <span
                          key={`wf-bar-${stage.step}-${autoAdvance}`}
                          aria-hidden="true"
                          className={cn(
                            'absolute inset-x-0 bottom-0 h-0.5 bg-emerald-400',
                            autoAdvance && !reducedMotion && 'animate-forge-progress'
                          )}
                          style={{ ['--forge-duration' as string]: '4s' }}
                        />
                      </>
                    )}
                  </button>
                );
              })}
            </div>

            {/* Active Stage Inspector Panel */}
            <div
              id="workflow-stage-panel"
              role="tabpanel"
              aria-labelledby={`workflow-tab-${current.step}`}
              className="p-5 sm:p-8 grid grid-cols-1 lg:grid-cols-12 gap-8 items-center"
            >
              <div className="lg:col-span-7 space-y-4">
                <div className="inline-flex items-center gap-2 text-xs font-mono text-neutral-400">
                  {current.icon}
                  <span>Stage {current.step} of 04</span>
                </div>

                <h3 className="text-xl sm:text-2xl font-semibold text-white tracking-tight">
                  {current.title}
                </h3>

                <p className="text-sm sm:text-[15px] text-neutral-300 leading-relaxed max-w-2xl">
                  {current.description}
                </p>

                <ul className="pt-2 space-y-2">
                  {current.guarantees.map((item) => (
                    <li key={item} className="flex items-start gap-2.5 text-xs sm:text-sm text-neutral-200">
                      <CheckCircle2 className="w-4 h-4 text-emerald-400 shrink-0 mt-0.5" aria-hidden="true" />
                      <span>{item}</span>
                    </li>
                  ))}
                </ul>
              </div>

              {/* Right: Grounded Execution Trace */}
              <div className="lg:col-span-5">
                <div className="rounded-md border border-white/10 bg-[#06070a] overflow-hidden">
                  <div className="flex items-center justify-between px-3.5 py-2 border-b border-white/10 bg-[#0c0e13] text-[11px] font-mono text-neutral-400">
                    <span className="inline-flex items-center gap-2">
                      <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-pulse" aria-hidden="true" />
                      <span>stage://{current.terminalLabel}</span>
                    </span>
                    <span className="text-emerald-300">deterministic</span>
                  </div>
                  <div className="p-4 font-mono text-[11px] sm:text-xs space-y-2.5 text-neutral-200">
                    {current.terminalLines.map((line, i) => (
                      <div
                        key={`${current.step}-${i}`}
                        className={cn(
                          'animate-forge-log break-words leading-relaxed',
                          i === current.terminalLines.length - 1 ? 'text-emerald-300' : 'text-neutral-300'
                        )}
                      >
                        {line}
                        {i === current.terminalLines.length - 1 && (
                          <span
                            aria-hidden="true"
                            className="inline-block w-1.5 h-3.5 ml-1.5 align-middle bg-emerald-400 animate-forge-cursor"
                          />
                        )}
                      </div>
                    ))}
                  </div>
                </div>
              </div>
            </div>
          </div>
        </RevealOnScroll>
      </div>
    </section>
  );
}
