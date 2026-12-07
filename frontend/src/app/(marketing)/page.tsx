import React from 'react';
import type { Metadata } from 'next';
import { Navbar } from '@/components/layout/navbar';
import { Footer } from '@/components/layout/footer';
import { AmbientBackdrop } from '@/components/marketing/motion-primitives';
import { HeroSection } from '@/components/marketing/hero-section';
import { ArchitectureSection } from '@/components/marketing/architecture-section';
import { FeaturesSection } from '@/components/marketing/features-section';
import { WorkflowSection } from '@/components/marketing/workflow-section';
import { QuickStartSection } from '@/components/marketing/quick-start-section';
import { FaqSection } from '@/components/marketing/faq-section';
import { CtaSection } from '@/components/marketing/cta-section';
import { getConfiguredSiteUrl, isMarketingMode } from '@/lib/config/deployment-mode';
import { FAQ_ITEMS } from '@/lib/config/faq';
import { SITE_CONFIG } from '@/lib/config/site';

const siteUrl = getConfiguredSiteUrl();
const marketingOnly = isMarketingMode();

export const metadata: Metadata = {
  title: {
    absolute: `${SITE_CONFIG.name} — Self-Hosted Docker Application Deployment Platform`,
  },
  description: SITE_CONFIG.description,
  ...(marketingOnly && siteUrl
    ? {
        alternates: {
          canonical: '/',
        },
      }
    : {}),
};

export default function MarketingPage() {
  const canonicalUrl = siteUrl || SITE_CONFIG.repositoryUrl;

  const structuredData = marketingOnly
    ? {
        '@context': 'https://schema.org',
        '@graph': [
          {
            '@type': 'WebSite',
            '@id': `${canonicalUrl}#website`,
            name: SITE_CONFIG.name,
            url: canonicalUrl,
            description: SITE_CONFIG.description,
            publisher: {
              '@type': 'Person',
              name: 'Estifanos Kebe',
              url: SITE_CONFIG.repositoryUrl,
            },
          },
          {
            '@type': ['SoftwareApplication', 'SoftwareSourceCode'],
            '@id': `${canonicalUrl}#software`,
            name: SITE_CONFIG.name,
            applicationCategory: 'DeveloperApplication',
            operatingSystem: 'Linux, macOS, Windows',
            description: SITE_CONFIG.description,
            url: canonicalUrl,
            downloadUrl: SITE_CONFIG.repositoryUrl,
            codeRepository: SITE_CONFIG.repositoryUrl,
            programmingLanguage: ['Go', 'TypeScript'],
            author: {
              '@type': 'Person',
              name: 'Estifanos Kebe',
              url: SITE_CONFIG.repositoryUrl,
            },
          },
          {
            '@type': 'FAQPage',
            '@id': `${canonicalUrl}#faq`,
            mainEntity: FAQ_ITEMS.map((item) => ({
              '@type': 'Question',
              name: item.question,
              acceptedAnswer: {
                '@type': 'Answer',
                text: item.answer,
              },
            })),
          },
        ],
      }
    : null;

  return (
    <div className="relative flex flex-col min-h-screen bg-[#07080b] text-foreground overflow-x-clip">
      {structuredData && (
        <script
          type="application/ld+json"
          dangerouslySetInnerHTML={{ __html: JSON.stringify(structuredData) }}
        />
      )}
      <AmbientBackdrop />
      <Navbar />
      <main id="main-content" className="relative z-10 flex-1">
        <HeroSection />
        <ArchitectureSection />
        <FeaturesSection />
        <WorkflowSection />
        <QuickStartSection />
        <FaqSection />
        <CtaSection />
      </main>
      <Footer />
    </div>
  );
}
