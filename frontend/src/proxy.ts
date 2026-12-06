import { NextResponse } from 'next/server';
import type { NextRequest } from 'next/server';
import { isMarketingMode } from '@/lib/config/deployment-mode';

/**
 * Next.js 16 Proxy convention for request interception at the network boundary.
 * Replaces the deprecated middleware.ts convention.
 */
export function proxy(request: NextRequest) {
  if (isMarketingMode()) {
    return NextResponse.next();
  }

  const { pathname } = request.nextUrl;
  const accessToken = request.cookies.get('forgelab_access_token');
  const refreshToken = request.cookies.get('forgelab_refresh_token');
  const hasSession = Boolean(accessToken?.value || refreshToken?.value);

  // Protected application routes
  const isProtectedRoute = pathname.startsWith('/dashboard') || pathname.startsWith('/projects');

  // Authentication entry routes
  const isAuthRoute = pathname === '/login' || pathname === '/register';

  // Redirect /projects directly to /dashboard
  if (pathname === '/projects' || pathname === '/projects/') {
    return NextResponse.redirect(new URL('/dashboard', request.url));
  }

  if (isAuthRoute && hasSession && accessToken?.value) {
    return NextResponse.redirect(new URL('/dashboard', request.url));
  }

  return NextResponse.next();
}

export const config = {
  matcher: ['/dashboard/:path*', '/projects/:path*', '/login', '/register'],
};
