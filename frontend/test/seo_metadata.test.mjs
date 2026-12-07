import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import robotsImport from '../src/app/robots.ts';
import sitemapImport from '../src/app/sitemap.ts';
import { FAQ_ITEMS } from '../src/lib/config/faq.ts';

const robots = typeof robotsImport === 'function' ? robotsImport : robotsImport.default;
const sitemap = typeof sitemapImport === 'function' ? sitemapImport : sitemapImport.default;

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const frontendRoot = path.resolve(__dirname, '..');

function withEnv(vars, fn) {
  const previous = {};
  for (const [key, value] of Object.entries(vars)) {
    previous[key] = process.env[key];
    if (value === undefined) {
      delete process.env[key];
    } else {
      process.env[key] = value;
    }
  }
  try {
    return fn();
  } finally {
    for (const [key, value] of Object.entries(previous)) {
      if (value === undefined) {
        delete process.env[key];
      } else {
        process.env[key] = value;
      }
    }
  }
}

test('robots.ts blocks all indexing in full application mode', () => {
  const result = withEnv(
    { NEXT_PUBLIC_APP_MODE: 'full', NEXT_PUBLIC_SITE_URL: 'https://forgelab.example.org' },
    () => robots()
  );

  assert.deepEqual(result, {
    rules: {
      userAgent: '*',
      disallow: '/',
    },
  });
});

test('robots.ts allows public root and disallows private paths in marketing mode', () => {
  const withoutSiteUrl = withEnv(
    { NEXT_PUBLIC_APP_MODE: 'marketing', NEXT_PUBLIC_SITE_URL: undefined },
    () => robots()
  );
  assert.deepEqual(withoutSiteUrl, {
    rules: {
      userAgent: '*',
      allow: '/',
      disallow: ['/api/', '/dashboard', '/projects', '/login', '/register'],
    },
  });

  const withSiteUrl = withEnv(
    { NEXT_PUBLIC_APP_MODE: 'marketing', NEXT_PUBLIC_SITE_URL: 'https://forgelab.example.org' },
    () => robots()
  );
  assert.deepEqual(withSiteUrl, {
    rules: {
      userAgent: '*',
      allow: '/',
      disallow: ['/api/', '/dashboard', '/projects', '/login', '/register'],
    },
    sitemap: 'https://forgelab.example.org/sitemap.xml',
  });
});

test('sitemap.ts returns empty in full mode and when NEXT_PUBLIC_SITE_URL is unset', () => {
  const fullMode = withEnv(
    { NEXT_PUBLIC_APP_MODE: 'full', NEXT_PUBLIC_SITE_URL: 'https://forgelab.example.org' },
    () => sitemap()
  );
  assert.deepEqual(fullMode, []);

  const marketingWithoutUrl = withEnv(
    { NEXT_PUBLIC_APP_MODE: 'marketing', NEXT_PUBLIC_SITE_URL: undefined, NEXT_PUBLIC_APP_URL: 'http://localhost:3000' },
    () => sitemap()
  );
  assert.deepEqual(marketingWithoutUrl, []);

  const marketingWithUrl = withEnv(
    { NEXT_PUBLIC_APP_MODE: 'marketing', NEXT_PUBLIC_SITE_URL: 'https://forgelab.example.org/landing' },
    () => sitemap()
  );
  assert.equal(marketingWithUrl.length, 1);
  assert.equal(marketingWithUrl[0].url, 'https://forgelab.example.org/');
});

test('private route-group layouts enforce noindex/nofollow and avoid duplicate brand titles', () => {
  const appLayout = fs.readFileSync(path.join(frontendRoot, 'src/app/(app)/layout.tsx'), 'utf8');
  assert.match(appLayout, /index:\s*false/);
  assert.match(appLayout, /follow:\s*false/);

  const authLayout = fs.readFileSync(path.join(frontendRoot, 'src/app/(auth)/layout.tsx'), 'utf8');
  assert.match(authLayout, /index:\s*false/);
  assert.match(authLayout, /follow:\s*false/);

  const loginPage = fs.readFileSync(path.join(frontendRoot, 'src/app/(auth)/login/page.tsx'), 'utf8');
  assert.ok(!loginPage.includes('Sign In — ForgeLAB'), 'login title should not duplicate template brand');

  const registerPage = fs.readFileSync(path.join(frontendRoot, 'src/app/(auth)/register/page.tsx'), 'utf8');
  assert.ok(!registerPage.includes('Create Account — ForgeLAB'), 'register title should not duplicate template brand');
});

test('marketing structured data and brand assets remain truthful and present', () => {
  const marketingPage = fs.readFileSync(path.join(frontendRoot, 'src/app/(marketing)/page.tsx'), 'utf8');
  assert.ok(marketingPage.includes('SoftwareApplication'));
  assert.ok(marketingPage.includes('WebSite'));
  assert.ok(marketingPage.includes('FAQPage'));
  assert.ok(!marketingPage.includes('aggregateRating'), 'must not invent ratings');
  assert.ok(!marketingPage.includes('priceCurrency'), 'must not invent pricing');
  assert.ok(FAQ_ITEMS.length >= 6, 'FAQ items should be populated');

  assert.ok(fs.existsSync(path.join(frontendRoot, 'public/favicon.ico')));
  assert.ok(fs.existsSync(path.join(frontendRoot, 'src/app/icon.svg')));
  assert.ok(fs.existsSync(path.join(frontendRoot, 'src/app/opengraph-image.tsx')));
});
