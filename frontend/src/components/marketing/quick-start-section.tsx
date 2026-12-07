'use client';

import React, { useState } from 'react';
import { ArrowUpRight, Check, Copy, Server, Terminal } from 'lucide-react';
import { RevealOnScroll } from '@/components/marketing/motion-primitives';
import { SITE_CONFIG } from '@/lib/config/site';
import { cn } from '@/lib/utils/cn';

function CopyCommandBox({
  step,
  title,
  command,
  caption,
}: {
  step: string;
  title: string;
  command: string;
  caption?: string;
}) {
  const [copied, setCopied] = useState(false);

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(command);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      // Clipboard unavailable
    }
  };

  return (
    <div className="rounded-lg border border-white/12 bg-[#0a0c11] overflow-hidden">
      <div className="flex items-center justify-between gap-2 px-4 py-2.5 border-b border-white/10 bg-[#0c0e13]">
        <div className="flex items-center gap-2.5 text-xs min-w-0">
          <span className="px-1.5 py-0.5 rounded bg-emerald-500/15 border border-emerald-500/35 text-[11px] font-mono font-semibold text-emerald-300 shrink-0">
            {step}
          </span>
          <span className="font-medium text-white truncate">{title}</span>
        </div>
        <button
          type="button"
          onClick={handleCopy}
          aria-label={`Copy command for ${title}`}
          className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded border border-white/10 bg-[#12161e] hover:border-white/25 text-[11px] font-mono text-neutral-200 hover:text-white transition-colors shrink-0 touch-manipulation focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-400"
        >
          {copied ? (
            <>
              <Check className="w-3 h-3 text-emerald-400" aria-hidden="true" />
              <span className="text-emerald-300">Copied</span>
            </>
          ) : (
            <>
              <Copy className="w-3 h-3" aria-hidden="true" />
              <span>Copy</span>
            </>
          )}
        </button>
      </div>
      <pre className="p-4 font-mono text-[11px] sm:text-[13px] text-neutral-200 overflow-x-auto whitespace-pre leading-relaxed bg-[#07080b]">
        <code>{command}</code>
      </pre>
      {caption && (
        <div className="px-4 py-2 border-t border-white/[0.06] bg-[#0a0c11] text-[11px] text-neutral-400">
          {caption}
        </div>
      )}
      <span className="sr-only" aria-live="polite">
        {copied ? `${title} command copied to clipboard.` : ''}
      </span>
    </div>
  );
}

export function QuickStartSection() {
  const [workflow, setWorkflow] = useState<'compose' | 'host'>('compose');
  const [shell, setShell] = useState<'unix' | 'powershell'>('unix');

  const envCommand = shell === 'unix' ? 'cp .env.example .env' : 'Copy-Item .env.example .env';

  return (
    <section
      id="quick-start"
      aria-labelledby="quickstart-heading"
      className="relative z-10 scroll-mt-20 py-20 sm:py-24 border-t border-white/10"
    >
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-10 lg:gap-12 items-start">
          {/* Left Sticky Column: Context & Prerequisites */}
          <div className="lg:col-span-5 lg:sticky lg:top-24 space-y-6">
            <RevealOnScroll>
              <div className="space-y-3">
                <div className="inline-flex items-center gap-2 text-xs font-mono text-emerald-400">
                  <Terminal className="w-3.5 h-3.5" aria-hidden="true" />
                  <span>04 / Quick Start</span>
                </div>
                <h2
                  id="quickstart-heading"
                  className="text-2xl sm:text-4xl font-bold tracking-[-0.025em] text-[#F4F6F8] [text-wrap:balance]"
                >
                  Run the complete stack locally in minutes.
                </h2>
                <p className="text-sm sm:text-[15px] text-neutral-300 leading-relaxed">
                  Clone the repository, copy the environment template, and boot PostgreSQL, Redis, migrations, the Go control plane, Caddy, and the Next.js console.
                </p>
              </div>
            </RevealOnScroll>

            <RevealOnScroll delayMs={60}>
              <div className="rounded-lg border border-white/12 bg-[#0c0e13] p-5 space-y-4">
                <div className="text-xs font-mono font-semibold text-neutral-200">
                  Prerequisites
                </div>
                <ul className="space-y-2.5 text-xs sm:text-sm text-neutral-300">
                  <li className="flex items-start gap-2.5">
                    <span className="w-1.5 h-1.5 rounded-[2px] bg-emerald-400 mt-1.5 shrink-0" aria-hidden="true" />
                    <span>
                      <strong className="text-white">Docker Engine 24+ &amp; Compose v2+</strong>{' '}
                      (Docker Desktop on Windows/macOS, or Docker Engine on Linux).
                    </span>
                  </li>
                  <li className="flex items-start gap-2.5">
                    <span className="w-1.5 h-1.5 rounded-[2px] bg-sky-400 mt-1.5 shrink-0" aria-hidden="true" />
                    <span>
                      <strong className="text-white">Host-native development (Workflow A):</strong> Go 1.26+ and Node.js 20+ when running backend and frontend directly on the host.
                    </span>
                  </li>
                </ul>

                <div className="pt-3 border-t border-white/10 flex flex-wrap gap-x-5 gap-y-2 text-xs">
                  <a
                    href={SITE_CONFIG.readmeUrl}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="inline-flex items-center gap-1 text-emerald-300 hover:text-emerald-200 font-medium transition-colors"
                  >
                    <span>README Configuration</span>
                    <ArrowUpRight className="w-3.5 h-3.5" aria-hidden="true" />
                  </a>
                  <a
                    href={SITE_CONFIG.devGuideUrl}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="inline-flex items-center gap-1 text-neutral-300 hover:text-white transition-colors"
                  >
                    <span>Development Environment</span>
                    <ArrowUpRight className="w-3.5 h-3.5" aria-hidden="true" />
                  </a>
                  <a
                    href={SITE_CONFIG.securityUrl}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="inline-flex items-center gap-1 text-neutral-400 hover:text-white transition-colors"
                  >
                    <span>Security Policy</span>
                    <ArrowUpRight className="w-3.5 h-3.5" aria-hidden="true" />
                  </a>
                </div>
              </div>
            </RevealOnScroll>
          </div>

          {/* Right Column: Interactive Runbook */}
          <div className="lg:col-span-7 space-y-4">
            {/* Workflow & Shell Controls */}
            <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-1">
              <div
                className="inline-flex rounded-md border border-white/12 bg-[#0c0e13] p-0.5 text-xs font-mono self-start"
                role="tablist"
                aria-label="Installation workflow"
              >
                <button
                  type="button"
                  role="tab"
                  aria-selected={workflow === 'compose'}
                  onClick={() => setWorkflow('compose')}
                  className={cn(
                    'px-3 py-1.5 rounded transition-colors whitespace-nowrap touch-manipulation focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-400',
                    workflow === 'compose'
                      ? 'bg-emerald-500/15 text-emerald-200 border border-emerald-500/35'
                      : 'text-neutral-400 hover:text-white border border-transparent'
                  )}
                >
                  Docker Compose
                </button>
                <button
                  type="button"
                  role="tab"
                  aria-selected={workflow === 'host'}
                  onClick={() => setWorkflow('host')}
                  className={cn(
                    'px-3 py-1.5 rounded transition-colors whitespace-nowrap touch-manipulation focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-400',
                    workflow === 'host'
                      ? 'bg-emerald-500/15 text-emerald-200 border border-emerald-500/35'
                      : 'text-neutral-400 hover:text-white border border-transparent'
                  )}
                >
                  Host-Native Dev
                </button>
              </div>

              <div className="inline-flex rounded-md border border-white/12 bg-[#0c0e13] p-0.5 text-[11px] font-mono self-start">
                <button
                  type="button"
                  onClick={() => setShell('unix')}
                  aria-pressed={shell === 'unix'}
                  className={cn(
                    'px-2.5 py-1.5 rounded transition-colors whitespace-nowrap touch-manipulation focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-400',
                    shell === 'unix' ? 'bg-white/10 text-white' : 'text-neutral-400 hover:text-white'
                  )}
                >
                  Bash
                </button>
                <button
                  type="button"
                  onClick={() => setShell('powershell')}
                  aria-pressed={shell === 'powershell'}
                  className={cn(
                    'px-2.5 py-1.5 rounded transition-colors whitespace-nowrap touch-manipulation focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-400',
                    shell === 'powershell' ? 'bg-white/10 text-white' : 'text-neutral-400 hover:text-white'
                  )}
                >
                  PowerShell
                </button>
              </div>
            </div>

            <CopyCommandBox
              step="01"
              title="Clone the repository"
              command={`git clone https://github.com/Estifanos58/ForgeLAB.git\ncd ForgeLAB`}
            />

            <CopyCommandBox
              step="02"
              title="Copy the environment template"
              command={envCommand}
              caption={
                shell === 'unix'
                  ? 'Windows PowerShell equivalent: Copy-Item .env.example .env'
                  : 'Bash / Linux / macOS equivalent: cp .env.example .env'
              }
            />

            {workflow === 'compose' ? (
              <CopyCommandBox
                step="03"
                title="Build and start all ForgeLAB services"
                command="docker compose up --build"
                caption="Boots postgres, redis, migrate, backend (:8080), frontend (:3000), and caddy (:80/:443)."
              />
            ) : (
              <CopyCommandBox
                step="03"
                title="Start backing DBs, migrate, and run host services"
                command={`docker compose up -d postgres redis\ncd backend && go run cmd/migrate/main.go up && go run cmd/server/main.go\n# In a separate terminal:\ncd frontend && npm install && npm run dev`}
                caption="Recommended for local source-tree access on Windows, macOS, or Linux (Workflow A)."
              />
            )}

            <div className="rounded-lg border border-emerald-500/30 bg-emerald-500/[0.05] p-4 sm:p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
              <div className="flex items-start sm:items-center gap-3">
                <div className="w-9 h-9 rounded border border-emerald-500/30 bg-emerald-500/12 flex items-center justify-center shrink-0">
                  <Server className="w-4 h-4 text-emerald-300" aria-hidden="true" />
                </div>
                <div>
                  <div className="text-xs font-semibold text-white">
                    Step 04 &mdash; Open your local ForgeLAB dashboard
                  </div>
                  <p className="text-xs text-neutral-300 mt-0.5">
                    Once services report healthy, open your self-hosted control plane locally:
                  </p>
                </div>
              </div>
              <code className="px-3 py-1.5 rounded border border-emerald-500/40 bg-[#07080b] font-mono text-xs sm:text-sm text-emerald-300 font-semibold shrink-0 select-all">
                {SITE_CONFIG.localDashboardUrl}
              </code>
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}
