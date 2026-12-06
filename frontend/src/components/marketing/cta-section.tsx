'use client';

import React, { useState } from 'react';
import { ArrowRight, Check, Copy, GitBranch, Terminal } from 'lucide-react';
import { RevealOnScroll } from '@/components/marketing/motion-primitives';
import { SITE_CONFIG } from '@/lib/config/site';

const FULL_ONE_LINER =
  'git clone https://github.com/Estifanos58/ForgeLAB.git && cd ForgeLAB && cp .env.example .env && docker compose up --build';

export function CtaSection() {
  const [copied, setCopied] = useState(false);

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(FULL_ONE_LINER);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      // Clipboard unavailable
    }
  };

  return (
    <section
      aria-labelledby="final-cta-heading"
      className="relative z-10 py-20 sm:py-28 border-t border-white/10"
    >
      <div className="max-w-5xl mx-auto px-4 sm:px-6 lg:px-8">
        <RevealOnScroll>
          <div className="relative rounded-2xl border border-white/15 bg-gradient-to-b from-[#0e131b]/95 to-[#080a0f]/95 p-8 sm:p-12 text-center overflow-hidden shadow-2xl">
            <div
              aria-hidden="true"
              className="pointer-events-none absolute -top-28 left-1/2 -translate-x-1/2 w-[520px] h-[220px] rounded-full bg-gradient-to-r from-emerald-500/20 via-cyan-500/15 to-sky-500/20 blur-[90px]"
            />

            <div className="relative z-10 space-y-5 max-w-2xl mx-auto">
              <div className="inline-flex items-center gap-2 px-3 py-1 rounded-full border border-emerald-500/30 bg-emerald-500/10 text-[11px] font-mono text-emerald-300">
                <span>Own Your Control Plane</span>
              </div>

              <h2
                id="final-cta-heading"
                className="text-2xl sm:text-4xl font-bold tracking-tight text-white"
              >
                Your deployment platform. Your infrastructure. Your rules.
              </h2>

              <p className="text-sm sm:text-base text-neutral-300 leading-relaxed">
                Clone ForgeLAB to run isolated Docker deployments, health-checked rollouts, live WebSocket logs, and automatic rollback directly on your machine or server.
              </p>

              <div className="pt-2 flex flex-col sm:flex-row items-center justify-center gap-3">
                <a
                  href={SITE_CONFIG.repositoryUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-6 py-3 rounded-xl bg-gradient-to-r from-emerald-400 to-cyan-400 text-neutral-950 font-semibold text-sm shadow-[0_0_28px_rgba(16,185,129,0.25)] hover:shadow-[0_0_36px_rgba(16,185,129,0.4)] hover:brightness-105 transition-all"
                >
                  <GitBranch className="w-4 h-4" aria-hidden="true" />
                  <span>Clone Repository</span>
                </a>

                <a
                  href="#quick-start"
                  className="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-6 py-3 rounded-xl border border-white/15 bg-white/[0.04] hover:bg-white/[0.09] text-white font-medium text-sm transition-all group"
                >
                  <span>Quick Start</span>
                  <ArrowRight className="w-4 h-4 text-neutral-400 group-hover:translate-x-0.5 group-hover:text-white transition-all" aria-hidden="true" />
                </a>
              </div>

              <div className="pt-4">
                <div className="inline-flex items-center gap-2 max-w-full rounded-xl border border-white/10 bg-[#06070a]/90 px-3.5 py-2 text-left">
                  <Terminal className="w-3.5 h-3.5 text-emerald-400 shrink-0" aria-hidden="true" />
                  <code className="text-[11px] font-mono text-neutral-300 overflow-x-auto whitespace-nowrap select-all">
                    {FULL_ONE_LINER}
                  </code>
                  <button
                    type="button"
                    onClick={handleCopy}
                    aria-label="Copy full setup command"
                    className="inline-flex items-center gap-1 px-2 py-1 rounded border border-white/10 bg-white/[0.05] hover:bg-white/[0.12] text-[10px] font-mono text-neutral-300 hover:text-white shrink-0 transition-colors"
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
              </div>
            </div>
          </div>
        </RevealOnScroll>
      </div>
    </section>
  );
}
