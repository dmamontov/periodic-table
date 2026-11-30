import { readFileSync } from 'node:fs';
import { defineConfig } from 'vite';
import vue from '@vitejs/plugin-vue';
import Unfonts from 'unplugin-fonts/vite';
import { VitePWA } from 'vite-plugin-pwa';
import { catalogRoutes, catalogServicePath } from './src/catalog/routes';
import { collectionName, siteTitle } from './src/data/siteConfig';
import { resolveLocalizedLabel } from './src/utils/localizedLabel';

const { version: appVersion } = JSON.parse(readFileSync(new URL('./package.json', import.meta.url), 'utf8')) as {
  version: string;
};
const catalogTarget = process.env.CATALOG_API_URL ?? 'http://localhost:8080';

// https://vite.dev/config/
export default defineConfig({
  define: {
    __APP_VERSION__: JSON.stringify(appVersion),
  },
  server: {
    proxy: {
      [catalogServicePath]: catalogTarget,
      '/media/': catalogTarget,
      '/collection-spectra/': catalogTarget,
      ...Object.fromEntries(
        Object.values(catalogRoutes).map(({ alias, procedure }) => [
          `^${alias}(?:\\?|$)`,
          { target: catalogTarget, rewrite: (path: string) => path.replace(alias, procedure) },
        ]),
      ),
    },
  },
  plugins: [
    vue(),
    VitePWA({
      registerType: 'autoUpdate',
      strategies: 'injectManifest',
      srcDir: 'src',
      filename: 'sw.ts',
      includeAssets: ['favicon.svg', 'apple-touch-icon.png', 'pwa-192.png', 'pwa-512.png'],
      manifest: {
        name: resolveLocalizedLabel(siteTitle, 'ru'),
        short_name: resolveLocalizedLabel(collectionName, 'ru'),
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
    Unfonts({
      fontsource: {
        families: [
          {
            name: 'PT Sans',
            weights: [400, 700],
            styles: ['normal'],
            subset: 'cyrillic',
          },
          {
            name: 'PT Sans',
            weights: [400, 700],
            styles: ['normal'],
            subset: 'latin',
          },
        ],
      },
    }),
  ],
});
