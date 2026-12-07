import type { Metadata, Viewport } from 'next';
import { GeistSans } from 'geist/font/sans';
import { GeistMono } from 'geist/font/mono';
import './globals.css';
import { getConfiguredSiteUrl, isMarketingMode } from '@/lib/config/deployment-mode';
import { SITE_CONFIG } from '@/lib/config/site';

const siteUrl = getConfiguredSiteUrl();
const marketingOnly = isMarketingMode();

export const viewport: Viewport = {
  themeColor: '#07080b',
  colorScheme: 'dark',
};

export const metadata: Metadata = {
  ...(siteUrl ? { metadataBase: new URL(siteUrl) } : {}),
  title: {
    default: `${SITE_CONFIG.name} — Self-Hosted Docker Application Deployment Platform`,
    template: `%s | ${SITE_CONFIG.name}`,
  },
  description: SITE_CONFIG.description,
  applicationName: SITE_CONFIG.name,
  authors: [{ name: SITE_CONFIG.author, url: SITE_CONFIG.repositoryUrl }],
  creator: SITE_CONFIG.author,
  keywords: [
    'ForgeLAB',
    'self-hosted deployment platform',
    'Docker deployment',
    'container deployment',
    'local-first PaaS',
    'developer infrastructure',
    'Docker Compose',
    'multi-service orchestration',
    'blue-green deployment',
    'automatic rollback',
    'Go control plane',
  ],
  openGraph: {
    type: 'website',
    locale: 'en_US',
    siteName: SITE_CONFIG.name,
    title: `${SITE_CONFIG.name} — ${SITE_CONFIG.tagline}`,
    description: SITE_CONFIG.description,
    ...(marketingOnly && siteUrl ? { url: siteUrl } : {}),
  },
  twitter: {
    card: 'summary_large_image',
    title: `${SITE_CONFIG.name} — ${SITE_CONFIG.tagline}`,
    description: SITE_CONFIG.description,
  },
  robots: marketingOnly
    ? {
        index: true,
        follow: true,
        googleBot: {
          index: true,
          follow: true,
        },
      }
    : {
        index: false,
        follow: false,
        nocache: true,
      },
  icons: {
    icon: [
      { url: '/favicon.ico', sizes: 'any' },
      { url: '/icon.svg', type: 'image/svg+xml' },
    ],
  },
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en" className={`dark scroll-smooth ${GeistSans.variable} ${GeistMono.variable}`}>
      <body className="min-h-screen bg-background text-foreground font-sans antialiased selection:bg-emerald-500/20 selection:text-emerald-100">
        {children}
      </body>
    </html>
  );
}
