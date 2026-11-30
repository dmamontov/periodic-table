import { afterEach, describe, expect, it, vi } from 'vitest';
import { catalogClient, downloadMedia } from '../../src/catalog/network';

afterEach(() => {
  vi.unstubAllGlobals();
  vi.useRealTimers();
});

function rateLimited(retryAfter?: string, body?: string): Response {
  return new Response(body ?? null, {
    status: 429,
    headers: retryAfter ? { 'Retry-After': retryAfter } : {},
  });
}

describe('network transport', () => {
  it('creates the browser Connect client', () => {
    expect(catalogClient().getCatalogVersion).toBeTypeOf('function');
    expect(catalogClient().getCatalogSnapshot).toBeTypeOf('function');
  });

  it('retries after the declared delay and returns the successful response', async () => {
    vi.useFakeTimers();
    const fetch = vi
      .fn<typeof globalThis.fetch>()
      .mockResolvedValueOnce(rateLimited('2', 'busy'))
      .mockResolvedValueOnce(new Response('object'));
    vi.stubGlobal('fetch', fetch);

    const response = downloadMedia('/media/example');
    await vi.advanceTimersByTimeAsync(1999);
    expect(fetch).toHaveBeenCalledTimes(1);
    await vi.runAllTimersAsync();
    expect(await (await response).text()).toBe('object');
    expect(fetch).toHaveBeenCalledTimes(2);
  });

  it('uses a bounded retry schedule for missing and malformed headers', async () => {
    vi.useFakeTimers();
    const fetch = vi
      .fn<typeof globalThis.fetch>()
      .mockResolvedValueOnce(rateLimited())
      .mockResolvedValueOnce(rateLimited('later'))
      .mockResolvedValueOnce(rateLimited());
    vi.stubGlobal('fetch', fetch);

    const response = downloadMedia('/media/example');
    await vi.runAllTimersAsync();
    expect((await response).status).toBe(429);
    expect(fetch).toHaveBeenCalledTimes(3);
  });

  it('returns longer delays without issuing a second request', async () => {
    const fetch = vi.fn<typeof globalThis.fetch>().mockResolvedValue(rateLimited('30'));
    vi.stubGlobal('fetch', fetch);
    expect((await downloadMedia('/media/example')).headers.get('Retry-After')).toBe('30');
    expect(fetch).toHaveBeenCalledTimes(1);
  });
});
