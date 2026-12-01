import type { App } from 'vue';
import { installLocale } from '../../locales';

export function setupLocale(app: App): void {
  installLocale(app);
}
