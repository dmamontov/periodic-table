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
  it.each([
    ['getCatalogVersion', '/api/catalog/version'],
    ['getCatalogSnapshot', '/api/catalog/snapshot'],
  ] as const)('sends %s as gRPC-Web to %s', async (method, path) => {
    const fetch = vi.fn<typeof globalThis.fetch>().mockResolvedValue(new Response(null, { status: 503 }));
    vi.stubGlobal('fetch', fetch);

    await expect(catalogClient()[method]({})).rejects.toThrow();
    expect(fetch).toHaveBeenCalledOnce();
    const [url, init] = fetch.mock.calls[0]!;
    expect(url).toBe(`http://localhost${path}`);
    expect(init?.method).toBe('POST');
    expect(new Headers(init?.headers).get('content-type')).toBe('application/grpc-web+proto');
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
