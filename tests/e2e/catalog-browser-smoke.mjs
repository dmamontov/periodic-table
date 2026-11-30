import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { createRequire } from 'node:module';

const require = createRequire(import.meta.url);
const { chromium } = require(process.env.PLAYWRIGHT_MODULE ?? 'playwright');
const spectrumId = process.env.SPECTRUM_ID ?? 'browser-test-spectrum';
const url = process.env.SITE_URL ?? 'http://localhost:3003';
const browser = await chromium.launch({
  executablePath: process.env.CHROMIUM_EXECUTABLE || undefined,
});
const context = await browser.newContext({ locale: 'ru-RU', viewport: { width: 1440, height: 960 } });

try {
  const mediaResponses = [];
  context.on('response', (response) => {
    if (new URL(response.url()).pathname.startsWith('/media/')) mediaResponses.push(response);
  });
  const home = await context.newPage();
  const responses = [];
  home.on('response', (response) => {
    if (new URL(response.url()).pathname.startsWith('/api/')) responses.push(response);
  });
  await home.goto(url);
  await home.locator('.periodic-table').waitFor();
  await home.waitForFunction(
    () => document.documentElement.dataset.offline === 'ready' && navigator.serviceWorker.controller,
    undefined,
    { timeout: 90000 },
  );
  for (const path of ['/api/catalog/version', '/api/catalog/snapshot']) {
    assert.ok(
      responses.some((response) => new URL(response.url()).pathname === path
        && response.request().method() === 'POST' && response.ok()
        && response.headers()['content-type']?.includes('application/grpc-web')),
      `the browser used gRPC-Web at ${path}`,
    );
  }

  assert.ok(mediaResponses.length > 0, 'the first visit downloaded media');
  assert.equal(mediaResponses.filter((response) => response.status() === 429).length, 0, 'the first visit got no media throttling');
  assert.equal(await home.locator('html').evaluate((html) => html.classList.contains('pwa-standalone')), false);
  const invalidApi = await context.newPage();
  assert.equal((await invalidApi.goto(new URL('/api/unknown', url).href)).status(), 404);
  await invalidApi.close();

  await context.addInitScript(() => {
    Object.defineProperty(navigator, 'standalone', { value: true });
  });
  await context.setOffline(true);
  const element = await context.newPage();
  await element.goto(url + '/el/U');
  await element.waitForURL('**/element/u');
  assert.equal(await element.locator('html').evaluate((html) => html.classList.contains('pwa-standalone')), true);
  await element.waitForFunction(() => {
    const image = document.querySelector('.element-sidebar__image');
    return image?.complete && image.naturalWidth > 0;
  });
  const gridImage = element.locator('.element-sidebar__grid-image').first();
  assert.match(await gridImage.getAttribute('src'), /^\/assets\/[^/]+\.gif$/);
  await element.waitForFunction(() => {
    const grid = document.querySelector('.element-sidebar__grid-image');
    return grid?.complete && grid.naturalWidth > 0;
  });
  await element.locator('.collection-gamma-spectrum__chart').first().waitFor();
  const downloadLink = element.locator('a.collection-gamma-spectrum__download').first();
  const xml = await downloadLink.getAttribute('href');
  assert.match(xml, /^\/media\/[0-9a-f]{64}$/);
  for (const path of [xml, `/collection-spectra/${spectrumId}.xml`]) {
    const data = await element.evaluate(async (href) => {
      const response = await fetch(href);
      return { status: response.status, xml: await response.text() };
    }, path);
    assert.equal(data.status, 200);
    assert.match(data.xml, /<ResultDataFile/);
  }
  const [download] = await Promise.all([element.waitForEvent('download'), downloadLink.click()]);
  assert.equal(await download.failure(), null);
  assert.match(await readFile(await download.path(), 'utf8'), /<ResultDataFile/);
  const collection = await context.newPage();
  await collection.goto(url + '/collection');
  await collection.locator('.collection-panel__title').waitFor();
  console.log('gRPC-Web, complete offline cache, direct element route, photo, crystal grid, gamma chart and XML verified');
} finally {
  await browser.close();
}
