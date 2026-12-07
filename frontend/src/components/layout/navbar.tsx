'use client';

import React, { useEffect, useState } from 'react';
import Link from 'next/link';
import { ArrowUpRight, GitBranch, Menu, X } from 'lucide-react';
import { ForgeLogo } from '@/components/marketing/motion-primitives';
import { SITE_CONFIG } from '@/lib/config/site';
import { cn } from '@/lib/utils/cn';

const NAV_ITEMS = [
  { label: 'Architecture', href: '/#architecture', external: false },
  { label: 'Capabilities', href: '/#features', external: false },
  { label: 'Workflow', href: '/#how-it-works', external: false },
  { label: 'Quick Start', href: '/#quick-start', external: false },
  { label: 'FAQ', href: '/#faq', external: false },
  { label: 'Docs', href: SITE_CONFIG.readmeUrl, external: true },
] as const;

export function Navbar() {
  const [scrolled, setScrolled] = useState(false);
  const [mobileOpen, setMobileOpen] = useState(false);

  useEffect(() => {
    const onScroll = () => {
      setScrolled(window.scrollY > 12);
    };
    onScroll();
    window.addEventListener('scroll', onScroll, { passive: true });
    return () => window.removeEventListener('scroll', onScroll);
  }, []);

  useEffect(() => {
    if (!mobileOpen) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        setMobileOpen(false);
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [mobileOpen]);

  return (
    <>
      <a
        href="#main-content"
        className="sr-only focus:not-sr-only focus:fixed focus:top-3 focus:left-3 focus:z-[60] focus:px-3.5 focus:py-2 focus:rounded-md focus:bg-emerald-400 focus:text-neutral-950 focus:font-semibold focus:text-xs focus:shadow-lg"
      >
        Skip to main content
      </a>

      <header
        className={cn(
          'sticky top-0 z-50 w-full border-b transition-[background-color,border-color,box-shadow] duration-200',
          scrolled
            ? 'bg-[#07080b]/90 backdrop-blur-md border-white/10 shadow-[0_8px_28px_rgba(0,0,0,0.45)]'
            : 'bg-[#07080b]/70 backdrop-blur-sm border-white/[0.06]'
        )}
      >
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 h-16 flex items-center justify-between gap-4">
          {/* Brand */}
          <Link
            href="/"
            className="inline-flex items-center gap-2.5 group focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-400 rounded-md px-1 py-0.5 shrink-0"
          >
            <div className="w-8 h-8 rounded-md border border-white/15 bg-[#0c0e13] flex items-center justify-center text-white group-hover:border-emerald-400/50 transition-colors">
              <ForgeLogo className="w-5 h-5" />
            </div>
            <div className="flex items-center gap-2">
              <span className="text-sm sm:text-base font-semibold tracking-tight text-white">
                {SITE_CONFIG.name}
              </span>
              <span className="hidden sm:inline-flex items-center px-1.5 py-0.5 rounded border border-emerald-500/25 bg-emerald-500/[0.08] text-[11px] font-mono text-emerald-300">
                Self-Hosted
              </span>
            </div>
          </Link>

          {/* Desktop Nav */}
          <nav
            aria-label="Primary Marketing Navigation"
            className="hidden lg:flex items-center gap-6 text-[13px] font-medium text-neutral-400"
          >
            {NAV_ITEMS.map((item) =>
              item.external ? (
                <a
                  key={item.label}
                  href={item.href}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="inline-flex items-center gap-1 hover:text-white transition-colors py-1 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-400 rounded"
                >
                  <span>{item.label}</span>
                  <ArrowUpRight className="w-3 h-3 text-neutral-500" aria-hidden="true" />
                </a>
              ) : (
                <Link
                  key={item.label}
                  href={item.href}
                  className="hover:text-white transition-colors py-1 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-400 rounded"
                >
                  {item.label}
                </Link>
              )
            )}
          </nav>

          {/* Actions & Mobile Toggle */}
          <div className="flex items-center gap-2.5 shrink-0">
            <a
              href={SITE_CONFIG.repositoryUrl}
              target="_blank"
              rel="noopener noreferrer"
              className="hidden md:inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md border border-white/10 bg-[#0c0e13] hover:border-white/25 hover:text-white text-neutral-300 text-xs font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-400"
            >
              <span>GitHub</span>
              <ArrowUpRight className="w-3 h-3 text-neutral-500" aria-hidden="true" />
            </a>

            <Link
              href="/#quick-start"
              className="hidden sm:inline-flex items-center gap-1.5 px-3.5 py-2 rounded-md bg-emerald-400 hover:bg-emerald-300 text-neutral-950 font-semibold text-xs transition-colors touch-manipulation focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-300 focus-visible:ring-offset-2 focus-visible:ring-offset-[#07080b]"
            >
              <GitBranch className="w-3.5 h-3.5" aria-hidden="true" />
              <span>Clone Repository</span>
            </Link>

            <button
              type="button"
              onClick={() => setMobileOpen((v) => !v)}
              aria-expanded={mobileOpen}
              aria-controls="mobile-marketing-menu"
              aria-label={mobileOpen ? 'Close navigation menu' : 'Open navigation menu'}
              className="lg:hidden inline-flex items-center justify-center w-10 h-10 rounded-md border border-white/10 bg-[#0c0e13] text-neutral-300 hover:text-white hover:border-white/25 transition-colors touch-manipulation focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-400"
            >
              {mobileOpen ? <X className="w-4 h-4" aria-hidden="true" /> : <Menu className="w-4 h-4" aria-hidden="true" />}
            </button>
          </div>
        </div>

        {/* Mobile Navigation Drawer */}
        {mobileOpen && (
          <div
            id="mobile-marketing-menu"
            className="lg:hidden border-t border-white/10 bg-[#090b10]/98 backdrop-blur-lg px-4 py-4 space-y-2 overscroll-contain"
          >
            <nav aria-label="Mobile Navigation" className="flex flex-col space-y-1">
              {NAV_ITEMS.map((item) =>
                item.external ? (
                  <a
                    key={item.label}
                    href={item.href}
                    target="_blank"
                    rel="noopener noreferrer"
                    onClick={() => setMobileOpen(false)}
                    className="flex items-center justify-between px-3 py-2.5 rounded-md text-sm text-neutral-300 hover:text-white hover:bg-white/[0.05] transition-colors"
                  >
                    <span>{item.label}</span>
                    <ArrowUpRight className="w-3.5 h-3.5 text-neutral-500" aria-hidden="true" />
                  </a>
                ) : (
                  <Link
                    key={item.label}
                    href={item.href}
                    onClick={() => setMobileOpen(false)}
                    className="px-3 py-2.5 rounded-md text-sm text-neutral-300 hover:text-white hover:bg-white/[0.05] transition-colors"
                  >
                    {item.label}
                  </Link>
                )
              )}
              <a
                href={SITE_CONFIG.repositoryUrl}
                target="_blank"
                rel="noopener noreferrer"
                onClick={() => setMobileOpen(false)}
                className="flex items-center justify-between px-3 py-2.5 rounded-md text-sm text-neutral-300 hover:text-white hover:bg-white/[0.05] transition-colors"
              >
                <span>GitHub</span>
                <ArrowUpRight className="w-3.5 h-3.5 text-neutral-500" aria-hidden="true" />
              </a>
            </nav>

            <div className="pt-2 border-t border-white/10">
              <Link
                href="/#quick-start"
                onClick={() => setMobileOpen(false)}
                className="w-full inline-flex items-center justify-center gap-2 px-4 py-2.5 rounded-md bg-emerald-400 hover:bg-emerald-300 text-neutral-950 font-semibold text-sm transition-colors"
              >
                <GitBranch className="w-4 h-4" aria-hidden="true" />
                <span>Clone Repository</span>
              </Link>
            </div>
          </div>
        )}
      </header>
    </>
  );
}
