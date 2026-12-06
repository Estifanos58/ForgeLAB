import React from 'react';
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
import { getConfiguredSiteUrl } from '@/lib/config/deployment-mode';
import { SITE_CONFIG } from '@/lib/config/site';

export default function MarketingPage() {
  const siteUrl = getConfiguredSiteUrl();

  const softwareStructuredData = {
    '@context': 'https://schema.org',
    '@type': 'SoftwareApplication',
    name: SITE_CONFIG.name,
    applicationCategory: 'DeveloperApplication',
    operatingSystem: 'Linux, macOS, Windows',
    description: SITE_CONFIG.description,
    url: siteUrl || SITE_CONFIG.repositoryUrl,
    downloadUrl: SITE_CONFIG.repositoryUrl,
    author: {
      '@type': 'Person',
      name: 'Estifanos Kebe',
      url: SITE_CONFIG.repositoryUrl,
    },
  };

  return (
    <div className="relative flex flex-col min-h-screen bg-[#06070a] text-foreground overflow-x-clip">
      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{ __html: JSON.stringify(softwareStructuredData) }}
      />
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
