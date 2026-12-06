import { NextRequest, NextResponse } from 'next/server';
import { extractClientIp } from '@/lib/api/trusted-proxy';
import { isMarketingMode } from '@/lib/config/deployment-mode';
import { SITE_CONFIG } from '@/lib/config/site';

export const dynamic = 'force-dynamic';

function getBackendBaseUrl(): string {
  return process.env.BACKEND_INTERNAL_URL || process.env.BACKEND_URL || 'http://localhost:8080';
}

function getTrustedProxies(): string[] {
  const envVal = process.env.RATE_LIMIT_TRUSTED_PROXIES || process.env.TRUSTED_PROXIES || '';
  const parsed = envVal
    .split(',')
    .map((s) => s.trim())
    .filter(Boolean);
  if (parsed.length === 0 && process.env.NODE_ENV !== 'production') {
    return ['127.0.0.1', '::1', 'localhost'];
  }
  return parsed;
}

async function handleProxy(request: NextRequest) {
  if (isMarketingMode()) {
    return NextResponse.json(
      {
        error: 'Backend API routes are disabled in public marketing mode.',
        code: 'MARKETING_MODE_ONLY',
        message:
          'ForgeLAB is a self-hosted platform. Clone the repository and run it locally or on your own server to enable the control-plane API.',
        repository: SITE_CONFIG.repositoryUrl,
      },
      { status: 503 }
    );
  }

  const backendBase = getBackendBaseUrl();
  const pathname = request.nextUrl.pathname;
  const search = request.nextUrl.search;
  const targetUrl = `${backendBase}${pathname}${search}`;

  // Forward incoming headers, excluding hop-by-hop headers and untrusted client forwarding headers
  const forwardedHeaders = new Headers();
  request.headers.forEach((value, key) => {
    const lowerKey = key.toLowerCase();
    if (
      lowerKey === 'host' ||
      lowerKey === 'connection' ||
      lowerKey === 'keep-alive' ||
      lowerKey === 'transfer-encoding' ||
      lowerKey === 'upgrade' ||
      lowerKey.startsWith('x-forwarded-') ||
      lowerKey === 'x-real-ip' ||
      lowerKey === 'forwarded' ||
      lowerKey === 'cf-connecting-ip'
    ) {
      return; // Strip hop-by-hop and client-supplied forwarding headers
    }
    forwardedHeaders.set(key, value);
  });

  // Explicitly ensure Cookie and Authorization are preserved
  const cookieHeader = request.headers.get('cookie');
  if (cookieHeader) {
    forwardedHeaders.set('cookie', cookieHeader);
  }
  const authHeader = request.headers.get('authorization');
  if (authHeader) {
    forwardedHeaders.set('authorization', authHeader);
  }

  // Derive authoritative client IP using trusted-proxy model
  const trustedProxies = getTrustedProxies();
  const isDev = process.env.NODE_ENV !== 'production';
  const clientIp = extractClientIp(request.headers, trustedProxies, isDev);
  const proto = request.nextUrl.protocol.replace(':', '') || 'http';
  const host = request.headers.get('host') || 'localhost:3000';

  forwardedHeaders.set('x-forwarded-for', clientIp);
  forwardedHeaders.set('x-forwarded-proto', proto);
  forwardedHeaders.set('x-forwarded-host', host);
  forwardedHeaders.set('forwarded', `for=${clientIp};proto=${proto};host=${host}`);

  // Handle body
  const isBodyAllowed = request.method !== 'GET' && request.method !== 'HEAD';
  const body = isBodyAllowed ? request.body : undefined;

  const fetchOptions: RequestInit & { duplex?: 'half' } = {
    method: request.method,
    headers: forwardedHeaders,
    body,
    redirect: 'manual', // Preserve 3xx redirects without internally following
    signal: request.signal,
  };

  if (body) {
    fetchOptions.duplex = 'half';
  }

  let backendResponse: Response;
  try {
    backendResponse = await fetch(targetUrl, fetchOptions);
  } catch (err: any) {
    if (err?.name === 'AbortError' || request.signal?.aborted) {
      return NextResponse.json(
        { error: 'Request cancelled or timed out before backend responded' },
        { status: 504 }
      );
    }
    return NextResponse.json(
      { error: `Backend service unavailable: ${err?.message || 'connection failed'}` },
      { status: 502 }
    );
  }

  // Build response headers
  const responseHeaders = new Headers();
  backendResponse.headers.forEach((value, key) => {
    const lower = key.toLowerCase();
    // Do not pass set-cookie here; handle it via getSetCookie() to prevent comma concatenation
    if (lower !== 'set-cookie' && lower !== 'content-encoding' && lower !== 'content-length') {
      responseHeaders.set(key, value);
    }
  });

  // Explicitly preserve backend Location header
  const location = backendResponse.headers.get('location');
  if (location) {
    responseHeaders.set('location', location);
  }

  // Explicitly preserve backend Set-Cookie headers
  const getSetCookie = (backendResponse.headers as any).getSetCookie;
  if (typeof getSetCookie === 'function') {
    const cookies: string[] = getSetCookie.call(backendResponse.headers);
    for (const c of cookies) {
      responseHeaders.append('set-cookie', c);
    }
  } else {
    const rawSetCookie = backendResponse.headers.get('set-cookie');
    if (rawSetCookie) {
      responseHeaders.set('set-cookie', rawSetCookie);
    }
  }

  return new NextResponse(backendResponse.body, {
    status: backendResponse.status,
    statusText: backendResponse.statusText,
    headers: responseHeaders,
  });
}

export const GET = handleProxy;
export const POST = handleProxy;
export const PUT = handleProxy;
export const PATCH = handleProxy;
export const DELETE = handleProxy;
export const OPTIONS = handleProxy;
export const HEAD = handleProxy;
