import type { MetadataRoute } from 'next';
import { getConfiguredSiteUrl, isMarketingMode } from '@/lib/config/deployment-mode';

export default function robots(): MetadataRoute.Robots {
  const marketingOnly = isMarketingMode();
  const siteUrl = getConfiguredSiteUrl();

  if (!marketingOnly) {
    return {
      rules: {
        userAgent: '*',
        disallow: '/',
      },
    };
  }

  return {
    rules: {
      userAgent: '*',
      allow: '/',
      disallow: ['/api/', '/dashboard', '/projects', '/login', '/register'],
    },
    ...(siteUrl ? { sitemap: `${siteUrl}/sitemap.xml` } : {}),
  };
}
