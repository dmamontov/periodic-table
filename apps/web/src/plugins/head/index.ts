import type { App } from 'vue';
import { createHead } from '@unhead/vue/client';

export function setupHead(app: App): void {
  app.use(createHead());
}
