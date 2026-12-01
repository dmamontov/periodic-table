import { readFileSync } from 'node:fs';
import { constants as zlibConstants } from 'node:zlib';
import { defineConfig, loadEnv } from 'vite';
import vue from '@vitejs/plugin-vue';
import { compression, defineAlgorithm } from 'vite-plugin-compression2';
import { VitePWA } from 'vite-plugin-pwa';
import { catalogRoutes, catalogServicePath } from './src/catalog/routes';

const { version: appVersion } = JSON.parse(readFileSync(new URL('./package.json', import.meta.url), 'utf8')) as {
  version: string;
};
const catalogTarget = process.env.CATALOG_API_URL ?? 'http://localhost:8080';

function escapeHtml(value: string): string {
  return value.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;').replaceAll('"', '&quot;');
}

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, import.meta.dirname);
  const siteUrl = env.VITE_SITE_URL.replace(/\/+$/, '');

  const catalogProxy = {
    [catalogServicePath]: catalogTarget,
    '/media/': catalogTarget,
    '/collection-spectra/': catalogTarget,
    ...Object.fromEntries(
      Object.values(catalogRoutes).map(({ alias, procedure }) => [
        `^${alias}(?:\\?|$)`,
        { target: catalogTarget, rewrite: (path: string) => path.replace(alias, procedure) },
      ]),
    ),
  };

  return {
    define: {
      __APP_VERSION__: JSON.stringify(appVersion),
    },
    server: {
      proxy: catalogProxy,
    },
    preview: {
      proxy: catalogProxy,
    },
    plugins: [
      {
        name: 'site-metadata',
        transformIndexHtml: {
          order: 'pre',
          handler(html) {
            return html
              .replaceAll('%VITE_SITE_URL%', escapeHtml(siteUrl))
              .replaceAll('%VITE_SITE_TITLE_RU%', escapeHtml(env.VITE_SITE_TITLE_RU));
          },
        },
        generateBundle() {
          this.emitFile({
            type: 'asset',
            fileName: 'robots.txt',
            source: `User-agent: *\nAllow: /\n\nSitemap: ${siteUrl}/sitemap.xml\n`,
          });
        },
      },
      vue(),
      VitePWA({
        registerType: 'autoUpdate',
        strategies: 'injectManifest',
        srcDir: 'src',
        filename: 'sw.ts',
        includeAssets: ['favicon.svg', 'apple-touch-icon.png', 'pwa-192.png', 'pwa-512.png'],
        manifest: {
          name: env.VITE_SITE_TITLE_RU,
          short_name: env.VITE_COLLECTION_NAME_RU,
          description: 'Интерактивная периодическая таблица с коллекцией элементов',
          lang: 'ru',
          theme_color: '#1a1a1a',
          background_color: '#1a1a1a',
          display: 'standalone',
          orientation: 'any',
          scope: '/',
          start_url: '/',
          icons: [
            {
              src: 'pwa-192.png',
              sizes: '192x192',
              type: 'image/png',
            },
            {
              src: 'pwa-512.png',
              sizes: '512x512',
              type: 'image/png',
            },
            {
              src: 'pwa-512.png',
              sizes: '512x512',
              type: 'image/png',
              purpose: 'maskable',
            },
            {
              src: 'favicon.svg',
              sizes: 'any',
              type: 'image/svg+xml',
              purpose: 'any',
            },
          ],
        },
        injectManifest: {
          globPatterns: ['**/*.{js,css,html,ico,png,svg,gif,jpg,jpeg,webp,woff,woff2,webmanifest}'],
          maximumFileSizeToCacheInBytes: 5 * 1024 * 1024,
        },
        devOptions: {
          enabled: false,
        },
      }),
      compression({
        include: [/\.(html|xml|css|json|js|mjs|svg|yaml|yml|toml|webmanifest)$/],
        algorithms: [
          defineAlgorithm('gzip', { level: 9 }),
          defineAlgorithm('brotliCompress', {
            params: { [zlibConstants.BROTLI_PARAM_QUALITY]: 11 },
          }),
        ],
        threshold: 1024,
      }),
    ],
  };
});
