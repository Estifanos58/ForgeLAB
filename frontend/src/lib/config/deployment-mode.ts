export type ForgeLabDeploymentMode = 'marketing' | 'full';

/**
 * Resolves the active frontend deployment mode.
 *
 * IMPORTANT: When `env` is omitted, direct `process.env.NEXT_PUBLIC_*` property
 * accesses are intentionally used so Next.js inlines them into client bundles
 * at build time.
 *
 * - 'marketing': Public website mode. No backend, database, Docker Engine,
 *   or control-plane API is available. Auth, dashboard, and API routes are disabled.
 * - 'full': Self-hosted full application mode with Go backend, auth, dashboard,
 *   WebSockets, and Local Agent support.
 */
export function getDeploymentMode(
  env?: Record<string, string | undefined>
): ForgeLabDeploymentMode {
  const raw = (
    env
      ? env.NEXT_PUBLIC_APP_MODE ||
        env.FORGELAB_FRONTEND_MODE ||
        env.NEXT_PUBLIC_DEPLOYMENT_MODE ||
        'full'
      : process.env.NEXT_PUBLIC_APP_MODE ||
        process.env.NEXT_PUBLIC_DEPLOYMENT_MODE ||
        (typeof window === 'undefined' ? process.env.FORGELAB_FRONTEND_MODE : undefined) ||
        'full'
  )
    .trim()
    .toLowerCase();

  if (raw === 'marketing' || raw === 'public' || raw === 'website') {
    return 'marketing';
  }
  return 'full';
}

export function isMarketingMode(
  env?: Record<string, string | undefined>
): boolean {
  return getDeploymentMode(env) === 'marketing';
}

export function isFullAppMode(
  env?: Record<string, string | undefined>
): boolean {
  return getDeploymentMode(env) === 'full';
}

/**
 * Returns the configured canonical production site URL if explicitly provided
 * via environment variables, without inventing a domain.
 */
export function getConfiguredSiteUrl(
  env?: Record<string, string | undefined>
): string | null {
  const candidate = (
    (env ? env.NEXT_PUBLIC_SITE_URL : process.env.NEXT_PUBLIC_SITE_URL) || ''
  ).trim();
  if (candidate) {
    try {
      const parsed = new URL(candidate);
      return parsed.origin;
    } catch {
      return null;
    }
  }

  // Only fall back to NEXT_PUBLIC_APP_URL if in marketing mode and non-local
  const appUrlRaw = (
    (env ? env.NEXT_PUBLIC_APP_URL : process.env.NEXT_PUBLIC_APP_URL) || ''
  ).trim();
  if (isMarketingMode(env) && appUrlRaw) {
    try {
      const parsed = new URL(appUrlRaw);
      if (parsed.hostname !== 'localhost' && parsed.hostname !== '127.0.0.1') {
        return parsed.origin;
      }
    } catch {
      return null;
    }
  }

  return null;
}
