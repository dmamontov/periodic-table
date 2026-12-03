import './styles/index.css';
import { trackIphonePortraitOrigin } from './utils/iphonePortraitOrigin';
import { initializeCatalog } from './catalog/current';
import { catalogClient } from './catalog/network';
import { fetchCatalog, readOfflineCatalog, synchronizeCatalog } from './catalog/offline';
// import from the plugins/pwa subfolder, not the plugins barrel: the barrel
// pulls router/locale, whose catalog consumers evaluate before initializeCatalog
// captures the real catalog. app/index.ts is the only barrel consumer.
import { setupPwa } from './plugins/pwa';

async function start() {
  setupPwa();
  const root = document.documentElement;
  if (root.classList.contains('pwa-iphone')) trackIphonePortraitOrigin();
  const offline = await readOfflineCatalog().catch(() => null);
  const online = async () => {
    const { version } = await catalogClient().getCatalogVersion({});
    return fetchCatalog(version);
  };
  const catalog = offline ?? (await online());

  initializeCatalog(catalog);
  const { setupApp } = await import('./app');
  setupApp();

  if (offline) root.dataset.offline = 'ready';
  let syncing = false;
  const sync = () => {
    if (syncing || !navigator.onLine) return;
    syncing = true;
    void synchronizeCatalog(catalog)
      .then(() => {
        root.dataset.offline = 'ready';
      })
      .catch(() => {
        root.dataset.offline = offline ? 'ready' : 'pending';
      })
      .finally(() => {
        syncing = false;
      });
  };
  window.addEventListener('online', sync);
  document.addEventListener('visibilitychange', () => {
    if (document.visibilityState === 'visible') sync();
  });
  window.setInterval(sync, 5 * 60 * 1000);
  sync();
}

void start().catch(() => {
  const container = document.getElementById('app');
  if (!container) return;
  const language = navigator.language.slice(0, 2);
  const retry = document.createElement('button');
  retry.textContent =
    language === 'ru'
      ? 'Повторить загрузку каталога'
      : language === 'zh'
        ? '重试加载目录'
        : 'Retry loading the catalog';
  retry.addEventListener('click', () => location.reload());
  container.append(retry);
});
