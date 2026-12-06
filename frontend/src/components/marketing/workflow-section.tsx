'use client';

import React, { useEffect, useState } from 'react';
import { Activity, GitBranch, Layers, ShieldCheck } from 'lucide-react';
import { RevealOnScroll, useReducedMotion } from '@/components/marketing/motion-primitives';
import { cn } from '@/lib/utils/cn';

const WORKFLOW_STAGES = [
  {
    step: '01',
    title: 'Connect your repository',
    description:
      'Pick a local folder via the desktop Local Agent, point to a validated host directory, upload a source archive, or import from GitHub.',
    detail: 'Sources: Local Agent • Host Path • Archive • GitHub SHA',
    icon: <GitBranch className="w-4 h-4 text-emerald-400" aria-hidden="true" />,
  },
  {
    step: '02',
    title: 'Analyze and build your application',
    description:
      'ForgeLAB inspects Compose files and runtimes, builds dependency DAG tiers, lets you review the deployment plan, and streams Docker builds.',
    detail: 'Build: Direct .dockerignore-pruned streaming + BuildKit',
    icon: <Layers className="w-4 h-4 text-sky-400" aria-hidden="true" />,
  },
  {
    step: '03',
    title: 'Deploy and verify health',
    description:
      'Containers start with CapDrop ALL on dynamic host ports (10000–60000). Traffic promotes only after HTTP, TCP, or Docker probes pass.',
    detail: 'Gate: Candidate alias isolated until readiness succeeds',
    icon: <ShieldCheck className="w-4 h-4 text-emerald-400" aria-hidden="true" />,
  },
  {
    step: '04',
    title: 'Monitor, manage, and recover releases',
    description:
      'Stream scoped WebSocket logs, watch historical CPU/memory metrics, back up volumes, share previews, or roll back to preserved containers.',
    detail: 'Guard: Self-heal restarts + automatic rollback safety',
    icon: <Activity className="w-4 h-4 text-sky-400" aria-hidden="true" />,
  },
] as const;

export function WorkflowSection() {
  const reducedMotion = useReducedMotion();
  const [activeStep, setActiveStep] = useState(0);

  useEffect(() => {
    if (reducedMotion) return;
    const timer = setInterval(() => {
      setActiveStep((prev) => (prev + 1) % WORKFLOW_STAGES.length);
    }, 3200);
    return () => clearInterval(timer);
  }, [reducedMotion]);

  return (
    <section
      id="how-it-works"
      aria-labelledby="workflow-heading"
      className="relative z-10 py-20 sm:py-28 border-t border-white/10"
    >
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <RevealOnScroll>
          <div className="max-w-3xl mb-12 space-y-3">
            <div className="inline-flex items-center gap-2 text-[11px] font-mono uppercase tracking-wider text-sky-400">
              <Layers className="w-3.5 h-3.5" aria-hidden="true" />
              <span>How It Works</span>
            </div>
            <h2
              id="workflow-heading"
              className="text-2xl sm:text-4xl font-bold tracking-tight text-white"
            >
              Four deterministic stages from source to verified release.
            </h2>
            <p className="text-sm sm:text-base text-neutral-400 leading-relaxed">
              Every deployment follows the same verifiable pipeline—preventing broken builds from interrupting healthy running services.
            </p>
          </div>
        </RevealOnScroll>

        {/* Animated Pipeline Connector Strip (Desktop) */}
        <div className="hidden lg:block relative mb-4 px-12" aria-hidden="true">
          <div className="h-px w-full bg-white/10 relative">
            <div
              className="h-0.5 bg-gradient-to-r from-emerald-400 via-cyan-400 to-sky-400 transition-all duration-700"
              style={{ width: `${((activeStep + 1) / WORKFLOW_STAGES.length) * 100}%` }}
            />
          </div>
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
          {WORKFLOW_STAGES.map((stage, idx) => {
            const isActive = idx === activeStep;
            return (
              <RevealOnScroll key={stage.step} delayMs={idx * 70}>
                <button
                  type="button"
                  onClick={() => setActiveStep(idx)}
                  aria-pressed={isActive}
                  className={cn(
                    'w-full h-full text-left rounded-xl border p-5 transition-all duration-300 flex flex-col justify-between gap-5 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-400',
                    isActive
                      ? 'border-emerald-500/45 bg-gradient-to-b from-emerald-500/[0.08] to-[#0a0c10] shadow-[0_0_28px_rgba(16,185,129,0.12)]'
                      : 'border-white/10 bg-[#0a0c10]/80 hover:border-white/20 hover:bg-[#0e1218]'
                  )}
                >
                  <div className="space-y-3">
                    <div className="flex items-center justify-between">
                      <span
                        className={cn(
                          'text-xs font-mono font-bold px-2 py-0.5 rounded border',
                          isActive
                            ? 'border-emerald-500/40 bg-emerald-500/15 text-emerald-300'
                            : 'border-white/10 bg-white/[0.03] text-neutral-400'
                        )}
                      >
                        {stage.step}
                      </span>
                      <div className="w-8 h-8 rounded-lg border border-white/10 bg-white/[0.04] flex items-center justify-center">
                        {stage.icon}
                      </div>
                    </div>

                    <h3 className="text-sm sm:text-base font-semibold text-white tracking-tight">
                      {stage.title}
                    </h3>
                    <p className="text-xs sm:text-sm text-neutral-400 leading-relaxed">
                      {stage.description}
                    </p>
                  </div>

                  <div className="pt-3 border-t border-white/10 text-[10px] font-mono text-neutral-400">
                    {stage.detail}
                  </div>
                </button>
              </RevealOnScroll>
            );
          })}
        </div>
      </div>
    </section>
  );
}
