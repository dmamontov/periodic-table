import type { App } from 'vue';
import { installTheme } from '../../theme';

export function setupTheme(app: App): void {
  installTheme(app);
}
