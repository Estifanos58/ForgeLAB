'use client';

import React, { useEffect, useMemo, useState } from 'react';
import {
  Activity,
  CheckCircle2,
  Cpu,
  GitBranch,
  HeartPulse,
  Pause,
  Play,
  RotateCcw,
  Shield,
  Terminal,
} from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { useReducedMotion } from '@/components/marketing/motion-primitives';
import { cn } from '@/lib/utils/cn';

type PreviewStageId = 'building' | 'health_checking' | 'running' | 'rollback';

interface PreviewStage {
  id: PreviewStageId;
  label: string;
  apiStatus: 'building' | 'health_checking' | 'running';
  deployNumber: number;
  healthBadge: string;
  healthDetail: string;
  promotionStatus: string;
  rollbackNote: string;
  cpuSeries: number[];
  memSeries: number[];
  cpuCurrent: number;
  memMb: number;
  logs: Array<{ time: string; phase: string; text: string; tone: 'muted' | 'info' | 'warn' | 'success' }>;
}

const STAGES: PreviewStage[] = [
  {
    id: 'building',
    label: '1. Build Stream',
    apiStatus: 'building',
    deployNumber: 14,
    healthBadge: 'pending probe',
    healthDetail: 'Candidate image building with .dockerignore pruning',
    promotionStatus: 'Staging release #14 • Previous release #13 serving live traffic',
    rollbackNote: 'Safety invariant: #13 remains untouched until health gate passes',
    cpuSeries: [14, 19, 28, 42, 56, 61, 58, 64],
    memSeries: [118, 124, 146, 178, 210, 224, 218, 232],
    cpuCurrent: 64.2,
    memMb: 232,
    logs: [
      { time: '14:08:01', phase: '[source]', text: 'Pinned commit sha:9c3e12f (branch: main) into isolated workspace', tone: 'muted' },
      { time: '14:08:02', phase: '[plan]', text: 'Resolved DAG tier 1: [postgres-db, redis-cache] → tier 2: [api-gateway, frontend-web]', tone: 'info' },
      { time: '14:08:04', phase: '[build]', text: 'Streaming Docker context (pruned 142 ignored paths) to Docker Engine SDK', tone: 'info' },
      { time: '14:08:07', phase: '[build]', text: 'Injected 4 AES-256-GCM secrets with [REDACTED] log masking', tone: 'muted' },
    ],
  },
  {
    id: 'health_checking',
    label: '2. Health Gate',
    apiStatus: 'health_checking',
    deployNumber: 14,
    healthBadge: 'GET /health • 2/2 OK',
    healthDetail: 'Candidate container bound to port 10005 on forgelab-ingress-net',
    promotionStatus: 'Verifying HTTP readiness before TrafficRouter cutover',
    rollbackNote: 'Candidate alias isolated; zero unverified traffic routed',
    cpuSeries: [22, 26, 31, 29, 25, 22, 19, 18],
    memSeries: [140, 148, 156, 152, 149, 146, 145, 144],
    cpuCurrent: 18.6,
    memMb: 144,
    logs: [
      { time: '14:08:09', phase: '[build]', text: 'Built image forgelab/api-gateway:14 (sha256:4a9b…e81c)', tone: 'info' },
      { time: '14:08:10', phase: '[start]', text: 'Allocated host port 10005 (range 10000–60000), CapDrop: ALL', tone: 'info' },
      { time: '14:08:11', phase: '[health]', text: 'GET http://127.0.0.1:10005/health -> 200 OK (14ms, attempt 1/10)', tone: 'warn' },
      { time: '14:08:13', phase: '[health]', text: 'Readiness verified (2/2 consecutive HTTP 200 checks)', tone: 'success' },
    ],
  },
  {
    id: 'running',
    label: '3. Promoted',
    apiStatus: 'running',
    deployNumber: 14,
    healthBadge: 'healthy (14ms)',
    healthDetail: 'Blue-green TrafficRouter switched to release #14',
    promotionStatus: 'Release #14 promoted • Zero-downtime cutover complete',
    rollbackNote: 'Release #13 image tag preserved for 1-click or auto-rollback',
    cpuSeries: [16, 18, 17, 21, 19, 18, 17, 18],
    memSeries: [138, 140, 142, 145, 143, 142, 141, 142],
    cpuCurrent: 18.4,
    memMb: 142,
    logs: [
      { time: '14:08:13', phase: '[health]', text: 'HTTP readiness gate passed — promoting candidate container', tone: 'success' },
      { time: '14:08:14', phase: '[router]', text: 'TrafficRouter blue-green slot updated for /proxy/services/api-gateway', tone: 'info' },
      { time: '14:08:15', phase: '[monitor]', text: 'Runtime sampler active (15s interval) & self-heal guard armed', tone: 'muted' },
      { time: '14:08:16', phase: '[promote]', text: 'Release #14 live on :10005. Previous release #13 preserved.', tone: 'success' },
    ],
  },
  {
    id: 'rollback',
    label: '4. Auto-Rollback Guard',
    apiStatus: 'running',
    deployNumber: 13,
    healthBadge: 'restored #13',
    healthDetail: 'Simulated crash-loop on #15 aborted • #13 verified & restored',
    promotionStatus: 'Safety invariant enforced: failed release #15 never replaced #13',
    rollbackNote: 'Auto-rollback cooldown active (5m) • Audit log recorded',
    cpuSeries: [19, 24, 38, 18, 17, 16, 16, 17],
    memSeries: [142, 152, 168, 140, 139, 138, 138, 139],
    cpuCurrent: 17.1,
    memMb: 139,
    logs: [
      { time: '14:11:02', phase: '[health]', text: 'Release #15 candidate failed HTTP /health (503 Service Unavailable)', tone: 'warn' },
      { time: '14:11:04', phase: '[guard]', text: 'Aborting promotion — preserving healthy container for release #13', tone: 'warn' },
      { time: '14:11:05', phase: '[rollback]', text: 'Verified prior container forgelab/api-gateway:13 healthy on :10005', tone: 'info' },
      { time: '14:11:06', phase: '[audit]', text: 'Recorded deployment.rollback event; service remains online', tone: 'success' },
    ],
  },
];

const SERVICES = [
  { name: 'frontend-web', runtime: 'Next.js 16', port: ':10004', mode: 'blue_green', status: 'running' },
  { name: 'api-gateway', runtime: 'Go 1.26', port: ':10005', mode: 'blue_green', status: 'dynamic' },
  { name: 'postgres-db', runtime: 'Postgres 16', port: 'internal :5432', mode: 'standard', status: 'running' },
  { name: 'redis-cache', runtime: 'Redis 7', port: 'internal :6379', mode: 'standard', status: 'running' },
] as const;

function buildPolylinePath(values: number[], width: number, height: number, minVal: number, maxVal: number) {
  const pad = 6;
  const w = width - pad * 2;
  const h = height - pad * 2;
  return values.map((v, i) => {
    const x = pad + (i / Math.max(1, values.length - 1)) * w;
    const norm = Math.max(0, Math.min(1, (v - minVal) / Math.max(1, maxVal - minVal)));
    const y = pad + h - norm * h;
    return `${x.toFixed(1)},${y.toFixed(1)}`;
  });
}

export function ProductPreview() {
  const reducedMotion = useReducedMotion();
  const [stageIndex, setStageIndex] = useState<number>(2); // Start on Promoted for immediate clarity
  const [autoPlay, setAutoPlay] = useState<boolean>(true);
  const [visibleLogCount, setVisibleLogCount] = useState<number>(4);

  const stage = STAGES[stageIndex];

  // Auto-advance lifecycle preview unless paused or reduced-motion is preferred
  useEffect(() => {
    if (reducedMotion || !autoPlay) {
      setVisibleLogCount(stage.logs.length);
      return;
    }

    setVisibleLogCount(1);
    const logTimer1 = setTimeout(() => setVisibleLogCount(2), 450);
    const logTimer2 = setTimeout(() => setVisibleLogCount(3), 900);
    const logTimer3 = setTimeout(() => setVisibleLogCount(4), 1350);
    const stageTimer = setTimeout(() => {
      setStageIndex((prev) => (prev + 1) % STAGES.length);
    }, 4400);

    return () => {
      clearTimeout(logTimer1);
      clearTimeout(logTimer2);
      clearTimeout(logTimer3);
      clearTimeout(stageTimer);
    };
  }, [stageIndex, autoPlay, reducedMotion, stage.logs.length]);

  const cpuPoints = useMemo(() => buildPolylinePath(stage.cpuSeries, 260, 76, 0, 80), [stage.cpuSeries]);
  const memPoints = useMemo(() => buildPolylinePath(stage.memSeries, 260, 76, 100, 260), [stage.memSeries]);

  return (
    <div className="relative rounded-2xl border border-white/15 bg-[#0a0c10]/90 backdrop-blur-xl shadow-[0_24px_80px_-20px_rgba(0,0,0,0.85)] overflow-hidden text-left">
      {/* Subtle top edge glow */}
      <div
        aria-hidden="true"
        className="absolute inset-x-0 top-0 h-px bg-gradient-to-r from-transparent via-emerald-400/50 to-transparent"
      />

      {/* Explicit Simulation Disclaimer Bar */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2 px-4 py-2 border-b border-white/10 bg-emerald-500/[0.05] text-[11px] font-mono">
        <div className="flex items-center gap-2 text-emerald-300">
          <span className="w-1.5 h-1.5 rounded-full bg-emerald-400" aria-hidden="true" />
          <span>Illustrative Dashboard Simulation &bull; Sample Local Instance Data (Not Live User Data)</span>
        </div>

        <div className="flex items-center gap-2">
          <button
            type="button"
            onClick={() => setAutoPlay((p) => !p)}
            aria-label={autoPlay ? 'Pause lifecycle simulation' : 'Play lifecycle simulation'}
            className="inline-flex items-center gap-1 px-2 py-0.5 rounded border border-white/10 bg-white/[0.04] hover:bg-white/[0.1] text-neutral-300 hover:text-white transition-colors"
          >
            {autoPlay && !reducedMotion ? (
              <>
                <Pause className="w-3 h-3" aria-hidden="true" />
                <span>Pause</span>
              </>
            ) : (
              <>
                <Play className="w-3 h-3" aria-hidden="true" />
                <span>Simulate</span>
              </>
            )}
          </button>
        </div>
      </div>

      {/* Console Top Header + Interactive Stage Selector */}
      <div className="flex flex-col lg:flex-row lg:items-center justify-between gap-3 px-4 sm:px-5 py-3 bg-white/[0.02] border-b border-white/10 text-xs">
        <div className="flex flex-wrap items-center gap-3">
          <div className="flex items-center gap-1.5 font-semibold text-white">
            <span className="font-mono text-neutral-500">projects /</span>
            <span>commerce-stack</span>
          </div>
          <Badge status={stage.apiStatus} />
          <span className="hidden sm:inline-flex items-center gap-1.5 font-mono text-[11px] text-neutral-400">
            <GitBranch className="w-3 h-3 text-neutral-500" aria-hidden="true" />
            <span>main</span>
            <span className="text-neutral-600">&bull;</span>
            <span>sha:9c3e12f</span>
            <span className="text-neutral-600">&bull;</span>
            <span className="text-neutral-200">deploy #{stage.deployNumber}</span>
          </span>
        </div>

        {/* Interactive Stage Switcher */}
        <div className="flex flex-wrap items-center gap-1.5" role="tablist" aria-label="Deployment lifecycle simulation stages">
          {STAGES.map((item, idx) => {
            const active = idx === stageIndex;
            return (
              <button
                key={item.id}
                type="button"
                role="tab"
                aria-selected={active}
                onClick={() => {
                  setAutoPlay(false);
                  setStageIndex(idx);
                  setVisibleLogCount(item.logs.length);
                }}
                className={cn(
                  'px-2.5 py-1 rounded-md text-[11px] font-mono border transition-all',
                  active
                    ? 'border-emerald-500/40 bg-emerald-500/15 text-emerald-200 shadow-[0_0_12px_rgba(16,185,129,0.18)]'
                    : 'border-white/10 bg-white/[0.02] text-neutral-400 hover:text-white hover:border-white/20'
                )}
              >
                {item.label}
              </button>
            );
          })}
        </div>
      </div>

      {/* Main Console Grid */}
      <div className="grid grid-cols-1 lg:grid-cols-12 divide-y lg:divide-y-0 lg:divide-x divide-white/10 text-xs">
        {/* Left Column: Multi-Service Stack & Health/Promotion Status (5 cols) */}
        <div className="lg:col-span-5 p-4 sm:p-5 space-y-4">
          <div className="flex items-center justify-between">
            <span className="text-[11px] font-mono uppercase tracking-wider text-neutral-400">
              Services (DAG Tiered)
            </span>
            <span className="text-[10px] font-mono text-neutral-500">forgelab-ingress-net</span>
          </div>

          <div className="space-y-2">
            {SERVICES.map((svc) => {
              const svcStatus = svc.status === 'dynamic' ? stage.apiStatus : svc.status;
              return (
                <div
                  key={svc.name}
                  className="flex items-center justify-between gap-2 px-3 py-2 rounded-lg border border-white/10 bg-white/[0.025]"
                >
                  <div className="min-w-0">
                    <div className="flex items-center gap-2">
                      <span className="font-mono font-semibold text-white truncate">{svc.name}</span>
                      <span className="px-1.5 py-0.5 rounded bg-white/[0.05] text-[10px] font-mono text-neutral-400">
                        {svc.mode}
                      </span>
                    </div>
                    <div className="text-[10px] font-mono text-neutral-500 mt-0.5">
                      {svc.runtime} &bull; {svc.port}
                    </div>
                  </div>
                  <Badge status={svcStatus} className="shrink-0" />
                </div>
              );
            })}
          </div>

          {/* Health Check & Promotion / Rollback Card */}
          <div className="p-3.5 rounded-xl border border-white/10 bg-[#07090d] space-y-2.5">
            <div className="flex items-center justify-between gap-2">
              <span className="inline-flex items-center gap-1.5 text-[11px] font-mono text-neutral-300">
                <HeartPulse className="w-3.5 h-3.5 text-emerald-400" aria-hidden="true" />
                <span>Health Gate</span>
              </span>
              <span className="px-2 py-0.5 rounded-full border border-emerald-500/30 bg-emerald-500/10 text-[10px] font-mono text-emerald-300">
                {stage.healthBadge}
              </span>
            </div>
            <p className="text-[11px] text-neutral-400 font-mono">{stage.healthDetail}</p>

            <div className="pt-2 border-t border-white/10 space-y-1">
              <div className="flex items-start gap-1.5 text-[11px] text-emerald-300 font-medium">
                <CheckCircle2 className="w-3.5 h-3.5 shrink-0 mt-0.5" aria-hidden="true" />
                <span>{stage.promotionStatus}</span>
              </div>
              <div className="flex items-start gap-1.5 text-[10px] font-mono text-neutral-400">
                <RotateCcw className="w-3 h-3 shrink-0 mt-0.5 text-sky-400" aria-hidden="true" />
                <span>{stage.rollbackNote}</span>
              </div>
            </div>
          </div>
        </div>

        {/* Right Column: Progressive Terminal Logs + Animated Telemetry Charts (7 cols) */}
        <div className="lg:col-span-7 flex flex-col divide-y divide-white/10">
          {/* Terminal Stream */}
          <div className="flex-1 flex flex-col">
            <div className="flex items-center justify-between px-4 py-2.5 border-b border-white/10 bg-white/[0.02] text-[11px] font-mono">
              <div className="flex items-center gap-2 text-neutral-400">
                <Terminal className="w-3.5 h-3.5 text-emerald-400" aria-hidden="true" />
                <span>ws://deployment:9c3e12f (simulated stream)</span>
              </div>
              <span className="inline-flex items-center gap-1.5 text-emerald-400">
                <Shield className="w-3 h-3" aria-hidden="true" />
                <span>AES-256 Redacted</span>
              </span>
            </div>

            <div className="p-4 font-mono text-[11px] space-y-2 bg-[#06070a] min-h-[164px]">
              {stage.logs.slice(0, visibleLogCount).map((line, i) => (
                <div
                  key={`${stage.id}-${i}`}
                  className={cn(
                    'flex items-start gap-2 transition-opacity duration-300',
                    line.tone === 'success' && 'text-emerald-300',
                    line.tone === 'warn' && 'text-amber-300',
                    line.tone === 'info' && 'text-sky-300',
                    line.tone === 'muted' && 'text-neutral-400'
                  )}
                >
                  <span className="text-neutral-600 shrink-0 select-none">{line.time}</span>
                  <span className="text-neutral-300 shrink-0">{line.phase}</span>
                  <span className="break-words">{line.text}</span>
                </div>
              ))}
            </div>
          </div>

          {/* Resource Metrics & Animated Charts */}
          <div className="p-4 sm:p-5 bg-white/[0.015] space-y-3">
            <div className="flex flex-wrap items-center justify-between gap-2 text-[11px] font-mono">
              <div className="inline-flex items-center gap-1.5 text-neutral-300">
                <Activity className="w-3.5 h-3.5 text-sky-400" aria-hidden="true" />
                <span>Runtime Telemetry (Illustrative)</span>
              </div>
              <div className="flex items-center gap-4 text-neutral-400">
                <span className="inline-flex items-center gap-1.5">
                  <Cpu className="w-3 h-3 text-emerald-400" aria-hidden="true" />
                  <span>CPU:</span>
                  <strong className="text-white tabular-nums">{stage.cpuCurrent.toFixed(1)}%</strong>
                </span>
                <span>
                  MEM: <strong className="text-white tabular-nums">{stage.memMb} / 512 MB</strong>
                </span>
              </div>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
              {/* CPU Sparkline */}
              <div className="rounded-lg border border-white/10 bg-[#07090d] p-2.5">
                <div className="flex items-center justify-between text-[10px] font-mono text-neutral-400 mb-1">
                  <span>CPU Utilization (%)</span>
                  <span className="text-emerald-300 tabular-nums">{stage.cpuCurrent.toFixed(1)}%</span>
                </div>
                <svg viewBox="0 0 260 76" className="w-full h-16 overflow-visible" role="img" aria-label="Simulated CPU utilization trend">
                  <defs>
                    <linearGradient id="preview-cpu-grad" x1="0" y1="0" x2="0" y2="1">
                      <stop offset="0%" stopColor="#10b981" stopOpacity="0.32" />
                      <stop offset="100%" stopColor="#10b981" stopOpacity="0" />
                    </linearGradient>
                  </defs>
                  <line x1="6" y1="38" x2="254" y2="38" stroke="rgba(255,255,255,0.06)" strokeDasharray="3 3" />
                  <polygon
                    points={`6,70 ${cpuPoints.join(' ')} 254,70`}
                    fill="url(#preview-cpu-grad)"
                  />
                  <polyline
                    fill="none"
                    stroke="#34d399"
                    strokeWidth="2"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    points={cpuPoints.join(' ')}
                    className="transition-all duration-500"
                  />
                </svg>
              </div>

              {/* Memory Sparkline */}
              <div className="rounded-lg border border-white/10 bg-[#07090d] p-2.5">
                <div className="flex items-center justify-between text-[10px] font-mono text-neutral-400 mb-1">
                  <span>Memory Footprint (MB)</span>
                  <span className="text-sky-300 tabular-nums">{stage.memMb} MB</span>
                </div>
                <svg viewBox="0 0 260 76" className="w-full h-16 overflow-visible" role="img" aria-label="Simulated memory footprint trend">
                  <defs>
                    <linearGradient id="preview-mem-grad" x1="0" y1="0" x2="0" y2="1">
                      <stop offset="0%" stopColor="#38bdf8" stopOpacity="0.3" />
                      <stop offset="100%" stopColor="#38bdf8" stopOpacity="0" />
                    </linearGradient>
                  </defs>
                  <line x1="6" y1="38" x2="254" y2="38" stroke="rgba(255,255,255,0.06)" strokeDasharray="3 3" />
                  <polygon
                    points={`6,70 ${memPoints.join(' ')} 254,70`}
                    fill="url(#preview-mem-grad)"
                  />
                  <polyline
                    fill="none"
                    stroke="#38bdf8"
                    strokeWidth="2"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    points={memPoints.join(' ')}
                    className="transition-all duration-500"
                  />
                </svg>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
