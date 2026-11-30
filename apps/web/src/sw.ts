/// <reference lib="webworker" />
import { clientsClaim } from 'workbox-core';
import { createHandlerBoundToURL, precacheAndRoute } from 'workbox-precaching';
import { NavigationRoute, registerRoute } from 'workbox-routing';
import { MEDIA_CACHE, readOfflineCatalog, synchronizeCatalog } from './catalog/offline';
import { mediaUrl } from './catalog/current';
import { MediaKind } from './gen/catalog/v1/catalog_pb';

declare const self: ServiceWorkerGlobalScope;

self.addEventListener('install', (event) => {
  // The old static worker must keep serving existing installations until the first
  // API-backed catalog is complete. A new installation may show the UI immediately.
  event.waitUntil(
    (async () => {
      if (self.registration.active && !(await readOfflineCatalog())) await synchronizeCatalog();
      await self.skipWaiting();
    })(),
  );
});

clientsClaim();
precacheAndRoute(self.__WB_MANIFEST);

registerRoute(
  ({ url, sameOrigin }) => sameOrigin && /^\/media\/[0-9a-f]{64}$/.test(url.pathname),
  async ({ request }) => (await (await caches.open(MEDIA_CACHE)).match(request)) ?? fetch(request),
);

registerRoute(
  ({ url, sameOrigin }) => sameOrigin && /^\/collection-spectra\/[a-z0-9-]+\.xml$/.test(url.pathname),
  async ({ url, request }) => {
    try {
      const snapshot = await readOfflineCatalog();
      const id = url.pathname.slice('/collection-spectra/'.length, -4);
      const file = snapshot?.media.find((item) => item.kind === MediaKind.GAMMA_SPECTRUM && item.logicalId === id);
      if (file) {
        const response = await (await caches.open(MEDIA_CACHE)).match(mediaUrl(file.sha256));
        if (response) return response;
      }
    } catch {
      // An unavailable browser store leaves the online legacy redirect usable.
    }
    return fetch(request);
  },
);

registerRoute(
  new NavigationRoute(createHandlerBoundToURL('/index.html'), {
    denylist: [/^\/api\//, /^\/media\//, /^\/collection-spectra\//, /^\/catalog\.v1\./],
  }),
);
