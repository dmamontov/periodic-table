import { readFile } from 'node:fs/promises';
import { expect, test, type Locator, type Response } from '@playwright/test';

const rpcPaths = ['/api/catalog/version', '/api/catalog/snapshot'];

test('downloads the catalog over gRPC-Web and opens the collection offline', async ({ page, context }) => {
  await test.step('Download the catalog and cache its media', async () => {
    const media: Response[] = [];
    context.on('response', (response) => {
      if (new URL(response.url()).pathname.startsWith('/media/')) {
        media.push(response);
      }
    });

    const rpc = rpcPaths.map((path) =>
      page.waitForResponse(
        (response) => new URL(response.url()).pathname === path && response.request().method() === 'POST',
      ),
    );
    const [responses] = await Promise.all([Promise.all(rpc), page.goto('/')]);
    await expect(page.locator('.periodic-table')).toBeVisible();
    for (const response of responses) {
      expect(response.status(), response.url()).toBe(200);
      expect(response.headers()['content-type']).toContain('application/grpc-web');
    }
    await expect(page.locator('html')).toHaveAttribute('data-offline', 'ready', { timeout: 90_000 });
    await expect.poll(() => page.evaluate(() => Boolean(navigator.serviceWorker.controller))).toBe(true);
    expect(media.length).toBeGreaterThan(0);
    expect(media.filter((response) => response.status() === 429).map((response) => response.url())).toEqual([]);
    await expect(page.locator('html')).not.toHaveClass(/\bpwa-standalone\b/);
  });

  const element = await test.step('Open an element from its legacy URL with the network disabled', async () => {
    await context.addInitScript(() => {
      Object.defineProperty(navigator, 'standalone', { value: true });
    });
    await context.setOffline(true);
    const elementPage = await context.newPage();
    await elementPage.goto('/el/U');
    await expect(elementPage).toHaveURL(/\/element\/u$/);
    await expect(elementPage.locator('html')).toHaveClass(/\bpwa-standalone\b/);
    await expectImageLoaded(elementPage.locator('.element-sidebar__image'));
    const grid = elementPage.locator('.element-sidebar__grid-image').first();
    await expect(grid).toHaveAttribute('src', /^\/assets\/[^/]+\.gif$/);
    await expectImageLoaded(grid);
    await expect(elementPage.locator('.collection-gamma-spectrum__chart').first()).toBeVisible();
    return elementPage;
  });

  await test.step('Read and download the original XML offline', async () => {
    const spectrumId = process.env.E2E_SPECTRUM_ID;
    if (!spectrumId) {
      throw new Error('Missing the synthetic spectrum ID');
    }
    const downloadLink = element.getByRole('link', { name: 'Скачать', exact: true }).first();
    await expect(downloadLink).toHaveAttribute('href', /^\/media\/[0-9a-f]{64}$/);
    const canonical = await downloadLink.evaluate((link: HTMLAnchorElement) => link.pathname);
    const fixtureXml = await readFile(new URL('../../../backend/tests/fixtures/spectrum.xml', import.meta.url), 'utf8');
    for (const path of [canonical, `/collection-spectra/${spectrumId}.xml`]) {
      const data = await element.evaluate(async (href) => {
        const response = await fetch(href);
        return { status: response.status, xml: await response.text() };
      }, path);
      expect(data.status, path).toBe(200);
      expect(data.xml, path).toBe(fixtureXml);
    }

    const [download] = await Promise.all([element.waitForEvent('download'), downloadLink.click()]);
    expect(await download.failure()).toBeNull();
    expect(await readFile(await download.path(), 'utf8')).toBe(fixtureXml);
  });

  await test.step('Open the collection directly while offline', async () => {
    const collection = await context.newPage();
    await collection.goto('/collection');
    await expect(collection.locator('.collection-panel__title')).toBeVisible();
  });
});

async function expectImageLoaded(image: Locator): Promise<void> {
  await expect(image).toBeVisible();
  await expect
    .poll(() => image.evaluate((element: HTMLImageElement) => element.complete && element.naturalWidth > 0))
    .toBe(true);
}
