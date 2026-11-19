import React from 'react';
import { cn } from '@/lib/utils/cn';

export interface BadgeProps {
  status?: string;
  variant?: 'default' | 'success' | 'warning' | 'danger' | 'info' | 'neutral';
  className?: string;
  children?: React.ReactNode;
  showDot?: boolean;
}

export function Badge({ status, variant, className, children, showDot = true }: BadgeProps) {
  let computedVariant = variant || 'neutral';
  const normStatus = (status || '').toLowerCase();

  const isLive = ['deploying', 'building', 'starting', 'health_checking', 'cloning'].includes(normStatus);

  if (!variant && status) {
    switch (normStatus) {
      case 'running':
      case 'completed':
        computedVariant = 'success';
        break;
      case 'partially_running':
      case 'degraded':
        computedVariant = 'warning';
        break;
      case 'deploying':
      case 'building':
      case 'starting':
      case 'health_checking':
      case 'cloning':
      case 'queued':
        computedVariant = 'warning';
        break;
      case 'failed':
      case 'crashed':
        computedVariant = 'danger';
        break;
      case 'stopped':
      case 'inactive':
      default:
        computedVariant = 'neutral';
        break;
    }
  }

  const variantStyles = {
    success: 'bg-emerald-500/10 border-emerald-500/30 text-emerald-300 shadow-[0_0_8px_rgba(16,185,129,0.12)]',
    warning: 'bg-amber-500/10 border-amber-500/30 text-amber-300 shadow-[0_0_8px_rgba(245,158,11,0.12)]',
    danger: 'bg-rose-500/10 border-rose-500/30 text-rose-300 shadow-[0_0_8px_rgba(244,63,94,0.12)]',
    info: 'bg-sky-500/10 border-sky-500/30 text-sky-300 shadow-[0_0_8px_rgba(14,165,233,0.12)]',
    neutral: 'bg-surface-elevated/90 border-surface-border text-neutral-300',
    default: 'bg-surface-elevated/90 border-surface-border text-neutral-300',
  };

  const dotColors = {
    success: 'bg-emerald-400 shadow-[0_0_6px_#34d399]',
    warning: cn('bg-amber-400 shadow-[0_0_6px_#fbbf24]', isLive && 'animate-pulse'),
    danger: 'bg-rose-400 shadow-[0_0_6px_#fb7185]',
    info: 'bg-sky-400 shadow-[0_0_6px_#38bdf8]',
    neutral: 'bg-neutral-500',
    default: 'bg-neutral-400',
  };

  const textColors = {
    success: 'text-emerald-300',
    warning: 'text-amber-300',
    danger: 'text-rose-300',
    info: 'text-sky-300',
    neutral: 'text-neutral-300',
    default: 'text-neutral-300',
  };

  const displayText = children || (status ? (normStatus === 'inactive' ? 'Not deployed' : status.replace(/_/g, ' ')) : '');

  return (
    <span
      className={cn(
        'inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full border text-[11px] font-mono leading-none select-none transition-colors font-medium',
        variantStyles[computedVariant],
        className
      )}
    >
      {showDot && (
        <span
          className={cn('inline-block h-1.5 w-1.5 rounded-full shrink-0', dotColors[computedVariant])}
          aria-hidden="true"
        />
      )}
      <span className={cn('capitalize font-sans font-medium', textColors[computedVariant])}>
        {displayText}
      </span>
    </span>
  );
}
