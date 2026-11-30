import type { LocalizedLabel } from '../utils/localizedLabel';

export const collectionName: LocalizedLabel = {
  en: import.meta.env.VITE_COLLECTION_NAME_EN,
  ru: import.meta.env.VITE_COLLECTION_NAME_RU,
  zh: import.meta.env.VITE_COLLECTION_NAME_ZH,
};

export const siteTitle: LocalizedLabel = {
  en: import.meta.env.VITE_SITE_TITLE_EN,
  ru: import.meta.env.VITE_SITE_TITLE_RU,
  zh: import.meta.env.VITE_SITE_TITLE_ZH,
};

export const siteUrl = import.meta.env.VITE_SITE_URL.replace(/\/+$/, '');
