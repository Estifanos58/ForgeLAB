'use client';

import React, { useState } from 'react';
import { ArrowUpRight, Check, Copy, ExternalLink, Server, Terminal } from 'lucide-react';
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
    <div className="rounded-xl border border-white/10 bg-[#0a0c10]/90 overflow-hidden">
      <div className="flex items-center justify-between gap-2 px-4 py-2.5 border-b border-white/10 bg-white/[0.02]">
        <div className="flex items-center gap-2.5 text-xs">
          <span className="px-1.5 py-0.5 rounded bg-emerald-500/15 border border-emerald-500/30 text-[10px] font-mono font-bold text-emerald-300">
            {step}
          </span>
          <span className="font-medium text-white">{title}</span>
        </div>
        <button
          type="button"
          onClick={handleCopy}
          aria-label={`Copy command for ${title}`}
          className="inline-flex items-center gap-1 px-2.5 py-1 rounded-md border border-white/10 bg-white/[0.04] hover:bg-white/[0.1] text-[11px] font-mono text-neutral-300 hover:text-white transition-colors"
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
      <pre className="p-4 font-mono text-xs sm:text-[13px] text-neutral-200 overflow-x-auto leading-relaxed">
        <code>{command}</code>
      </pre>
      {caption && (
        <div className="px-4 py-2 border-t border-white/[0.06] bg-white/[0.015] text-[11px] text-neutral-400">
          {caption}
        </div>
      )}
    </div>
  );
}

export function QuickStartSection() {
  const [shell, setShell] = useState<'unix' | 'powershell'>('unix');

  const envCommand = shell === 'unix' ? 'cp .env.example .env' : 'Copy-Item .env.example .env';

  return (
    <section
      id="quick-start"
      aria-labelledby="quickstart-heading"
      className="relative z-10 py-20 sm:py-28 border-t border-white/10"
    >
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-10 items-start">
          {/* Left Column: Context & Prerequisites */}
          <div className="lg:col-span-5 space-y-6">
            <RevealOnScroll>
              <div className="space-y-3">
                <div className="inline-flex items-center gap-2 text-[11px] font-mono uppercase tracking-wider text-emerald-400">
                  <Terminal className="w-3.5 h-3.5" aria-hidden="true" />
                  <span>Quick Start / Installation</span>
                </div>
                <h2
                  id="quickstart-heading"
                  className="text-2xl sm:text-4xl font-bold tracking-tight text-white"
                >
                  Run the complete stack locally in minutes.
                </h2>
                <p className="text-sm sm:text-base text-neutral-400 leading-relaxed">
                  Clone the repository, copy the environment template, and boot PostgreSQL, Redis, migrations, the Go control plane, Caddy, and the Next.js console with Docker Compose.
                </p>
              </div>
            </RevealOnScroll>

            <RevealOnScroll delayMs={80}>
              <div className="rounded-xl border border-white/10 bg-[#0a0c10]/85 p-5 space-y-4">
                <div className="text-xs font-semibold text-white uppercase tracking-wider font-mono">
                  Prerequisites
                </div>
                <ul className="space-y-2.5 text-xs sm:text-sm text-neutral-300">
                  <li className="flex items-start gap-2.5">
                    <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 mt-1.5 shrink-0" aria-hidden="true" />
                    <span>
                      <strong className="text-white">Docker Engine 24+ &amp; Docker Compose v2+</strong>{' '}
                      (Docker Desktop on Windows/macOS, or Docker Engine on Linux).
                    </span>
                  </li>
                  <li className="flex items-start gap-2.5">
                    <span className="w-1.5 h-1.5 rounded-full bg-sky-400 mt-1.5 shrink-0" aria-hidden="true" />
                    <span>
                      <strong className="text-white">Optional host-native tools:</strong> Go 1.26+ and Node.js 20+ if running the backend directly on the host (Workflow A).
                    </span>
                  </li>
                </ul>

                <div className="pt-3 border-t border-white/10 flex flex-wrap gap-3 text-xs">
                  <a
                    href={SITE_CONFIG.readmeUrl}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="inline-flex items-center gap-1.5 text-emerald-300 hover:text-emerald-200 font-medium transition-colors"
                  >
                    <span>Complete README Configuration</span>
                    <ArrowUpRight className="w-3.5 h-3.5" aria-hidden="true" />
                  </a>
                  <a
                    href={SITE_CONFIG.devGuideUrl}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="inline-flex items-center gap-1.5 text-neutral-400 hover:text-white transition-colors"
                  >
                    <span>Development Guide</span>
                    <ExternalLink className="w-3 h-3" aria-hidden="true" />
                  </a>
                </div>
              </div>
            </RevealOnScroll>
          </div>

          {/* Right Column: Step-by-step Commands */}
          <div className="lg:col-span-7 space-y-4">
            <RevealOnScroll delayMs={60}>
              <CopyCommandBox
                step="01"
                title="Clone the repository"
                command={`git clone https://github.com/Estifanos58/ForgeLAB.git\ncd ForgeLAB`}
              />
            </RevealOnScroll>

            <RevealOnScroll delayMs={110}>
              <div className="space-y-2">
                <div className="flex items-center justify-between px-1">
                  <span className="text-[11px] font-mono text-neutral-400">
                    Environment file shell syntax:
                  </span>
                  <div className="inline-flex rounded-lg border border-white/10 bg-[#0a0c10] p-0.5 text-[11px] font-mono">
                    <button
                      type="button"
                      onClick={() => setShell('unix')}
                      className={cn(
                        'px-2.5 py-1 rounded-md transition-colors',
                        shell === 'unix' ? 'bg-white/10 text-white' : 'text-neutral-400 hover:text-white'
                      )}
                    >
                      macOS / Linux (Bash)
                    </button>
                    <button
                      type="button"
                      onClick={() => setShell('powershell')}
                      className={cn(
                        'px-2.5 py-1 rounded-md transition-colors',
                        shell === 'powershell' ? 'bg-white/10 text-white' : 'text-neutral-400 hover:text-white'
                      )}
                    >
                      Windows PowerShell
                    </button>
                  </div>
                </div>

                <CopyCommandBox
                  step="02"
                  title="Copy the environment template"
                  command={envCommand}
                  caption={
                    shell === 'unix'
                      ? 'Windows PowerShell alternative: Copy-Item .env.example .env'
                      : 'Bash / Linux / macOS equivalent: cp .env.example .env'
                  }
                />
              </div>
            </RevealOnScroll>

            <RevealOnScroll delayMs={160}>
              <CopyCommandBox
                step="03"
                title="Build and start all ForgeLAB services"
                command="docker compose up --build"
                caption="Launches postgres, redis, migrate, backend (:8080), frontend (:3000), and caddy (:80/:443)."
              />
            </RevealOnScroll>

            <RevealOnScroll delayMs={210}>
              <div className="rounded-xl border border-emerald-500/30 bg-emerald-500/[0.06] p-4 sm:p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
                <div className="flex items-start sm:items-center gap-3">
                  <div className="w-9 h-9 rounded-lg border border-emerald-500/30 bg-emerald-500/15 flex items-center justify-center shrink-0">
                    <Server className="w-4 h-4 text-emerald-300" aria-hidden="true" />
                  </div>
                  <div>
                    <div className="text-xs font-semibold text-white">
                      Step 04 &mdash; Open your local ForgeLAB dashboard
                    </div>
                    <p className="text-xs text-neutral-400 mt-0.5">
                      Once containers report healthy, access your self-hosted control plane locally at:
                    </p>
                  </div>
                </div>
                <code className="px-3 py-1.5 rounded-lg border border-emerald-500/40 bg-[#06080b] font-mono text-xs sm:text-sm text-emerald-300 font-semibold shrink-0 select-all">
                  {SITE_CONFIG.localDashboardUrl}
                </code>
              </div>
            </RevealOnScroll>
          </div>
        </div>
      </div>
    </section>
  );
}
