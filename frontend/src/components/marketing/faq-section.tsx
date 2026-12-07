'use client';

import React, { useState } from 'react';
import { ArrowUpRight, ChevronDown, HelpCircle } from 'lucide-react';
import { RevealOnScroll } from '@/components/marketing/motion-primitives';
import { FAQ_ITEMS } from '@/lib/config/faq';
import { SITE_CONFIG } from '@/lib/config/site';
import { cn } from '@/lib/utils/cn';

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
