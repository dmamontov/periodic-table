import type { LocalizedLabel } from '../utils/localizedLabel';

/** Collection name — used in the panel, the element detail card, and the category filter. */
export const collectionName: LocalizedLabel = {
  ru: 'Коллекция Мамонтова',
  en: 'Mamontov Collection',
  zh: '马蒙托夫收藏',
};

/** Site title (browser tab, SEO). */
export const siteTitle: LocalizedLabel = {
  ru: 'Мамонтов — коллекция элементов',
  en: 'Mamontov — Element Collection',
  zh: '马蒙托夫 — 元素收藏',
};

/** Site address — used for canonical/OpenGraph links. */
export { siteUrl } from './site-url.json';
