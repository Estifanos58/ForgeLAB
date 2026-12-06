import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import {
  getConfiguredSiteUrl,
  getDeploymentMode,
  isFullAppMode,
  isMarketingMode,
} from '../src/lib/config/deployment-mode.ts';
import { getWebSocketUrl } from '../src/lib/websocket/config.ts';
import { apiFetch, apiFetchBlob } from '../src/lib/api/base.ts';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const frontendRoot = path.resolve(__dirname, '..');

test('deployment-mode helpers resolve marketing vs full modes accurately', () => {
  assert.equal(getDeploymentMode({}), 'full');
  assert.equal(isFullAppMode({}), true);
  assert.equal(isMarketingMode({}), false);

  assert.equal(getDeploymentMode({ NEXT_PUBLIC_APP_MODE: 'marketing' }), 'marketing');
  assert.equal(isMarketingMode({ NEXT_PUBLIC_APP_MODE: 'marketing' }), true);
  assert.equal(isFullAppMode({ NEXT_PUBLIC_APP_MODE: 'marketing' }), false);

  assert.equal(getDeploymentMode({ FORGELAB_FRONTEND_MODE: 'marketing' }), 'marketing');
  assert.equal(getDeploymentMode({ NEXT_PUBLIC_APP_MODE: 'full' }), 'full');
});

test('getConfiguredSiteUrl returns configured origin without inventing a domain', () => {
  assert.equal(getConfiguredSiteUrl({}), null);
  assert.equal(
    getConfiguredSiteUrl({ NEXT_PUBLIC_SITE_URL: 'https://forgelab.example.org/docs' }),
    'https://forgelab.example.org'
  );
  // Localhost NEXT_PUBLIC_APP_URL is not promoted as canonical site URL
  assert.equal(
    getConfiguredSiteUrl({ NEXT_PUBLIC_APP_MODE: 'marketing', NEXT_PUBLIC_APP_URL: 'http://localhost:3000' }),
    null
  );
});

test('marketing mode blocks apiFetch, apiFetchBlob, and WebSocket localhost:8080 resolution', async () => {
  const prevMode = process.env.NEXT_PUBLIC_APP_MODE;
  const originalFetch = globalThis.fetch;
  let networkCalls = 0;

  globalThis.fetch = async () => {
    networkCalls++;
    return new Response('{}', { status: 200 });
  };

  process.env.NEXT_PUBLIC_APP_MODE = 'marketing';
  try {
    assert.equal(getWebSocketUrl(), '');

    await assert.rejects(
      () => apiFetch('/api/auth/me'),
      (err) => err?.status === 503 && err?.data?.marketing_mode_only === true
    );
    await assert.rejects(
      () => apiFetchBlob('/api/projects/p1/volumes/v1/backup'),
      (err) => err?.status === 503 && err?.data?.marketing_mode_only === true
    );
    assert.equal(networkCalls, 0, 'marketing mode must never issue backend network requests');
  } finally {
    globalThis.fetch = originalFetch;
    if (prevMode === undefined) {
      delete process.env.NEXT_PUBLIC_APP_MODE;
    } else {
      process.env.NEXT_PUBLIC_APP_MODE = prevMode;
    }
  }
});

test('public marketing pages and layout do not depend on AuthProvider or /api/auth/*', () => {
  const filesToCheck = [
    'src/app/layout.tsx',
    'src/app/(marketing)/page.tsx',
    'src/components/layout/navbar.tsx',
    'src/components/layout/footer.tsx',
    'src/components/marketing/hero-section.tsx',
    'src/components/marketing/cta-section.tsx',
  ];

  for (const relPath of filesToCheck) {
    const content = fs.readFileSync(path.join(frontendRoot, relPath), 'utf8');
    assert.ok(!content.includes('AuthProvider'), `${relPath} must not import or use AuthProvider`);
    assert.ok(!content.includes('useAuth'), `${relPath} must not call useAuth`);
    assert.ok(!content.includes('/api/auth'), `${relPath} must not reference /api/auth`);
  }

  const footerContent = fs.readFileSync(
    path.join(frontendRoot, 'src/components/layout/footer.tsx'),
    'utf8'
  );
  assert.ok(!/\bMIT\b/i.test(footerContent), 'footer must not claim MIT licensing');
  assert.ok(/All rights reserved/i.test(footerContent), 'footer must reference repository license terms');

  const modeSource = fs.readFileSync(
    path.join(frontendRoot, 'src/lib/config/deployment-mode.ts'),
    'utf8'
  );
  assert.ok(
    modeSource.includes('process.env.NEXT_PUBLIC_APP_MODE'),
    'deployment-mode.ts must access process.env.NEXT_PUBLIC_APP_MODE directly for Next.js client inlining'
  );
});
