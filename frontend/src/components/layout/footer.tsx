import React from 'react';
import Link from 'next/link';
import { ArrowUpRight } from 'lucide-react';
import { ForgeLogo } from '@/components/marketing/motion-primitives';
import { SITE_CONFIG } from '@/lib/config/site';

export function Footer() {
  return (
    <footer className="relative z-10 w-full border-t border-white/10 bg-[#07080b] py-12 sm:py-14 text-xs">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="grid grid-cols-1 md:grid-cols-12 gap-10 pb-10">
          {/* Brand Summary */}
          <div className="md:col-span-5 space-y-3.5">
            <Link
              href="/"
              className="inline-flex items-center gap-2.5 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-400 rounded"
            >
              <div className="w-7 h-7 rounded-md border border-white/15 bg-[#0c0e13] flex items-center justify-center">
                <ForgeLogo className="w-4 h-4" />
              </div>
              <span className="text-sm font-semibold tracking-tight text-white">{SITE_CONFIG.name}</span>
            </Link>
            <p className="text-neutral-200 font-medium text-xs">
              {SITE_CONFIG.tagline}
            </p>
            <p className="text-neutral-400 leading-relaxed text-xs max-w-sm">
              Self-hosted Docker application deployment platform. Clone the repository to run the Go control plane, PostgreSQL, Redis, and container runtime on your own machine or server.
            </p>
            <div className="pt-1">
              <code className="inline-block max-w-full overflow-x-auto px-2.5 py-1.5 rounded-md border border-white/10 bg-[#0c0e13] font-mono text-[11px] text-emerald-300 select-all">
                {SITE_CONFIG.cloneCommand}
              </code>
            </div>
          </div>

          {/* Link Columns */}
          <div className="md:col-span-7 grid grid-cols-2 sm:grid-cols-3 gap-8 text-neutral-400">
            <div>
              <h3 className="font-semibold text-neutral-200 mb-3 text-xs font-mono">
                Platform
              </h3>
              <ul className="space-y-2.5">
                <li>
                  <Link href="/#architecture" className="hover:text-white transition-colors">
                    Architecture
                  </Link>
                </li>
                <li>
                  <Link href="/#features" className="hover:text-white transition-colors">
                    Capabilities
                  </Link>
                </li>
                <li>
                  <Link href="/#how-it-works" className="hover:text-white transition-colors">
                    Workflow
                  </Link>
                </li>
                <li>
                  <Link href="/#quick-start" className="hover:text-white transition-colors">
                    Quick Start
                  </Link>
                </li>
                <li>
                  <Link href="/#faq" className="hover:text-white transition-colors">
                    FAQ
                  </Link>
                </li>
              </ul>
            </div>

            <div>
              <h3 className="font-semibold text-neutral-200 mb-3 text-xs font-mono">
                Documentation
              </h3>
              <ul className="space-y-2.5">
                <li>
                  <a
                    href={SITE_CONFIG.readmeUrl}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="inline-flex items-center gap-1 hover:text-white transition-colors"
                  >
                    <span>README</span>
                    <ArrowUpRight className="w-3 h-3 text-neutral-500" aria-hidden="true" />
                  </a>
                </li>
                <li>
                  <a
                    href={SITE_CONFIG.docsUrl}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="inline-flex items-center gap-1 hover:text-white transition-colors"
                  >
                    <span>Engineering Docs</span>
                    <ArrowUpRight className="w-3 h-3 text-neutral-500" aria-hidden="true" />
                  </a>
                </li>
                <li>
                  <a
                    href={SITE_CONFIG.devGuideUrl}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="inline-flex items-center gap-1 hover:text-white transition-colors"
                  >
                    <span>Installation Guide</span>
                    <ArrowUpRight className="w-3 h-3 text-neutral-500" aria-hidden="true" />
                  </a>
                </li>
                <li>
                  <a
                    href={SITE_CONFIG.securityUrl}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="inline-flex items-center gap-1 hover:text-white transition-colors"
                  >
                    <span>Security Policy</span>
                    <ArrowUpRight className="w-3 h-3 text-neutral-500" aria-hidden="true" />
                  </a>
                </li>
              </ul>
            </div>

            <div>
              <h3 className="font-semibold text-neutral-200 mb-3 text-xs font-mono">
                Project
              </h3>
              <ul className="space-y-2.5">
                <li>
                  <a
                    href={SITE_CONFIG.repositoryUrl}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="inline-flex items-center gap-1 hover:text-white transition-colors"
                  >
                    <span>GitHub Repository</span>
                    <ArrowUpRight className="w-3 h-3 text-neutral-500" aria-hidden="true" />
                  </a>
                </li>
                <li>
                  <a
                    href={SITE_CONFIG.licenseUrl}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="inline-flex items-center gap-1 hover:text-white transition-colors"
                  >
                    <span>License Terms</span>
                    <ArrowUpRight className="w-3 h-3 text-neutral-500" aria-hidden="true" />
                  </a>
                </li>
              </ul>
            </div>
          </div>
        </div>

        <div className="pt-6 border-t border-white/10 flex flex-col sm:flex-row items-start sm:items-center justify-between gap-3 text-[11px] text-neutral-400 font-mono">
          <div>
            &copy; {new Date().getFullYear()} {SITE_CONFIG.author}. All rights reserved.{' '}
            <a
              href={SITE_CONFIG.licenseUrl}
              target="_blank"
              rel="noopener noreferrer"
              className="text-neutral-300 hover:text-white underline underline-offset-4 decoration-neutral-700 transition-colors"
            >
              See LICENSE
            </a>
            .
          </div>
          <div className="text-neutral-500">Public showcase &bull; Self-hosted runtime runs on your infrastructure</div>
        </div>
      </div>
    </footer>
  );
}
