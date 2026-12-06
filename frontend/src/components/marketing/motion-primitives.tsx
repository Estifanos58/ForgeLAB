'use client';

import React, { useEffect, useRef, useState } from 'react';
import { cn } from '@/lib/utils/cn';

/**
 * Tracks the user's `prefers-reduced-motion` OS/browser setting safely.
 */
export function useReducedMotion(): boolean {
  const [reduced, setReduced] = useState(false);

  useEffect(() => {
    if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') {
      return;
    }
    const mq = window.matchMedia('(prefers-reduced-motion: reduce)');
    setReduced(mq.matches);

    const onChange = (event: MediaQueryListEvent) => {
      setReduced(event.matches);
    };
    mq.addEventListener('change', onChange);
    return () => mq.removeEventListener('change', onChange);
  }, []);

  return reduced;
}

interface RevealOnScrollProps {
  children: React.ReactNode;
  className?: string;
  delayMs?: number;
}

/**
 * Scroll-triggered entrance wrapper using IntersectionObserver.
 * Uses only opacity + transform to avoid layout shifts, and respects reduced-motion.
 */
export function RevealOnScroll({ children, className, delayMs = 0 }: RevealOnScrollProps) {
  const ref = useRef<HTMLDivElement | null>(null);
  const reducedMotion = useReducedMotion();
  const [visible, setVisible] = useState(false);

  useEffect(() => {
    if (reducedMotion) {
      setVisible(true);
      return;
    }
    const el = ref.current;
    if (!el || typeof IntersectionObserver === 'undefined') {
      setVisible(true);
      return;
    }

    const observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (entry.isIntersecting) {
            setVisible(true);
            observer.disconnect();
            break;
          }
        }
      },
      { threshold: 0.12, rootMargin: '0px 0px -40px 0px' }
    );

    observer.observe(el);
    return () => observer.disconnect();
  }, [reducedMotion]);

  if (reducedMotion) {
    return <div className={className}>{children}</div>;
  }

  return (
    <div
      ref={ref}
      className={cn(
        'transition-all duration-700 ease-out will-change-[opacity,transform]',
        visible ? 'opacity-100 translate-y-0' : 'opacity-0 translate-y-4',
        className
      )}
      style={{ transitionDelay: visible ? `${delayMs}ms` : '0ms' }}
    >
      {children}
    </div>
  );
}

/**
 * Geometric ForgeLAB emblem used across marketing navigation and footer.
 */
export function ForgeLogo({ className = 'w-5 h-5' }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      className={className}
      aria-hidden="true"
    >
      <rect
        x="2.5"
        y="2.5"
        width="19"
        height="19"
        rx="5"
        stroke="currentColor"
        strokeOpacity="0.3"
        strokeWidth="1.5"
      />
      <path
        d="M7.5 8.5L11.5 12L7.5 15.5"
        stroke="#34d399"
        strokeWidth="2"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
      <path
        d="M12.5 15.5H16.5"
        stroke="#38bdf8"
        strokeWidth="2"
        strokeLinecap="round"
      />
    </svg>
  );
}

/**
 * Lightweight ambient background featuring animated radial glows, architectural grid,
 * and floating network nodes with connected data lines.
 */
export function AmbientBackdrop() {
  return (
    <div
      aria-hidden="true"
      className="pointer-events-none fixed inset-0 z-0 overflow-hidden select-none"
    >
      {/* Subtle architectural grid with top/bottom mask */}
      <div className="absolute inset-0 bg-infra-grid opacity-75 [mask-image:radial-gradient(ellipse_90%_70%_at_50%_15%,#000_55%,transparent_100%)]" />

      {/* Animated emerald & sky atmospheric glows */}
      <div className="absolute -top-40 left-1/2 -translate-x-1/2 w-[900px] h-[460px] rounded-full bg-gradient-to-r from-emerald-500/12 via-cyan-500/10 to-blue-600/12 blur-[120px] animate-forge-aura" />
      <div className="hidden md:block absolute top-[38%] -left-44 w-[480px] h-[480px] rounded-full bg-emerald-500/[0.06] blur-[120px] animate-forge-float" />
      <div className="hidden md:block absolute top-[55%] -right-44 w-[520px] h-[520px] rounded-full bg-sky-500/[0.06] blur-[130px] animate-forge-float-alt" />

      {/* Lightweight connected network constellation (desktop/tablet) */}
      <svg
        className="hidden md:block absolute inset-x-0 top-0 w-full h-[760px] opacity-35"
        viewBox="0 0 1440 760"
        fill="none"
        preserveAspectRatio="xMidYMin slice"
      >
        <defs>
          <linearGradient id="forge-node-line-1" x1="0%" y1="0%" x2="100%" y2="0%">
            <stop offset="0%" stopColor="#10b981" stopOpacity="0" />
            <stop offset="50%" stopColor="#10b981" stopOpacity="0.45" />
            <stop offset="100%" stopColor="#38bdf8" stopOpacity="0" />
          </linearGradient>
          <linearGradient id="forge-node-line-2" x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" stopColor="#38bdf8" stopOpacity="0" />
            <stop offset="50%" stopColor="#38bdf8" stopOpacity="0.35" />
            <stop offset="100%" stopColor="#10b981" stopOpacity="0" />
          </linearGradient>
        </defs>

        {/* Connected lines */}
        <path
          d="M 140 160 L 340 240 L 520 130"
          stroke="url(#forge-node-line-1)"
          strokeWidth="1"
          className="animate-forge-flow"
        />
        <path
          d="M 960 120 L 1140 220 L 1310 150"
          stroke="url(#forge-node-line-2)"
          strokeWidth="1"
          className="animate-forge-flow"
        />
        <path
          d="M 240 480 L 420 560 M 1020 530 L 1220 440"
          stroke="url(#forge-node-line-1)"
          strokeWidth="1"
          className="animate-forge-flow"
        />

        {/* Floating nodes */}
        <g className="animate-forge-float">
          <circle cx="140" cy="160" r="3" fill="#10b981" fillOpacity="0.6" />
          <circle cx="340" cy="240" r="3.5" fill="#38bdf8" fillOpacity="0.5" />
          <circle cx="520" cy="130" r="2.5" fill="#10b981" fillOpacity="0.55" />
          <circle cx="240" cy="480" r="2.5" fill="#38bdf8" fillOpacity="0.45" />
        </g>

        <g className="animate-forge-float-alt">
          <circle cx="960" cy="120" r="2.5" fill="#38bdf8" fillOpacity="0.55" />
          <circle cx="1140" cy="220" r="3.5" fill="#10b981" fillOpacity="0.5" />
          <circle cx="1310" cy="150" r="3" fill="#38bdf8" fillOpacity="0.5" />
          <circle cx="1220" cy="440" r="2.5" fill="#10b981" fillOpacity="0.45" />
        </g>
      </svg>
    </div>
  );
}
