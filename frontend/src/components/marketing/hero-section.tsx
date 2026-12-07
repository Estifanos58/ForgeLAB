'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { Check, Copy, GitBranch, Terminal } from 'lucide-react';
import { SITE_CONFIG } from '@/lib/config/site';
import { isFullAppMode } from '@/lib/config/deployment-mode';
import { ProductPreview } from './product-preview';

const RUNTIME_SPECS = [
  { label: 'Control Plane', value: 'Go 1.26 (chi REST + WebSocket)' },
  { label: 'State & Queue', value: 'PostgreSQL 16 + Redis 7' },
  { label: 'Runtime Engine', value: 'Docker SDK (CapDrop: ALL)' },
  { label: 'Ingress & Share', value: 'Caddy TLS + Cloudflare / Yamux' },
] as const;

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
      className="relative z-10 pt-10 pb-16 sm:pt-14 sm:pb-24"
    >
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 space-y-10 sm:space-y-12">
        {/* Asymmetric Split Editorial Hero Header */}
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-8 lg:gap-10 items-end">
          {/* Left Column: Core Positioning & Actions */}
          <div className="lg:col-span-7 space-y-5">
            <div className="animate-forge-enter flex flex-wrap items-center gap-x-2.5 gap-y-1 text-xs font-mono text-emerald-300">
              <span className="inline-flex items-center gap-2">
                <span className="inline-block w-2 h-2 rounded-[2px] bg-emerald-400 shrink-0" aria-hidden="true" />
                <span>Self-Hosted Deployment Platform</span>
              </span>
              <span className="hidden sm:inline text-neutral-600" aria-hidden="true">/</span>
              <span className="hidden sm:inline text-neutral-400">Local-First Control Plane</span>
            </div>

            <h1
              id="hero-heading"
              className="animate-forge-enter-delay-1 text-[34px] sm:text-5xl lg:text-[54px] font-bold tracking-[-0.035em] text-[#F4F6F8] leading-[1.05] [text-wrap:balance]"
            >
              Your deployment platform. Your infrastructure. Your rules.
            </h1>

            <p className="animate-forge-enter-delay-2 text-[15px] sm:text-[17px] text-neutral-300 leading-[1.6] max-w-2xl">
              ForgeLAB is a single control-plane deployment platform you run on your own machine or server. Build from local directories or GitHub, orchestrate multi-service DAG stacks, stream live WebSocket logs, and gate every release behind health checks with automatic rollback.
            </p>

            <div className="animate-forge-enter-delay-3 pt-1 flex flex-col sm:flex-row sm:items-center gap-3">
              <a
                href={SITE_CONFIG.repositoryUrl}
                target="_blank"
                rel="noopener noreferrer"
                className="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-5 py-2.5 rounded-md bg-emerald-400 hover:bg-emerald-300 text-neutral-950 font-semibold text-sm transition-[background-color,transform] hover:-translate-y-0.5 touch-manipulation focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-300 focus-visible:ring-offset-2 focus-visible:ring-offset-[#07080b]"
              >
                <GitBranch className="w-4 h-4" aria-hidden="true" />
                <span>Clone Repository</span>
              </a>

              <a
                href="#quick-start"
                className="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-5 py-2.5 rounded-md border border-white/15 bg-[#0c0e13] hover:border-white/30 hover:bg-[#12161e] text-[#F4F6F8] font-medium text-sm transition-[background-color,border-color,transform] hover:-translate-y-0.5 touch-manipulation focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-400"
              >
                <span>Quick Start Guide</span>
              </a>

              {fullApp && (
                <Link
                  href="/dashboard"
                  className="inline-flex items-center justify-center gap-1.5 px-3 py-2 text-xs font-mono text-emerald-300 hover:text-emerald-200 underline underline-offset-4 decoration-emerald-500/40 transition-colors"
                >
                  <span>Open Local Console</span>
                </Link>
              )}
            </div>
          </div>

          {/* Right Column: Clone Command & Runtime Stack Specification */}
          <div className="lg:col-span-5 animate-forge-enter-delay-2">
            <div className="relative rounded-lg border border-white/12 bg-[#0c0e13] overflow-hidden shadow-[0_16px_48px_-16px_rgba(0,0,0,0.75)]">
              <div
                aria-hidden="true"
                className="pointer-events-none absolute top-0 left-0 w-2/5 h-px bg-gradient-to-r from-transparent via-emerald-400 to-transparent animate-forge-beam"
              />
              {/* Clone Command Bar */}
              <div className="flex items-center justify-between gap-2 px-3.5 py-2.5 border-b border-white/10 bg-[#090b10]">
                <div className="inline-flex items-center gap-2 text-[11px] font-mono text-neutral-400">
                  <Terminal className="w-3.5 h-3.5 text-emerald-400" aria-hidden="true" />
                  <span>Obtain via Git</span>
                </div>
                <button
                  type="button"
                  onClick={handleCopyClone}
                  aria-label="Copy git clone command"
                  className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded border border-white/10 bg-[#12161e] hover:border-white/25 text-[11px] font-mono text-neutral-200 hover:text-white transition-colors touch-manipulation focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-400"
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

              <div className="px-3.5 py-2.5 border-b border-white/10 bg-[#07080b]">
                <code className="block font-mono text-[11px] sm:text-xs text-emerald-300 break-all sm:break-normal select-all">
                  {SITE_CONFIG.cloneCommand}
                  <span
                    aria-hidden="true"
                    className="inline-block w-1.5 h-3.5 ml-1.5 align-middle bg-emerald-400 animate-forge-cursor"
                  />
                </code>
              </div>

              <span className="sr-only" aria-live="polite">
                {copied ? 'Git clone command copied to clipboard.' : ''}
              </span>

              {/* Grounded Stack Specs */}
              <dl className="divide-y divide-white/[0.06] text-xs">
                {RUNTIME_SPECS.map((item) => (
                  <div
                    key={item.label}
                    className="flex items-center justify-between gap-3 px-3.5 py-2"
                  >
                    <dt className="font-mono text-[11px] text-neutral-400 shrink-0">
                      {item.label}
                    </dt>
                    <dd className="font-mono text-[11px] text-neutral-200 text-right truncate">
                      {item.value}
                    </dd>
                  </div>
                ))}
              </dl>

              {/* Public Showcase Notice */}
              <div className="px-3.5 py-2 border-t border-white/10 bg-[#090b10] text-[11px] text-neutral-400 leading-snug">
                <span className="text-sky-300 font-mono">Public showcase:</span>{' '}
                No backend or Docker daemon runs on this site. Clone to run locally.
              </div>
            </div>
          </div>
        </div>

        {/* Product Control Plane Preview */}
        <ProductPreview />
      </div>
    </section>
  );
}
