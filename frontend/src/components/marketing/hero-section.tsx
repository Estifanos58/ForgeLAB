'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { ArrowRight, Check, Copy, GitBranch, Info, Lock, ShieldCheck, Terminal } from 'lucide-react';
import { SITE_CONFIG } from '@/lib/config/site';
import { isFullAppMode } from '@/lib/config/deployment-mode';
import { ProductPreview } from './product-preview';

export function HeroSection() {
  const [copied, setCopied] = useState(false);
  const fullApp = isFullAppMode();

  const handleCopyClone = async () => {
    try {
      await navigator.clipboard.writeText(SITE_CONFIG.cloneCommand);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      // Clipboard unavailable
    }
  };

  return (
    <section
      aria-labelledby="hero-heading"
      className="relative z-10 pt-14 pb-20 sm:pt-20 sm:pb-28 overflow-hidden"
    >
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        {/* Hero Copy Block */}
        <div className="text-center max-w-4xl mx-auto space-y-6 mb-12 sm:mb-16">
          {/* Self-hosted / Local-first positioning badge */}
          <div className="animate-forge-enter inline-flex flex-wrap items-center justify-center gap-2 px-3.5 py-1.5 rounded-full border border-emerald-500/25 bg-emerald-500/[0.07] backdrop-blur-md text-[11px] font-mono text-emerald-300">
            <span className="relative flex h-2 w-2" aria-hidden="true">
              <span className="animate-ping absolute inline-flex h-full w-full rounded-full bg-emerald-400 opacity-75" />
              <span className="relative inline-flex rounded-full h-2 w-2 bg-emerald-400" />
            </span>
            <span>Self-Hosted &bull; Local-First Deployment Platform</span>
          </div>

          {/* Headline */}
          <h1
            id="hero-heading"
            className="animate-forge-enter-delay-1 text-4xl sm:text-6xl lg:text-[64px] font-bold tracking-[-0.035em] text-white leading-[1.06]"
          >
            Your deployment platform.{' '}
            <span className="bg-gradient-to-r from-emerald-300 via-cyan-300 to-sky-400 bg-clip-text text-transparent">
              Your infrastructure.
            </span>{' '}
            Your rules.
          </h1>

          {/* Concise product description */}
          <p className="animate-forge-enter-delay-2 text-base sm:text-lg text-neutral-300 leading-relaxed max-w-2xl mx-auto">
            ForgeLAB is a self-hosted Docker deployment control plane you run on your own machine or server. Build from local folders or GitHub, orchestrate multi-service stacks, stream live WebSocket logs, and gate every release behind health checks with automatic rollback.
          </p>

          {/* Hosted website notice */}
          <div className="animate-forge-enter-delay-2 inline-flex items-start sm:items-center gap-2 px-3.5 py-2 rounded-xl border border-white/10 bg-white/[0.03] text-xs text-neutral-400 max-w-2xl mx-auto text-left sm:text-center">
            <Info className="w-4 h-4 text-sky-400 shrink-0 mt-0.5 sm:mt-0" aria-hidden="true" />
            <span>
              <strong className="text-neutral-200 font-medium">Public showcase only:</strong>{' '}
              The backend, database, and Docker engine are not hosted here. Clone the repository to run ForgeLAB on your own infrastructure.
            </span>
          </div>

          {/* Primary & Secondary CTAs */}
          <div className="animate-forge-enter-delay-3 pt-2 flex flex-col sm:flex-row items-center justify-center gap-3">
            <a
              href={SITE_CONFIG.repositoryUrl}
              target="_blank"
              rel="noopener noreferrer"
              className="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-6 py-3 rounded-xl bg-gradient-to-r from-emerald-400 to-cyan-400 text-neutral-950 font-semibold text-sm shadow-[0_0_32px_rgba(16,185,129,0.25)] hover:shadow-[0_0_40px_rgba(16,185,129,0.4)] hover:brightness-105 active:scale-[0.99] transition-all"
            >
              <GitBranch className="w-4 h-4" aria-hidden="true" />
              <span>Clone Repository</span>
            </a>

            <a
              href="#quick-start"
              className="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-6 py-3 rounded-xl border border-white/15 bg-white/[0.04] hover:bg-white/[0.08] hover:border-white/25 text-white font-medium text-sm backdrop-blur-md transition-all group"
            >
              <span>Explore Quick Start</span>
              <ArrowRight className="w-4 h-4 text-neutral-400 group-hover:translate-x-0.5 group-hover:text-white transition-all" aria-hidden="true" />
            </a>
          </div>

          {/* Copyable Clone Snippet */}
          <div className="animate-forge-enter-delay-3 flex flex-col items-center gap-2.5 pt-1">
            <div className="inline-flex items-center gap-2 max-w-full rounded-xl border border-white/10 bg-[#0b0d12]/90 px-3.5 py-2 shadow-lg backdrop-blur-md">
              <Terminal className="w-3.5 h-3.5 text-emerald-400 shrink-0" aria-hidden="true" />
              <code className="text-[11px] sm:text-xs font-mono text-neutral-200 truncate select-all">
                {SITE_CONFIG.cloneCommand}
              </code>
              <button
                type="button"
                onClick={handleCopyClone}
                aria-label="Copy git clone command"
                className="inline-flex items-center gap-1 px-2 py-1 rounded-md border border-white/10 bg-white/[0.05] hover:bg-white/[0.12] text-[11px] font-mono text-neutral-300 hover:text-white transition-colors shrink-0"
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

            {fullApp && (
              <Link
                href="/dashboard"
                className="inline-flex items-center gap-1.5 text-[11px] font-mono text-emerald-400 hover:text-emerald-300 transition-colors"
              >
                <span>Self-hosted instance detected locally &bull; Open Console</span>
                <ArrowRight className="w-3 h-3" aria-hidden="true" />
              </Link>
            )}
          </div>

          {/* Grounded Capabilities Strip */}
          <div className="pt-2 flex flex-wrap items-center justify-center gap-x-6 gap-y-2 text-[11px] font-mono text-neutral-400">
            <span className="inline-flex items-center gap-1.5">
              <ShieldCheck className="w-3.5 h-3.5 text-emerald-400" aria-hidden="true" />
              <span>Zero-downtime rollback invariant</span>
            </span>
            <span className="inline-flex items-center gap-1.5">
              <Lock className="w-3.5 h-3.5 text-sky-400" aria-hidden="true" />
              <span>AES-256-GCM encrypted secrets</span>
            </span>
            <span>Go Control Plane &bull; PostgreSQL 16 &bull; Redis 7 &bull; Docker Engine</span>
          </div>
        </div>

        {/* Animated Product Dashboard Preview */}
        <div className="max-w-6xl mx-auto">
          <ProductPreview />
        </div>
      </div>
    </section>
  );
}
