import { createClient } from '@connectrpc/connect';
import { createGrpcWebTransport } from '@connectrpc/connect-web';
import { CatalogService } from '../gen/catalog/v1/catalog_pb';
import { catalogRoutes } from './routes';

const routes: Record<keyof typeof CatalogService.method, { alias: string }> = catalogRoutes;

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
      interceptors: [
        (next) => (request) => {
          // This transport serves only the methods defined in CatalogService.
          const method = request.method.localName as keyof typeof routes;
          return next({ ...request, url: new URL(routes[method].alias, request.url).href });
        },
      ],
    }),
  );
}

export function downloadMedia(url: string): Promise<Response> {
  return fetchWithRateLimits(url, { signal: AbortSignal.timeout(20000) });
}
