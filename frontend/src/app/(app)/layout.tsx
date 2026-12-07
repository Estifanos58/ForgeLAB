import React from 'react';
import type { Metadata } from 'next';
import { isMarketingMode } from '@/lib/config/deployment-mode';
import { SelfHostedRequiredView } from '@/components/marketing/self-hosted-required-view';
import { AppAuthShell } from '@/components/providers/app-auth-shell';

export const metadata: Metadata = {
  title: 'Console',
  robots: {
    index: false,
    follow: false,
    nocache: true,
  },
};

export default function AppLayout({ children }: { children: React.ReactNode }) {
  if (isMarketingMode()) {
    return (
      <SelfHostedRequiredView
        section="Operational Console & Dashboard"
        routeHint="/dashboard"
      />
    );
  }

  return <AppAuthShell>{children}</AppAuthShell>;
}
