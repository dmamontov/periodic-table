/// <reference types="vite/client" />
/// <reference types="vite-plugin-pwa/client" />

declare const __APP_VERSION__: string;

interface ImportMetaEnv {
  readonly VITE_SITE_URL: string;
  readonly VITE_SITE_TITLE_EN: string;
  readonly VITE_SITE_TITLE_RU: string;
  readonly VITE_SITE_TITLE_ZH: string;
  readonly VITE_COLLECTION_NAME_EN: string;
  readonly VITE_COLLECTION_NAME_RU: string;
  readonly VITE_COLLECTION_NAME_ZH: string;
}

declare module '*.vue' {
  import type { DefineComponent } from 'vue';

  const component: DefineComponent<object, object, unknown>;
  export default component;
}

declare module '*.svg' {
  const src: string;
  export default src;
}

declare module 'unfonts.css';
