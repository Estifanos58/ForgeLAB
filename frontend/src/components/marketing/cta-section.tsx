'use client';

import React, { useState } from 'react';
import { ArrowUpRight, Check, Copy, GitBranch, Terminal } from 'lucide-react';
import { RevealOnScroll } from '@/components/marketing/motion-primitives';
import { SITE_CONFIG } from '@/lib/config/site';

const SETUP_LINES = [
  'git clone https://github.com/Estifanos58/ForgeLAB.git',
  'cd ForgeLAB',
  'cp .env.example .env',
  'docker compose up --build',
];

const FULL_ONE_LINER = SETUP_LINES.join(' && ');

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
      className="relative z-10 py-16 sm:py-24 border-t border-white/10"
    >
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <RevealOnScroll>
          <div className="relative rounded-lg border border-white/12 bg-[#0b0d13] p-6 sm:p-10 lg:p-12 grid grid-cols-1 lg:grid-cols-12 gap-8 lg:gap-10 items-center overflow-hidden">
            <div
              aria-hidden="true"
              className="pointer-events-none absolute top-0 left-0 w-1/3 h-px bg-gradient-to-r from-transparent via-emerald-400 to-transparent animate-forge-beam"
            />
            {/* Left Copy */}
            <div className="lg:col-span-7 space-y-4">
              <div className="text-xs font-mono text-emerald-400">
                Own Your Control Plane
              </div>
              <h2
                id="final-cta-heading"
                className="text-2xl sm:text-4xl font-bold tracking-[-0.025em] text-[#F4F6F8] [text-wrap:balance]"
              >
                Deploy on hardware you control.
              </h2>
              <p className="text-sm sm:text-[15px] text-neutral-300 leading-relaxed max-w-xl">
                Clone ForgeLAB to run isolated Docker builds, health-gated releases, live WebSocket log streams, and automatic rollback directly on your machine or server.
              </p>

              <div className="pt-2 flex flex-col sm:flex-row sm:items-center gap-3">
                <a
                  href={SITE_CONFIG.repositoryUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-5 py-2.5 rounded-md bg-emerald-400 hover:bg-emerald-300 text-neutral-950 font-semibold text-sm transition-colors touch-manipulation focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-300"
                >
                  <GitBranch className="w-4 h-4" aria-hidden="true" />
                  <span>Clone Repository</span>
                </a>

                <a
                  href={SITE_CONFIG.docsUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="w-full sm:w-auto inline-flex items-center justify-center gap-1.5 px-5 py-2.5 rounded-md border border-white/15 bg-[#07080b] hover:border-white/30 text-[#F4F6F8] font-medium text-sm transition-colors touch-manipulation focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-400"
                >
                  <span>Engineering Docs</span>
                  <ArrowUpRight className="w-4 h-4 text-neutral-400" aria-hidden="true" />
                </a>
              </div>
            </div>

            {/* Right Clean Multi-Line Terminal Block (Zero Clipping) */}
            <div className="lg:col-span-5">
              <div className="rounded-md border border-white/12 bg-[#07080b] overflow-hidden">
                <div className="flex items-center justify-between gap-2 px-3.5 py-2.5 border-b border-white/10 bg-[#0c0e13]">
                  <div className="inline-flex items-center gap-2 text-[11px] font-mono text-neutral-300">
                    <Terminal className="w-3.5 h-3.5 text-emerald-400" aria-hidden="true" />
                    <span>Complete Setup</span>
                  </div>
                  <button
                    type="button"
                    onClick={handleCopy}
                    aria-label="Copy full setup command"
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
                        <span>Copy all</span>
                      </>
                    )}
                  </button>
                </div>

                <pre className="p-4 font-mono text-xs text-neutral-200 overflow-x-auto leading-relaxed">
                  <code>
                    {SETUP_LINES.map((line, i) => (
                      <span key={line} className="block">
                        <span className="text-neutral-500 select-none mr-2">$</span>
                        <span className={i === SETUP_LINES.length - 1 ? 'text-emerald-300' : 'text-neutral-200'}>
                          {line}
                          {i === SETUP_LINES.length - 1 && (
                            <span
                              aria-hidden="true"
                              className="inline-block w-1.5 h-3.5 ml-1.5 align-middle bg-emerald-400 animate-forge-cursor"
                            />
                          )}
                        </span>
                      </span>
                    ))}
                  </code>
                </pre>

                <span className="sr-only" aria-live="polite">
                  {copied ? 'Complete setup commands copied to clipboard.' : ''}
                </span>
              </div>
            </div>
          </div>
        </RevealOnScroll>
      </div>
    </section>
  );
}
