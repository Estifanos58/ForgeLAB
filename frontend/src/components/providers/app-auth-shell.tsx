'use client';

import React from 'react';
import { AuthProvider } from '@/features/auth/auth-context';
import { useAuth } from '@/features/auth/use-auth';

function AppAuthGate({ children }: { children: React.ReactNode }) {
  const { loading } = useAuth();

  if (loading) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-background text-neutral-400">
        <div className="animate-pulse text-sm">Loading ForgeLAB...</div>
      </div>
    );
  }

  return <>{children}</>;
}

export function AppAuthShell({ children }: { children: React.ReactNode }) {
  return (
    <AuthProvider>
      <AppAuthGate>{children}</AppAuthGate>
    </AuthProvider>
  );
}
