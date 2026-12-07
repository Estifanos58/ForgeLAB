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
  tabLabel: string;
  apiStatus: 'building' | 'health_checking' | 'running';
  deployNumber: number;
  healthBadge: string;
  healthTarget: string;
  promotionStatus: string;
  rollbackNote: string;
  latencyMs: number;
  cpuSeries: number[];
  memSeries: number[];
  cpuCurrent: number;
  memMb: number;
  logs: Array<{ time: string; phase: string; text: string; tone: 'muted' | 'info' | 'warn' | 'success' }>;
}

const STAGES: PreviewStage[] = [
  {
    id: 'building',
    tabLabel: '1. Build Stream',
    apiStatus: 'building',
    deployNumber: 14,
    healthBadge: 'pending probe',
    healthTarget: 'Building candidate image • #13 remains active',
    promotionStatus: 'Staging release #14 while #13 serves live traffic',
    rollbackNote: 'Invariant: prior healthy container untouched during build',
    latencyMs: 14,
    cpuSeries: [18, 26, 39, 54, 68, 72, 66, 64],
    memSeries: [122, 134, 158, 186, 214, 238, 229, 232],
    cpuCurrent: 64.2,
    memMb: 232,
    logs: [
      { time: '14:08:01', phase: '[source]', text: 'Pinned commit sha:9c3e12f (branch: main) in isolated workspace', tone: 'muted' },
      { time: '14:08:02', phase: '[plan]', text: 'DAG tier 1 [postgres-db, redis-cache] -> tier 2 [api-gateway, frontend-web]', tone: 'info' },
      { time: '14:08:04', phase: '[build]', text: 'Streaming Docker context (pruned 142 .dockerignore paths)', tone: 'info' },
      { time: '14:08:06', phase: '[secrets]', text: 'Injected 4 AES-256-GCM secrets; values masked as [REDACTED]', tone: 'muted' },
      { time: '14:08:07', phase: '[build]', text: 'Compiled Go binary in multi-stage builder (forgelab/api-gateway:14)', tone: 'info' },
    ],
  },
  {
    id: 'health_checking',
    tabLabel: '2. Health Gate',
    apiStatus: 'health_checking',
    deployNumber: 14,
    healthBadge: '2/2 checks OK',
    healthTarget: 'GET 127.0.0.1:10005/health -> 200 OK',
    promotionStatus: 'Readiness verified • Staging TrafficRouter cutover',
    rollbackNote: 'Candidate alias isolated; zero unverified traffic routed',
    latencyMs: 14,
    cpuSeries: [42, 36, 31, 29, 24, 21, 19, 18.6],
    memSeries: [196, 174, 162, 156, 150, 146, 145, 144],
    cpuCurrent: 18.6,
    memMb: 144,
    logs: [
      { time: '14:08:09', phase: '[build]', text: 'Tagged image forgelab/api-gateway:14 (sha256:4a9b…e81c)', tone: 'info' },
      { time: '14:08:10', phase: '[start]', text: 'Bound host port 10005 (10000-60000), CapDrop: ALL, no-new-privileges', tone: 'info' },
      { time: '14:08:11', phase: '[health]', text: 'GET http://127.0.0.1:10005/health -> 200 OK (15ms, attempt 1/10)', tone: 'warn' },
      { time: '14:08:12', phase: '[health]', text: 'GET http://127.0.0.1:10005/health -> 200 OK (14ms, attempt 2/10)', tone: 'warn' },
      { time: '14:08:13', phase: '[health]', text: 'Readiness gate passed (2 consecutive HTTP 200 checks)', tone: 'success' },
    ],
  },
  {
    id: 'running',
    tabLabel: '3. Promoted',
    apiStatus: 'running',
    deployNumber: 14,
    healthBadge: 'healthy • 14ms',
    healthTarget: 'Blue-green TrafficRouter active on /proxy/services/api-gateway',
    promotionStatus: 'Release #14 live • Zero-downtime cutover complete',
    rollbackNote: 'Release #13 preserved for instant or automatic rollback',
    latencyMs: 14,
    cpuSeries: [19, 22, 18, 24, 21, 19, 17, 18.4],
    memSeries: [148, 144, 142, 146, 145, 143, 141, 142],
    cpuCurrent: 18.4,
    memMb: 142,
    logs: [
      { time: '14:08:13', phase: '[health]', text: 'Readiness gate satisfied — promoting candidate slot', tone: 'success' },
      { time: '14:08:14', phase: '[router]', text: 'TrafficRouter blue-green slot switched to release #14 (:10005)', tone: 'info' },
      { time: '14:08:15', phase: '[caddy]', text: 'Caddy HTTPS ingress route verified for api.local.example', tone: 'info' },
      { time: '14:08:15', phase: '[monitor]', text: 'Runtime sampler active (15s TTL) & self-heal watcher armed', tone: 'muted' },
      { time: '14:08:16', phase: '[promote]', text: 'Release #14 serving traffic; release #13 retained for rollback', tone: 'success' },
    ],
  },
  {
    id: 'rollback',
    tabLabel: '4. Auto-Rollback',
    apiStatus: 'running',
    deployNumber: 13,
    healthBadge: 'restored #13',
    healthTarget: 'Release #15 failed probe (503) • #13 verified & active',
    promotionStatus: 'Invariant enforced: failed release #15 never replaced #13',
    rollbackNote: 'Auto-rollback cooldown active (5m) • Audit log persisted',
    latencyMs: 16,
    cpuSeries: [20, 28, 46, 52, 24, 18, 17, 17.1],
    memSeries: [144, 160, 194, 208, 154, 142, 139, 139],
    cpuCurrent: 17.1,
    memMb: 139,
    logs: [
      { time: '14:11:02', phase: '[health]', text: 'Candidate #15 failed GET /health (503 Service Unavailable)', tone: 'warn' },
      { time: '14:11:03', phase: '[guard]', text: 'Crash-loop threshold reached; aborting promotion of release #15', tone: 'warn' },
      { time: '14:11:04', phase: '[rollback]', text: 'VerifyPreviousHealthyContainer: release #13 healthy on :10005', tone: 'info' },
      { time: '14:11:05', phase: '[router]', text: 'Kept TrafficRouter pinned to release #13 with zero dropped requests', tone: 'info' },
      { time: '14:11:06', phase: '[audit]', text: 'Persisted deployment.rollback event (secrets redacted)', tone: 'success' },
    ],
  },
];

const TIER_1_SERVICES = [
  { name: 'postgres-db', runtime: 'PostgreSQL 16', port: 'internal :5432', mode: 'standard' },
  { name: 'redis-cache', runtime: 'Redis 7', port: 'internal :6379', mode: 'standard' },
] as const;

const TIER_2_SERVICES = [
  { name: 'api-gateway', runtime: 'Go 1.26', port: 'host :10005', mode: 'blue_green', dynamic: true },
  { name: 'frontend-web', runtime: 'Next.js 16', port: 'host :10004', mode: 'blue_green', dynamic: false },
] as const;

function buildPolylinePath(values: number[], width: number, height: number, minVal: number, maxVal: number) {
  const padX = 4;
  const padY = 6;
  const w = width - padX * 2;
  const h = height - padY * 2;
  return values.map((v, i) => {
    const x = padX + (i / Math.max(1, values.length - 1)) * w;
    const norm = Math.max(0, Math.min(1, (v - minVal) / Math.max(1, maxVal - minVal)));
    const y = padY + h - norm * h;
    return `${x.toFixed(1)},${y.toFixed(1)}`;
  });
}

export function ProductPreview() {
  const reducedMotion = useReducedMotion();
  const [stageIndex, setStageIndex] = useState<number>(2);
  const [autoPlay, setAutoPlay] = useState<boolean>(true);
  const [visibleLogCount, setVisibleLogCount] = useState<number>(5);
  const [telemetryTick, setTelemetryTick] = useState<number>(0);

  const stage = STAGES[stageIndex];

  useEffect(() => {
    setTelemetryTick(0);
    if (reducedMotion || !autoPlay) {
      setVisibleLogCount(stage.logs.length);
      return;
    }

    setVisibleLogCount(1);
    const timers = [
      setTimeout(() => setVisibleLogCount(2), 380),
      setTimeout(() => setVisibleLogCount(3), 760),
      setTimeout(() => setVisibleLogCount(4), 1140),
      setTimeout(() => setVisibleLogCount(5), 1520),
      setTimeout(() => {
        setStageIndex((prev) => (prev + 1) % STAGES.length);
      }, 4800),
    ];

    const jitter = setInterval(() => {
      setTelemetryTick((t) => (t + 1) % 8);
    }, 900);

    return () => {
      timers.forEach(clearTimeout);
      clearInterval(jitter);
    };
  }, [stageIndex, autoPlay, reducedMotion, stage.logs.length]);

  const cpuJitter = [0, 1.4, -0.8, 2.1, -1.2, 0.9, 1.7, -0.6];
  const memJitter = [0, 4, -2, 6, -3, 3, 5, -1];
  const activeStepShift = autoPlay && !reducedMotion ? telemetryTick : 0;

  const liveCpuSeries = useMemo(() => {
    if (activeStepShift === 0) return stage.cpuSeries;
    return stage.cpuSeries.map((_, idx) => {
      const shiftedIdx = (idx + activeStepShift) % stage.cpuSeries.length;
      const base = stage.cpuSeries[shiftedIdx];
      const delta = cpuJitter[(idx + activeStepShift) % cpuJitter.length];
      return Math.max(12, Math.min(78, +(base + delta).toFixed(1)));
    });
  }, [stage.cpuSeries, activeStepShift]);

  const liveMemSeries = useMemo(() => {
    if (activeStepShift === 0) return stage.memSeries;
    return stage.memSeries.map((_, idx) => {
      const shiftedIdx = (idx + activeStepShift) % stage.memSeries.length;
      const base = stage.memSeries[shiftedIdx];
      const delta = memJitter[(idx + activeStepShift) % memJitter.length];
      return Math.max(115, Math.min(252, base + delta));
    });
  }, [stage.memSeries, activeStepShift]);

  const liveCpuCurrent = liveCpuSeries[liveCpuSeries.length - 1] ?? stage.cpuCurrent;
  const liveMemMb = liveMemSeries[liveMemSeries.length - 1] ?? stage.memMb;

  const cpuPoints = useMemo(() => buildPolylinePath(liveCpuSeries, 260, 72, 10, 80), [liveCpuSeries]);
  const memPoints = useMemo(() => buildPolylinePath(liveMemSeries, 260, 72, 110, 260), [liveMemSeries]);
  const cpuTip = cpuPoints[cpuPoints.length - 1]?.split(',') ?? ['256', '40'];
  const memTip = memPoints[memPoints.length - 1]?.split(',') ?? ['256', '40'];

  return (
    <div className="relative rounded-lg border border-white/15 bg-[#0a0c11] shadow-[0_24px_80px_-24px_rgba(0,0,0,0.9)] overflow-hidden text-left">
      {/* Top Window Chrome & Honest Simulation Notice */}
      <div className="relative flex flex-wrap items-center justify-between gap-2 px-4 py-2 border-b border-white/10 bg-[#080a0e] text-[11px] font-mono">
        {autoPlay && !reducedMotion && (
          <div
            key={`progress-${stage.id}`}
            aria-hidden="true"
            className="absolute inset-x-0 bottom-0 h-[2px] bg-gradient-to-r from-emerald-400 via-cyan-400 to-sky-400 animate-forge-progress"
            style={{ ['--forge-duration' as string]: '4.8s' }}
          />
        )}
        <div className="flex items-center gap-2.5 text-neutral-300 min-w-0">
          <span className="inline-flex items-center gap-1.5 text-emerald-300 shrink-0">
            <span className="relative flex h-2 w-2" aria-hidden="true">
              {autoPlay && !reducedMotion && (
                <span className="animate-ping absolute inline-flex h-full w-full rounded-full bg-emerald-400 opacity-75" />
              )}
              <span className="relative inline-flex rounded-full h-2 w-2 bg-emerald-400" />
            </span>
            <span>Interactive Control Plane Preview</span>
          </span>
          <span className="hidden sm:inline text-neutral-600" aria-hidden="true">|</span>
          <span className="hidden sm:inline text-neutral-400 truncate">
            Sample local instance simulation (not live customer data)
          </span>
        </div>

        <button
          type="button"
          onClick={() => setAutoPlay((p) => !p)}
          aria-label={autoPlay ? 'Pause lifecycle simulation' : 'Play lifecycle simulation'}
          className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded border border-white/10 bg-[#12161e] hover:border-white/25 text-neutral-200 hover:text-white transition-colors touch-manipulation focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-400"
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

      {/* Console Context Header & Lifecycle Stage Selector */}
      <div className="flex flex-col lg:flex-row lg:items-center justify-between gap-3 px-4 sm:px-5 py-3 bg-[#0c0e13] border-b border-white/10 text-xs">
        <div className="flex flex-wrap items-center gap-2.5">
          <div className="flex items-center gap-1.5 font-semibold text-white">
            <span className="font-mono text-neutral-500">projects /</span>
            <span>commerce-stack</span>
          </div>
          <Badge status={stage.apiStatus} />
          <span className="hidden sm:inline-flex items-center gap-1.5 font-mono text-[11px] text-neutral-400 tabular-nums">
            <GitBranch className="w-3 h-3 text-neutral-500" aria-hidden="true" />
            <span>main</span>
            <span className="text-neutral-600" aria-hidden="true">&bull;</span>
            <span>sha:9c3e12f</span>
            <span className="text-neutral-600" aria-hidden="true">&bull;</span>
            <span className="text-neutral-200">release #{stage.deployNumber}</span>
          </span>
        </div>

        <div
          className="flex flex-wrap items-center gap-1.5"
          role="tablist"
          aria-label="Deployment lifecycle simulation stages"
        >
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
                  'px-2.5 py-1 rounded text-[11px] font-mono border transition-colors touch-manipulation focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-400',
                  active
                    ? 'border-emerald-500/50 bg-emerald-500/15 text-emerald-200'
                    : 'border-white/10 bg-[#090b10] text-neutral-400 hover:text-white hover:border-white/25'
                )}
              >
                {item.tabLabel}
              </button>
            );
          })}
        </div>
      </div>

      {/* Main Console Workspace */}
      <div className="grid grid-cols-1 lg:grid-cols-12 divide-y lg:divide-y-0 lg:divide-x divide-white/10 text-xs">
        {/* Left: DAG Tiered Services & Health Gate (5 cols) */}
        <div className="lg:col-span-5 p-4 sm:p-5 space-y-4 bg-[#0b0d12]">
          <div className="flex items-center justify-between text-[11px] font-mono">
            <span className="text-neutral-300 font-medium">Service DAG Topology</span>
            <span className="text-neutral-500">net: forgelab-ingress-net</span>
          </div>

          <div className="space-y-3">
            {/* Tier 1 */}
            <div className="space-y-1.5">
              <div className="text-[10px] font-mono text-neutral-500 flex items-center justify-between">
                <span>Tier 1 &mdash; Backing State</span>
                <span>service_healthy gate</span>
              </div>
              <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-1 gap-1.5">
                {TIER_1_SERVICES.map((svc) => (
                  <div
                    key={svc.name}
                    className="flex items-center justify-between gap-2 px-3 py-2 rounded border border-white/10 bg-[#080a0e]"
                  >
                    <div className="min-w-0">
                      <div className="font-mono font-medium text-neutral-100 truncate">{svc.name}</div>
                      <div className="text-[10px] font-mono text-neutral-400">
                        {svc.runtime} &bull; {svc.port}
                      </div>
                    </div>
                    <Badge status="running" className="shrink-0" />
                  </div>
                ))}
              </div>
            </div>

            {/* Animated DAG Dependency Gate Connector */}
            <div className="flex items-center gap-2 px-2 py-0.5" aria-hidden="true">
              <svg viewBox="0 0 240 16" className="w-full h-4">
                <line x1="12" y1="8" x2="224" y2="8" stroke="rgba(255,255,255,0.08)" strokeWidth="1" />
                <line
                  x1="12"
                  y1="8"
                  x2="224"
                  y2="8"
                  stroke="#34d399"
                  strokeOpacity="0.65"
                  strokeWidth="1.5"
                  className="animate-forge-flow"
                />
                <line
                  x1="12"
                  y1="8"
                  x2="224"
                  y2="8"
                  stroke="#34d399"
                  strokeWidth="2.5"
                  strokeLinecap="round"
                  className="animate-forge-packet"
                />
                <polygon points="222,4 232,8 222,12" fill="#34d399" fillOpacity="0.85" />
              </svg>
              <span className="text-[10px] font-mono text-emerald-400/90 shrink-0">ready</span>
            </div>

            {/* Tier 2 */}
            <div className="space-y-1.5">
              <div className="text-[10px] font-mono text-neutral-500 flex items-center justify-between">
                <span>Tier 2 &mdash; Application &amp; Ingress</span>
                <span>ports 10000&ndash;60000</span>
              </div>
              <div className="space-y-1.5">
                {TIER_2_SERVICES.map((svc) => {
                  const status = svc.dynamic ? stage.apiStatus : 'running';
                  return (
                    <div
                      key={svc.name}
                      className="flex items-center justify-between gap-2 px-3 py-2 rounded border border-white/10 bg-[#080a0e]"
                    >
                      <div className="min-w-0">
                        <div className="flex items-center gap-2">
                          <span className="font-mono font-medium text-white truncate">{svc.name}</span>
                          <span className="px-1.5 py-0.5 rounded bg-white/[0.05] text-[10px] font-mono text-neutral-400">
                            {svc.mode}
                          </span>
                        </div>
                        <div className="text-[10px] font-mono text-neutral-400 mt-0.5">
                          {svc.runtime} &bull; {svc.port}
                        </div>
                      </div>
                      <Badge status={status} className="shrink-0" />
                    </div>
                  );
                })}
              </div>
            </div>
          </div>

          {/* Health Gate & Rollback Invariant */}
          <div className="p-3.5 rounded border border-white/10 bg-[#07080b] space-y-2">
            <div className="flex items-center justify-between gap-2">
              <span className="inline-flex items-center gap-1.5 text-[11px] font-mono text-neutral-200">
                <HeartPulse className="w-3.5 h-3.5 text-emerald-400" aria-hidden="true" />
                <span>Health Gate</span>
              </span>
              <span className="px-2 py-0.5 rounded border border-emerald-500/30 bg-emerald-500/10 text-[10px] font-mono text-emerald-300 tabular-nums">
                {stage.healthBadge}
              </span>
            </div>
            <p className="text-[11px] text-neutral-300 font-mono">{stage.healthTarget}</p>

            <div className="pt-2 border-t border-white/[0.08] space-y-1">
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

        {/* Right: Progressive WebSocket Log Stream & Scaled Telemetry (7 cols) */}
        <div className="lg:col-span-7 flex flex-col divide-y divide-white/10 bg-[#080a0e]">
          {/* Terminal Stream */}
          <div className="flex-1 flex flex-col">
            <div className="flex flex-wrap items-center justify-between gap-2 px-4 py-2.5 border-b border-white/10 bg-[#0c0e13] text-[11px] font-mono">
              <div className="flex items-center gap-2 text-neutral-300">
                <Terminal className="w-3.5 h-3.5 text-emerald-400" aria-hidden="true" />
                <span>ws://deployment:9c3e12f</span>
              </div>
              <span className="inline-flex items-center gap-1.5 text-emerald-300">
                <Shield className="w-3 h-3" aria-hidden="true" />
                <span>AES-256 Redacted</span>
              </span>
            </div>

            <div className="p-4 font-mono text-[11px] sm:text-xs space-y-2.5 bg-[#06070a] min-h-[190px]">
              {stage.logs.slice(0, visibleLogCount).map((line, i) => (
                <div
                  key={`${stage.id}-${i}`}
                  className={cn(
                    'animate-forge-log flex items-start gap-2 leading-relaxed',
                    line.tone === 'success' && 'text-emerald-300',
                    line.tone === 'warn' && 'text-amber-300',
                    line.tone === 'info' && 'text-sky-300',
                    line.tone === 'muted' && 'text-neutral-400'
                  )}
                >
                  <span className="text-neutral-500 shrink-0 select-none tabular-nums">{line.time}</span>
                  <span className="text-neutral-200 shrink-0">{line.phase}</span>
                  <span className="break-words min-w-0">
                    {line.text}
                    {i === visibleLogCount - 1 && (
                      <span
                        aria-hidden="true"
                        className="inline-block w-1.5 h-3.5 ml-1.5 align-middle bg-emerald-400 animate-forge-cursor"
                      />
                    )}
                  </span>
                </div>
              ))}
            </div>
          </div>

          {/* Scaled Runtime Telemetry */}
          <div className="p-4 sm:p-5 bg-[#0a0c11] space-y-3">
            <div className="flex flex-wrap items-center justify-between gap-2 text-[11px] font-mono">
              <div className="inline-flex items-center gap-1.5 text-neutral-200">
                <Activity className="w-3.5 h-3.5 text-sky-400" aria-hidden="true" />
                <span>Container Telemetry (Sampled)</span>
              </div>
              <div className="flex flex-wrap items-center gap-4 text-neutral-400 tabular-nums">
                <span className="inline-flex items-center gap-1.5">
                  <Cpu className="w-3 h-3 text-emerald-400" aria-hidden="true" />
                  <span>CPU:</span>
                  <strong className="text-white">{liveCpuCurrent.toFixed(1)}%</strong>
                </span>
                <span>
                  MEM: <strong className="text-white">{liveMemMb} / 512 MB</strong>
                </span>
                <span>
                  PROBE: <strong className="text-emerald-300">{stage.latencyMs}ms</strong>
                </span>
              </div>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
              {/* CPU Sparkline */}
              <div className="rounded border border-white/10 bg-[#07080b] p-3">
                <div className="flex items-center justify-between text-[10px] font-mono text-neutral-400 mb-2">
                  <span>CPU Utilization (10%&ndash;80% scale)</span>
                  <span className="text-emerald-300 tabular-nums">{liveCpuCurrent.toFixed(1)}%</span>
                </div>
                <svg viewBox="0 0 260 72" className="w-full h-[72px] overflow-visible" role="img" aria-label="Simulated CPU utilization trend">
                  <defs>
                    <linearGradient id="preview-cpu-grad" x1="0" y1="0" x2="0" y2="1">
                      <stop offset="0%" stopColor="#10b981" stopOpacity="0.28" />
                      <stop offset="100%" stopColor="#10b981" stopOpacity="0.02" />
                    </linearGradient>
                  </defs>
                  <line x1="4" y1="18" x2="256" y2="18" stroke="rgba(255,255,255,0.06)" strokeDasharray="3 3" />
                  <line x1="4" y1="44" x2="256" y2="44" stroke="rgba(255,255,255,0.06)" strokeDasharray="3 3" />
                  <polygon
                    points={`4,66 ${cpuPoints.join(' ')} 256,66`}
                    fill="url(#preview-cpu-grad)"
                  />
                  <polyline
                    fill="none"
                    stroke="#34d399"
                    strokeWidth="2"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    points={cpuPoints.join(' ')}
                  />
                  <circle cx={cpuTip[0]} cy={cpuTip[1]} r="6" stroke="#34d399" strokeOpacity="0.6" strokeWidth="1.2" fill="none" className="animate-forge-beacon" />
                  <circle cx={cpuTip[0]} cy={cpuTip[1]} r="2.8" fill="#34d399" />
                </svg>
              </div>

              {/* Memory Sparkline */}
              <div className="rounded border border-white/10 bg-[#07080b] p-3">
                <div className="flex items-center justify-between text-[10px] font-mono text-neutral-400 mb-2">
                  <span>Memory Footprint (110&ndash;260 MB)</span>
                  <span className="text-sky-300 tabular-nums">{liveMemMb} MB</span>
                </div>
                <svg viewBox="0 0 260 72" className="w-full h-[72px] overflow-visible" role="img" aria-label="Simulated memory footprint trend">
                  <defs>
                    <linearGradient id="preview-mem-grad" x1="0" y1="0" x2="0" y2="1">
                      <stop offset="0%" stopColor="#38bdf8" stopOpacity="0.28" />
                      <stop offset="100%" stopColor="#38bdf8" stopOpacity="0.02" />
                    </linearGradient>
                  </defs>
                  <line x1="4" y1="18" x2="256" y2="18" stroke="rgba(255,255,255,0.06)" strokeDasharray="3 3" />
                  <line x1="4" y1="44" x2="256" y2="44" stroke="rgba(255,255,255,0.06)" strokeDasharray="3 3" />
                  <polygon
                    points={`4,66 ${memPoints.join(' ')} 256,66`}
                    fill="url(#preview-mem-grad)"
                  />
                  <polyline
                    fill="none"
                    stroke="#38bdf8"
                    strokeWidth="2"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    points={memPoints.join(' ')}
                  />
                  <circle cx={memTip[0]} cy={memTip[1]} r="6" stroke="#38bdf8" strokeOpacity="0.6" strokeWidth="1.2" fill="none" className="animate-forge-beacon" />
                  <circle cx={memTip[0]} cy={memTip[1]} r="2.8" fill="#38bdf8" />
                </svg>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
