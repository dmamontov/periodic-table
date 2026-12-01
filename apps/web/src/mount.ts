import { createApp } from 'vue';
import { createHead } from '@unhead/vue/client';
import 'unfonts.css';
import App from './App.vue';
import { router } from './router';
import { installLocale } from './locales';
import { installTheme } from './theme';
import { installSanitizeHtml } from './sanitize';

const app = createApp(App);
app.use(router);
app.use(createHead());
installLocale(app);
installTheme(app);
installSanitizeHtml(app);
app.mount('#app');
