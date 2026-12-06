'use client';

import React, { useEffect, useState } from 'react';
import Link from 'next/link';
import { ArrowUpRight, GitBranch, Menu, X } from 'lucide-react';
import { ForgeLogo } from '@/components/marketing/motion-primitives';
import { SITE_CONFIG } from '@/lib/config/site';
import { cn } from '@/lib/utils/cn';

const NAV_ITEMS = [
  { label: 'Features', href: '/#features', external: false },
  { label: 'Architecture', href: '/#architecture', external: false },
  { label: 'How It Works', href: '/#how-it-works', external: false },
  { label: 'Quick Start', href: '/#quick-start', external: false },
  { label: 'Documentation', href: SITE_CONFIG.readmeUrl, external: true },
  { label: 'GitHub', href: SITE_CONFIG.repositoryUrl, external: true },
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

  return (
    <header
      className={cn(
        'sticky top-0 z-50 w-full transition-all duration-200 border-b',
        scrolled
          ? 'bg-[#06070a]/85 backdrop-blur-xl border-white/10 shadow-[0_8px_30px_rgba(0,0,0,0.45)]'
          : 'bg-[#06070a]/55 backdrop-blur-md border-white/[0.06]'
      )}
    >
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 h-16 flex items-center justify-between gap-4">
        {/* Brand */}
        <Link
          href="/"
          className="inline-flex items-center gap-2.5 group focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-400/60 rounded-md px-1 py-0.5"
        >
          <div className="w-8 h-8 rounded-lg border border-white/15 bg-white/[0.04] flex items-center justify-center text-white group-hover:border-emerald-400/40 group-hover:bg-emerald-500/10 transition-colors">
            <ForgeLogo className="w-5 h-5" />
          </div>
          <div className="flex items-center gap-2">
            <span className="text-sm sm:text-base font-bold tracking-tight text-white">
              {SITE_CONFIG.name}
            </span>
            <span className="hidden sm:inline-flex items-center px-1.5 py-0.5 rounded border border-emerald-500/30 bg-emerald-500/10 text-[10px] font-mono uppercase tracking-wider text-emerald-300">
              Self-Hosted
            </span>
          </div>
        </Link>

        {/* Desktop Nav */}
        <nav
          aria-label="Primary Marketing Navigation"
          className="hidden lg:flex items-center gap-6 text-xs font-medium text-neutral-400"
        >
          {NAV_ITEMS.map((item) =>
            item.external ? (
              <a
                key={item.label}
                href={item.href}
                target="_blank"
                rel="noopener noreferrer"
                className="inline-flex items-center gap-1 hover:text-white transition-colors py-1"
              >
                <span>{item.label}</span>
                <ArrowUpRight className="w-3 h-3 text-neutral-500" aria-hidden="true" />
              </a>
            ) : (
              <Link
                key={item.label}
                href={item.href}
                className="hover:text-white transition-colors py-1"
              >
                {item.label}
              </Link>
            )
          )}
        </nav>

        {/* Desktop Primary CTA & Mobile Toggle */}
        <div className="flex items-center gap-2.5">
          <Link
            href="/#quick-start"
            className="hidden sm:inline-flex items-center gap-2 px-3.5 py-2 rounded-lg bg-gradient-to-r from-emerald-400 to-cyan-400 text-neutral-950 font-semibold text-xs shadow-[0_0_24px_rgba(16,185,129,0.22)] hover:shadow-[0_0_28px_rgba(16,185,129,0.38)] hover:brightness-105 active:scale-[0.99] transition-all"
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
            className="lg:hidden inline-flex items-center justify-center w-9 h-9 rounded-lg border border-white/10 bg-white/[0.04] text-neutral-300 hover:text-white hover:border-white/20 transition-colors"
          >
            {mobileOpen ? <X className="w-4 h-4" /> : <Menu className="w-4 h-4" />}
          </button>
        </div>
      </div>

      {/* Mobile Navigation Drawer */}
      {mobileOpen && (
        <div
          id="mobile-marketing-menu"
          className="lg:hidden border-t border-white/10 bg-[#080a0f]/95 backdrop-blur-xl px-4 py-4 space-y-2"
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
                  className="flex items-center justify-between px-3 py-2.5 rounded-lg text-sm text-neutral-300 hover:text-white hover:bg-white/[0.05] transition-colors"
                >
                  <span>{item.label}</span>
                  <ArrowUpRight className="w-3.5 h-3.5 text-neutral-500" aria-hidden="true" />
                </a>
              ) : (
                <Link
                  key={item.label}
                  href={item.href}
                  onClick={() => setMobileOpen(false)}
                  className="px-3 py-2.5 rounded-lg text-sm text-neutral-300 hover:text-white hover:bg-white/[0.05] transition-colors"
                >
                  {item.label}
                </Link>
              )
            )}
          </nav>

          <div className="pt-2 border-t border-white/10">
            <Link
              href="/#quick-start"
              onClick={() => setMobileOpen(false)}
              className="w-full inline-flex items-center justify-center gap-2 px-4 py-2.5 rounded-lg bg-gradient-to-r from-emerald-400 to-cyan-400 text-neutral-950 font-semibold text-sm transition-all"
            >
              <GitBranch className="w-4 h-4" aria-hidden="true" />
              <span>Clone Repository</span>
            </Link>
          </div>
        </div>
      )}
    </header>
  );
}
