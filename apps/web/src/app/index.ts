import { createApp } from 'vue';
import 'unfonts.css';
import App from '../App.vue';
import { setupRouter, setupHead, setupLocale, setupTheme, setupSanitizeHtml } from '../plugins';

export function setupApp(): void {
  const app = createApp(App);
  setupRouter(app);
  setupHead(app);
  setupLocale(app);
  setupTheme(app);
  setupSanitizeHtml(app);
  app.mount('#app');
}
