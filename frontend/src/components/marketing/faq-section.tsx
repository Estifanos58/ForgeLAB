'use client';

import React, { useState } from 'react';
import { ArrowUpRight, ChevronDown, HelpCircle } from 'lucide-react';
import { RevealOnScroll } from '@/components/marketing/motion-primitives';
import { SITE_CONFIG } from '@/lib/config/site';
import { cn } from '@/lib/utils/cn';

interface FaqItem {
  question: string;
  answer: string;
}

const FAQ_ITEMS: FaqItem[] = [
  {
    question: 'Is ForgeLAB cloud-hosted?',
    answer:
      'No. This website is strictly a public marketing and documentation frontend. ForgeLAB does not host a public control plane, database, or container runtime. You clone the repository and run the full stack on infrastructure you own.',
  },
  {
    question: 'Where does ForgeLAB run?',
    answer:
      'ForgeLAB runs on your own computer (Windows, macOS, or Linux) or any self-managed server. You can launch the entire stack with Docker Compose or run the Go backend and Next.js frontend natively alongside PostgreSQL and Redis.',
  },
  {
    question: 'Do I need Docker?',
    answer:
      'Yes. Docker Engine (24+) and Docker Compose (v2+) are required to build container images, run isolated application containers, and manage backing infrastructure services.',
  },
  {
    question: 'Can I run it on a VPS?',
    answer:
      'Yes. You can deploy ForgeLAB on a Linux VPS, set APP_ENV=production with production security secrets and trusted proxies, and use the bundled Caddy reverse proxy to provision automatic HTTPS certificates for verified custom domains.',
  },
  {
    question: 'Where is my data stored?',
    answer:
      'All data stays on your own machine or server inside PostgreSQL (forgelab_pgdata), Redis (forgelab_redisdata), Docker build/source/Caddy volumes, and project-scoped persistent volumes. Nothing is transmitted to any hosted ForgeLAB cloud.',
  },
  {
    question: 'Does it support GitHub imports?',
    answer:
      'Yes. Inside your self-hosted instance, configuring a GitHub App or GitHub OAuth credentials in .env enables repository browsing, commit-SHA pinned imports, automatic recovery of interrupted imports, and HMAC-SHA256 push-to-deploy webhooks.',
  },
  {
    question: 'Can I deploy multiple services?',
    answer:
      'Yes. ForgeLAB parses compose.yaml and docker-compose.yml topologies or multi-service directories, builds deterministic DAG execution tiers, wires internal peer connection URLs, and tracks deployments, logs, and rollbacks independently per service.',
  },
  {
    question: 'Can I share deployed applications publicly?',
    answer:
      'Yes. Your self-hosted instance supports outbound public preview sharing via Cloudflare Quick Tunnels (trycloudflare.com, zero domain needed) or an optional self-hosted Yamux Public Gateway (cmd/gateway), in addition to verified custom domains via Caddy.',
  },
];

export function FaqSection() {
  const [openIndex, setOpenIndex] = useState<number | null>(0);

  return (
    <section
      id="faq"
      aria-labelledby="faq-heading"
      className="relative z-10 scroll-mt-20 py-20 sm:py-24 border-t border-white/10"
    >
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-10 lg:gap-12 items-start">
          {/* Left Sticky Editorial Column */}
          <div className="lg:col-span-4 lg:sticky lg:top-24 space-y-4">
            <RevealOnScroll>
              <div className="space-y-3">
                <div className="inline-flex items-center gap-2 text-xs font-mono text-sky-400">
                  <HelpCircle className="w-3.5 h-3.5" aria-hidden="true" />
                  <span>05 / Frequently Asked Questions</span>
                </div>
                <h2
                  id="faq-heading"
                  className="text-2xl sm:text-4xl font-bold tracking-[-0.025em] text-[#F4F6F8] [text-wrap:balance]"
                >
                  Self-hosting questions, answered clearly.
                </h2>
                <p className="text-sm text-neutral-400 leading-relaxed">
                  Details on hosting boundaries, runtime requirements, data residency, and multi-service support.
                </p>
                <div className="pt-2">
                  <a
                    href={SITE_CONFIG.docsUrl}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="inline-flex items-center gap-1.5 text-xs font-mono text-emerald-300 hover:text-emerald-200 transition-colors"
                  >
                    <span>Read full engineering docs</span>
                    <ArrowUpRight className="w-3.5 h-3.5" aria-hidden="true" />
                  </a>
                </div>
              </div>
            </RevealOnScroll>
          </div>

          {/* Right Hairline-Divided Accordion List */}
          <div className="lg:col-span-8">
            <RevealOnScroll delayMs={60}>
              <div className="border-y border-white/10 divide-y divide-white/10">
                {FAQ_ITEMS.map((item, idx) => {
                  const isOpen = openIndex === idx;
                  const panelId = `faq-panel-${idx}`;
                  const buttonId = `faq-button-${idx}`;

                  return (
                    <div key={item.question} className="transition-colors">
                      <h3>
                        <button
                          id={buttonId}
                          type="button"
                          aria-expanded={isOpen}
                          aria-controls={panelId}
                          onClick={() => setOpenIndex(isOpen ? null : idx)}
                          className="w-full flex items-center justify-between gap-4 py-4 sm:py-5 text-left text-sm sm:text-base font-medium text-white hover:text-emerald-200 transition-colors touch-manipulation focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-400 rounded"
                        >
                          <span>{item.question}</span>
                          <ChevronDown
                            className={cn(
                              'w-4 h-4 text-neutral-400 shrink-0 transition-transform duration-200',
                              isOpen && 'rotate-180 text-emerald-400'
                            )}
                            aria-hidden="true"
                          />
                        </button>
                      </h3>

                      <div
                        id={panelId}
                        role="region"
                        aria-labelledby={buttonId}
                        hidden={!isOpen}
                        className="pb-5 text-xs sm:text-sm text-neutral-300 leading-relaxed max-w-3xl"
                      >
                        {item.answer}
                      </div>
                    </div>
                  );
                })}
              </div>
            </RevealOnScroll>
          </div>
        </div>
      </div>
    </section>
  );
}
