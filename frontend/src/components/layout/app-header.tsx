'use client';

import React from 'react';
import Link from 'next/link';
import { useAuth } from '@/features/auth/use-auth';
import { Terminal, LogOut, User as UserIcon } from 'lucide-react';
import { Button } from '@/components/ui/button';

interface AppHeaderProps {
  breadcrumbs?: { label: string; href?: string }[];
  activeTab?: string;
}

export function AppHeader({ breadcrumbs }: AppHeaderProps) {
  const { user, allowGuestMode, logout } = useAuth();

  return (
    <header className="sticky top-0 z-40 w-full border-b border-surface-border bg-background/80 backdrop-blur-md transition-all shadow-sm">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 h-12 flex items-center justify-between">
        {/* Left: Brand + Breadcrumbs */}
        <div className="flex items-center gap-3">
          <Link href="/dashboard" className="flex items-center gap-2 select-none shrink-0 group">
            <div className="w-5 h-5 rounded-md border border-neutral-700 bg-gradient-to-br from-neutral-800 to-neutral-900 flex items-center justify-center text-white shadow-inner group-hover:border-neutral-500 transition-colors">
              <Terminal className="w-3 h-3 text-neutral-200 group-hover:text-white" />
            </div>
            <span className="text-xs font-bold tracking-tight text-white hidden sm:inline group-hover:text-neutral-200 transition-colors">
              ForgeLAB
            </span>
          </Link>

          <span className="text-neutral-700 text-xs select-none">/</span>

          <nav className="flex items-center gap-1.5 text-xs font-medium" aria-label="Breadcrumb">
            <Link
              href="/dashboard"
              className="px-1.5 py-0.5 rounded text-neutral-400 hover:text-white hover:bg-surface-elevated transition-colors"
            >
              Projects
            </Link>

            {breadcrumbs &&
              breadcrumbs.map((b, idx) => (
                <React.Fragment key={idx}>
                  <span className="text-neutral-700 text-xs select-none">/</span>
                  {b.href ? (
                    <Link
                      href={b.href}
                      className="px-1.5 py-0.5 rounded text-neutral-400 hover:text-white hover:bg-surface-elevated transition-colors truncate max-w-[160px]"
                    >
                      {b.label}
                    </Link>
                  ) : (
                    <span className="px-1.5 py-0.5 rounded bg-surface-elevated/70 border border-surface-border text-white font-medium truncate max-w-[200px] font-mono text-[11px] shadow-sm">
                      {b.label}
                    </span>
                  )}
                </React.Fragment>
              ))}
          </nav>
        </div>

        {/* Right: Authenticated User + Logout OR Guest Mode */}
        <div className="flex items-center gap-2">
          {user ? (
            <>
              <div className="hidden sm:flex items-center gap-2 px-2.5 py-1 rounded-full border border-surface-border bg-surface-elevated/60 text-[11px] text-neutral-300 shadow-sm">
                <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 shadow-[0_0_6px_#34d399]" />
                <UserIcon className="w-3 h-3 text-neutral-400" />
                <span className="font-mono text-neutral-200 font-medium">
                  {user.display_name || user.email.split('@')[0]}
                </span>
              </div>
              <Button
                size="sm"
                variant="ghost"
                onClick={logout}
                className="h-7 text-xs text-neutral-400 hover:text-white"
                title="Sign out of ForgeLAB"
              >
                <LogOut className="w-3.5 h-3.5 mr-1" />
                <span>Sign Out</span>
              </Button>
            </>
          ) : (
            <>
              {allowGuestMode && (
                <div className="flex items-center gap-1.5 px-2 py-0.5 rounded border border-amber-500/30 bg-amber-500/10 text-[11px] text-amber-300">
                  <span className="w-1.5 h-1.5 rounded-full bg-amber-400 animate-pulse" />
                  <span className="font-medium">Guest Mode</span>
                </div>
              )}
              <Link href="/login">
                <Button size="sm" variant="ghost" className="h-7 text-xs text-neutral-300 hover:text-white">
                  Sign In
                </Button>
              </Link>
              <Link href="/register">
                <Button size="sm" variant="primary" className="h-7 text-xs">
                  Register
                </Button>
              </Link>
            </>
          )}
        </div>
      </div>
    </header>
  );
}
