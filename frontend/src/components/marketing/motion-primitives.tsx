'use client';

import React, { useEffect, useState } from 'react';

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
 * Scroll-reveal wrapper that never traps sections at opacity: 0 on fast scrolls,
 * anchor jumps, or narrow mobile viewports.
 */
export function RevealOnScroll({ children, className }: RevealOnScrollProps) {
  return <div className={className}>{children}</div>;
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
        strokeOpacity="0.35"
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
 * Full-viewport kinetic infrastructure canvas: coordinate grid, breathing horizon glow,
 * sweeping scan beam, pointer-reactive spotlight, and glowing orthogonal data packets.
 */
export function AmbientBackdrop() {
  const reducedMotion = useReducedMotion();
  const [pointer, setPointer] = useState<{ x: number; y: number } | null>(null);

  useEffect(() => {
    if (reducedMotion || typeof window === 'undefined') return;
    let rafId = 0;
    const onMove = (e: PointerEvent) => {
      if (e.pointerType !== 'mouse') return;
      const x = e.clientX;
      const y = e.clientY;
      cancelAnimationFrame(rafId);
      rafId = requestAnimationFrame(() => {
        setPointer({ x, y });
      });
    };
    window.addEventListener('pointermove', onMove, { passive: true });
    return () => {
      window.removeEventListener('pointermove', onMove);
      cancelAnimationFrame(rafId);
    };
  }, [reducedMotion]);

  return (
    <div
      aria-hidden="true"
      className="pointer-events-none fixed inset-0 z-0 overflow-hidden select-none"
    >
      {/* Coordinate Grid */}
      <div className="absolute inset-0 bg-infra-grid opacity-80 [mask-image:radial-gradient(ellipse_95%_85%_at_50%_20%,#000_55%,transparent_100%)]" />

      {/* Pointer-Reactive Grid Illumination (Desktop mouse) */}
      {pointer && !reducedMotion && (
        <div
          className="hidden lg:block absolute inset-0 transition-opacity duration-300"
          style={{
            background: `radial-gradient(460px circle at ${pointer.x}px ${pointer.y}px, rgba(16, 185, 129, 0.08), rgba(56, 189, 248, 0.04) 40%, transparent 72%)`,
          }}
        />
      )}

      {/* Breathing Top Horizon Atmosphere */}
      <div className="absolute -top-44 left-1/2 w-[1080px] h-[460px] rounded-full bg-[radial-gradient(ellipse_at_center,rgba(16,185,129,0.18)_0%,rgba(56,189,248,0.10)_48%,transparent_75%)] blur-[72px] animate-forge-aura" />

      {/* Sweeping Telemetry Scan Line */}
      {!reducedMotion && (
        <div className="absolute inset-x-0 top-0 h-28 bg-gradient-to-b from-transparent via-emerald-400/[0.04] to-transparent animate-forge-scan" />
      )}

      {/* Full-Viewport Orthogonal Signal Traces & Beacons */}
      <svg
        className="absolute inset-0 w-full h-full opacity-85"
        viewBox="0 0 1440 900"
        fill="none"
        preserveAspectRatio="xMidYMid slice"
      >
        <defs>
          <linearGradient id="forge-bus-emerald" x1="0%" y1="0%" x2="100%" y2="0%">
            <stop offset="0%" stopColor="#10b981" stopOpacity="0" />
            <stop offset="50%" stopColor="#34d399" stopOpacity="0.95" />
            <stop offset="100%" stopColor="#38bdf8" stopOpacity="0" />
          </linearGradient>
          <linearGradient id="forge-bus-sky" x1="0%" y1="0%" x2="100%" y2="0%">
            <stop offset="0%" stopColor="#38bdf8" stopOpacity="0" />
            <stop offset="50%" stopColor="#38bdf8" stopOpacity="0.9" />
            <stop offset="100%" stopColor="#10b981" stopOpacity="0" />
          </linearGradient>
          <filter id="forge-signal-glow" x="-20%" y="-20%" width="140%" height="140%">
            <feGaussianBlur stdDeviation="3" result="blur" />
            <feMerge>
              <feMergeNode in="blur" />
              <feMergeNode in="SourceGraphic" />
            </feMerge>
          </filter>
        </defs>

        {/* Subtle static circuit tracks aligned to grid */}
        <path d="M 48 144 H 336 V 240 H 672" stroke="rgba(255,255,255,0.06)" strokeWidth="1" />
        <path d="M 1392 144 H 1056 V 240 H 768" stroke="rgba(255,255,255,0.06)" strokeWidth="1" />
        <path d="M 96 480 H 384 V 384 H 624" stroke="rgba(255,255,255,0.05)" strokeWidth="1" />
        <path d="M 1344 528 H 1056 V 432 H 816" stroke="rgba(255,255,255,0.05)" strokeWidth="1" />
        <path d="M 144 768 H 480 V 672 H 720" stroke="rgba(255,255,255,0.05)" strokeWidth="1" />
        <path d="M 1296 768 H 960 V 672 H 720" stroke="rgba(255,255,255,0.05)" strokeWidth="1" />

        {/* Travelling glowing signal packets */}
        <g filter="url(#forge-signal-glow)">
          <path
            d="M 48 144 H 336 V 240 H 672"
            stroke="url(#forge-bus-emerald)"
            strokeWidth="2"
            strokeLinecap="round"
            className="animate-forge-packet"
          />
          <path
            d="M 1392 144 H 1056 V 240 H 768"
            stroke="url(#forge-bus-sky)"
            strokeWidth="2"
            strokeLinecap="round"
            className="animate-forge-packet-slow"
          />
          <path
            d="M 96 480 H 384 V 384 H 624"
            stroke="url(#forge-bus-sky)"
            strokeWidth="1.75"
            strokeLinecap="round"
            className="animate-forge-packet"
            style={{ animationDelay: '-1.6s' }}
          />
          <path
            d="M 1344 528 H 1056 V 432 H 816"
            stroke="url(#forge-bus-emerald)"
            strokeWidth="1.75"
            strokeLinecap="round"
            className="animate-forge-packet-slow"
            style={{ animationDelay: '-2.8s' }}
          />
          <path
            d="M 144 768 H 480 V 672 H 720"
            stroke="url(#forge-bus-emerald)"
            strokeWidth="1.75"
            strokeLinecap="round"
            className="animate-forge-packet"
            style={{ animationDelay: '-2.1s' }}
          />
          <path
            d="M 1296 768 H 960 V 672 H 720"
            stroke="url(#forge-bus-sky)"
            strokeWidth="1.75"
            strokeLinecap="round"
            className="animate-forge-packet-slow"
            style={{ animationDelay: '-1.1s' }}
          />
        </g>

        {/* Expanding Sonar Beacons at key bus junctions */}
        <g>
          <circle cx="336" cy="144" r="6" stroke="#34d399" strokeWidth="1.2" className="animate-forge-beacon" />
          <circle cx="336" cy="144" r="2.5" fill="#34d399" />

          <circle cx="1056" cy="144" r="6" stroke="#38bdf8" strokeWidth="1.2" className="animate-forge-beacon" style={{ animationDelay: '0.8s' }} />
          <circle cx="1056" cy="144" r="2.5" fill="#38bdf8" />

          <circle cx="384" cy="480" r="5" stroke="#38bdf8" strokeWidth="1.2" className="animate-forge-beacon" style={{ animationDelay: '1.4s' }} />
          <circle cx="384" cy="480" r="2.2" fill="#38bdf8" />

          <circle cx="1056" cy="528" r="5" stroke="#34d399" strokeWidth="1.2" className="animate-forge-beacon" style={{ animationDelay: '1.9s' }} />
          <circle cx="1056" cy="528" r="2.2" fill="#34d399" />

          <circle cx="720" cy="672" r="6" stroke="#34d399" strokeWidth="1.2" className="animate-forge-beacon" style={{ animationDelay: '0.4s' }} />
          <circle cx="720" cy="672" r="2.5" fill="#34d399" />
        </g>
      </svg>
    </div>
  );
}
