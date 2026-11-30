import { createClient } from '@connectrpc/connect';
import { createGrpcWebTransport } from '@connectrpc/connect-web';
import { CatalogService } from '../gen/catalog/v1/catalog_pb';

const fetchWithRateLimits: typeof fetch = async (input, init) => {
  for (let attempt = 0; ; attempt++) {
    const response = await fetch(input, init);
    if (response.status !== 429 || attempt >= 2) return response;

    const header = response.headers.get('Retry-After');
    const waitSeconds = Number(header);
    const wait = header && Number.isFinite(waitSeconds) ? waitSeconds * 1000 : 1000 * 2 ** attempt;
    if (wait > 15000) return response;
    await response.body?.cancel();
    await new Promise((resolve) => setTimeout(resolve, Math.max(250, wait) + Math.random() * 250));
  }
};

export function catalogClient() {
  return createClient(
    CatalogService,
    createGrpcWebTransport({
      baseUrl: globalThis.location.origin + '/api',
      useBinaryFormat: true,
      defaultTimeoutMs: 15000,
      fetch: fetchWithRateLimits,
    }),
  );
}

export function downloadMedia(url: string): Promise<Response> {
  return fetchWithRateLimits(url, { signal: AbortSignal.timeout(20000) });
}
