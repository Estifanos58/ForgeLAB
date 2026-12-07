import type { MetadataRoute } from 'next';
import { getConfiguredSiteUrl, isMarketingMode } from '@/lib/config/deployment-mode';

export default function sitemap(): MetadataRoute.Sitemap {
  if (!isMarketingMode()) {
    return [];
  }

  const baseUrl = getConfiguredSiteUrl();
  if (!baseUrl) {
    return [];
  }

  return [
    {
      url: `${baseUrl}/`,
      lastModified: new Date(),
      changeFrequency: 'weekly',
      priority: 1,
    },
  ];
}
