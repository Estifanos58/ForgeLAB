'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { ArrowLeft, Check, Copy, ExternalLink, ServerOff, Terminal } from 'lucide-react';
import { SITE_CONFIG } from '@/lib/config/site';

interface SelfHostedRequiredViewProps {
  section: string;
  routeHint?: string;
}

const SETUP_STEPS = [
  'git clone https://github.com/Estifanos58/ForgeLAB.git',
  'cd ForgeLAB',
  'cp .env.example .env',
  'docker compose up --build',
].join('\n');

export function SelfHostedRequiredView({ section, routeHint }: SelfHostedRequiredViewProps) {
  const [copied, setCopied] = useState(false);

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(SETUP_STEPS);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      // Clipboard unavailable
    }
  };

  return (
    <div className="min-h-screen bg-[#06070a] text-neutral-100 flex flex-col items-center justify-center px-4 py-12 relative overflow-hidden">
      <div
        aria-hidden="true"
        className="pointer-events-none absolute inset-0 bg-[radial-gradient(ellipse_70%_50%_at_50%_0%,rgba(16,185,129,0.08),transparent),radial-gradient(ellipse_50%_40%_at_80%_100%,rgba(59,130,246,0.08),transparent)]"
      />
      <div
        aria-hidden="true"
        className="pointer-events-none absolute inset-0 bg-[linear-gradient(to_right,rgba(255,255,255,0.03)_1px,transparent_1px),linear-gradient(to_bottom,rgba(255,255,255,0.03)_1px,transparent_1px)] bg-[size:36px_36px]"
      />

      <div className="relative z-10 max-w-xl w-full rounded-2xl border border-white/10 bg-[#0d0f14]/90 backdrop-blur-xl p-6 sm:p-8 shadow-2xl space-y-6">
        <div className="flex items-center justify-between gap-3">
          <div className="inline-flex items-center gap-2 px-2.5 py-1 rounded-full border border-emerald-500/30 bg-emerald-500/10 text-[11px] font-mono text-emerald-300">
            <ServerOff className="w-3.5 h-3.5" />
            <span>Public Marketing Mode</span>
          </div>
          {routeHint && (
            <span className="text-[11px] font-mono text-neutral-500">{routeHint}</span>
          )}
        </div>

        <div className="space-y-2.5">
          <h1 className="text-xl sm:text-2xl font-bold text-white tracking-tight">
            {section} runs on your own infrastructure
          </h1>
          <p className="text-sm text-neutral-400 leading-relaxed">
            This public website is the frontend introduction to ForgeLAB only. The Go control plane, PostgreSQL, Redis, Docker Engine integration, and authentication routes are not hosted publicly.
          </p>
          <p className="text-sm text-neutral-400 leading-relaxed">
            Clone the repository and run ForgeLAB on your own computer or server, then open{' '}
            <code className="px-1.5 py-0.5 rounded bg-white/5 border border-white/10 text-emerald-300 text-xs">
              {SITE_CONFIG.localDashboardUrl}
            </code>{' '}
            to access your local console.
          </p>
        </div>

        <div className="rounded-xl border border-white/10 bg-[#08090d] overflow-hidden">
          <div className="flex items-center justify-between px-3.5 py-2 border-b border-white/10 bg-white/[0.02]">
            <div className="flex items-center gap-2 text-xs font-mono text-neutral-400">
              <Terminal className="w-3.5 h-3.5 text-emerald-400" />
              <span>Run ForgeLAB Locally</span>
            </div>
            <button
              type="button"
              onClick={handleCopy}
              className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-md border border-white/10 bg-white/5 hover:bg-white/10 text-[11px] font-mono text-neutral-200 transition-colors"
            >
              {copied ? (
                <>
                  <Check className="w-3 h-3 text-emerald-400" />
                  <span>Copied</span>
                </>
              ) : (
                <>
                  <Copy className="w-3 h-3" />
                  <span>Copy</span>
                </>
              )}
            </button>
          </div>
          <pre className="p-4 text-xs font-mono text-neutral-200 overflow-x-auto leading-relaxed">
            <code>{SETUP_STEPS}</code>
          </pre>
        </div>

        <div className="flex flex-wrap items-center justify-between gap-3 pt-2">
          <div className="flex flex-wrap items-center gap-2.5">
            <Link
              href="/"
              className="inline-flex items-center gap-1.5 px-4 py-2 rounded-lg bg-white text-neutral-950 hover:bg-neutral-200 text-xs sm:text-sm font-semibold transition-colors"
            >
              <ArrowLeft className="w-3.5 h-3.5" />
              <span>Back to Website</span>
            </Link>
            <Link
              href="/#quick-start"
              className="inline-flex items-center gap-1.5 px-4 py-2 rounded-lg border border-white/15 bg-white/5 hover:bg-white/10 text-neutral-200 text-xs sm:text-sm font-medium transition-colors"
            >
              <span>Quick Start Guide</span>
            </Link>
          </div>

          <a
            href={SITE_CONFIG.repositoryUrl}
            target="_blank"
            rel="noopener noreferrer"
            className="inline-flex items-center gap-1.5 text-xs font-mono text-neutral-400 hover:text-white transition-colors"
          >
            <span>GitHub Repository</span>
            <ExternalLink className="w-3.5 h-3.5" />
          </a>
        </div>
      </div>
    </div>
  );
}
