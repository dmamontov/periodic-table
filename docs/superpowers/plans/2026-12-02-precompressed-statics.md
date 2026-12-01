# Precompressed Static Assets (Brotli + gzip) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Предсжатие статики (Brotli + gzip) при сборке и отдача готовых версий nginx'ом — быстрее отдача, ноль сжатия на лету.

**Architecture:** Сжатие — vite-плагин `vite-plugin-compression2` на этапе сборки (`.br` brotli q11, `.gz` gzip 9 рядом с исходником). Отдача — штатные механизмы nginx: `brotli_static on` (модуль `nginx-mod-http-brotli` из пакетов Alpine) + `gzip_static on` (встроен). nginx сам парсит `Accept-Encoding` (q-значения, q=0), ставит `Content-Encoding` и `Vary`. Свой код парсинга не пишется — для nginx-отдачи это анти-паттерн (решение владельца после исследования).

**Tech Stack:** vite-plugin-compression2 2.x, nginx 1.30.8 (alpine:3.24 packages) + nginx-mod-http-brotli, Docker multi-stage.

**Spec:** Решения владельца 2026-12-02: вариант «Alpine nginx + пакет brotli»; скрипт сжатия — готовый плагин вместо самописного; уровни gzip 9 / brotli q11; порог 1 КБ; оригиналы не удаляются. Эталон promt-а — family-tree — адаптирован: там Node-сервер и свой парсинг, у нас nginx и штатные модули.

## Global Constraints

- Комментарии в коде запрещены (правило проекта); существующие комментарии в nginx.conf не удалять.
- Оригинальные файлы в dist не удаляются (`deleteOriginalAssets: false`).
- `.br`/`.gz` не должны попасть в precache service worker'а (глобы `globPatterns` матчат по расширениям — не менять так, чтобы они совпали).
- `pnpm check` обязан проходить.
- Dockerfile production-стадия меняется с `nginx:1.31-alpine` на `alpine:3.24` + apk nginx (1.30.8) — brotli-модуль Alpine несовместим с официальным образом (проверено `nginx -t`, версия модуля 1.30.8 ≠ 1.31).

## Review Focus

- Механизм envsubst official-образа (`/etc/nginx/templates/default.conf.template` + `NGINX_ENVSUBST_FILTER`) отсутствует в Alpine-пакете nginx — плейсхолдер `${API_UPSTREAM}` должен разрешаться на этапе сборки (sed) или конфиг бейкается; иначе nginx стартует с литеральным `${API_UPSTREAM}` и api недостижим. Проверка: `docker run` образа + `curl /` и gRPC-прокси внутри контейнера.
- `load_module` должен указывать на реальный путь модуля в Alpine (`/usr/lib/nginx/modules/…`), до `http {}`.
- `brotli_static on` + `gzip_static on` должны действовать во всех location со статикой (`/assets/`, `sw.js`, `manifest.webmanifest`, `/index.html`, `/`) — директивы уровня `server` наследуются; убедиться, что ни один location не переопределяет их off.
- Плагин должен сжать и `public/`-файлы (favicon.svg, шрифты в `public/fonts/`), а не только bundle-ассеты — проверить состав `.br`/`.gz` в dist после сборки.
- `.woff2`, `.png`, `.jpg`, `.webp` НЕ получают .br/.gz (дефолтный include плагина их не матчит; проверить фактически).

---

### Task 1: Плагин предсжатия в сборке

**Files:**
- Modify: `apps/web/package.json` (devDependency `vite-plugin-compression2`)
- Modify: `apps/web/vite.config.ts` (плагин в plugins после vitePWA)
- Test: `tests/vite/precompress.test.ts` (новый; см. Step 3 — если плагин покрывает всё, тест вырождается в проверку конфига сборки, см. ниже)

**Interfaces:**
- Produces: в `dist/` рядом с каждым текстовым ассетом (js/css/svg/html/xml/json/webmanifest, размером ≥ 1 КБ) лежат `<file>.br` и `<file>.gz`; оригиналы на месте; `.woff2`/`.png`/`.jpg`/`.webp` без копий.

- [ ] **Step 1: Установить плагин**

`pnpm --dir apps/web add -D vite-plugin-compression2`

- [ ] **Step 2: Включить в `apps/web/vite.config.ts`**

После плагина VitePWA:

```ts
compression({
  algorithms: [
    defineAlgorithm('gzip', { level: 9 }),
    defineAlgorithm('brotliCompress', { params: { [BROTLI_PARAM_QUALITY]: 11 } }),
  ],
  threshold: 1024,
}),
```

Импорты: `import { compression, defineAlgorithm } from 'vite-plugin-compression2'` и `BROTLI_PARAM_QUALITY` из `node:zlib` (`import { constants as zlibConstants } from 'node:zlib'` → `zlibConstants.BROTLI_PARAM_QUALITY`). `skipIfLargerOrEqual` остаётся дефолтным (true), `deleteOriginalAssets` — дефолт (false).

- [ ] **Step 3: Проверить состав dist**

Сборка `pnpm --dir apps/web build`, затем проверки (командой/скриптом, не руками):
1. `dist/assets/index-*.js.br`, `.gz` существуют и меньше исходника.
2. `dist/index.html.br`, `dist/sw.js.br`, `dist/manifest.webmanifest.br`, `dist/sitemap.xml.br` существуют.
3. `dist/fonts/*.woff2.br` и `dist/favicon.svg.br` существуют (public-файлы сжимаются — если плагин их НЕ сжимает, это блокер: включить их через `artifacts`/дополнительный проход и сообщить контроллеру).
4. Ни один `.woff2`/`.png`/`.jpg`/`.webp` не имеет `.br`/`.gz`.
5. Файлов `.br`/`.gz` нет в `dist/precached-manifest` sw-манифесте (проверить, что `sw.js` не содержит строк `.js.br`).

- [ ] **Step 4: pnpm check**

Run: `pnpm check` — зелёный (плагин не влияет на покрытие; config — не в coverage-зонах).

- [ ] **Step 5: Commit**

```bash
git add apps/web/package.json pnpm-lock.yaml apps/web/vite.config.ts
git commit -m "build: precompress dist assets as brotli and gzip copies"
```

Примечание к тестам из промпта: юнит-тесты на парсинг Accept-Encoding и выбор кодировки не пишутся — эта логика теперь в nginx (штатные `brotli_static`/`gzip_static`), её верификация — curl-проверки на staging в Task 3. Это осознанное отклонение от промпта, одобренное владельцем.

### Task 2: nginx с brotli_static/gzip_static (alpine-пакеты)

**Files:**
- Modify: `apps/web/Dockerfile` (production-стадия)
- Modify: `apps/web/nginx.conf` (директивы предсжатой отдачи)

**Interfaces:**
- Consumes: dist с `.br`/`.gz` из Task 1.
- Produces: образ `periodic-table-web` на базе `alpine:3.24` с nginx 1.30.8, отдающий предсжатые файлы; наружный контракт (порты, пути, заголовки безопасности) не меняется.

- [ ] **Step 1: Обновить production-стадию Dockerfile**

```dockerfile
FROM alpine:3.24 AS production
RUN apk add --no-cache nginx=1.30.8-r1 nginx-mod-http-brotli=1.30.8-r1
COPY --chmod=644 apps/web/nginx.conf /etc/nginx/http.d/default.conf
COPY --from=build --chmod=0555 /app/apps/web/dist /usr/share/nginx/html
EXPOSE 3000
CMD ["nginx", "-g", "daemon off;"]
```

Точный Alpine-bake: плейсхолдер `${API_UPSTREAM}` разрешается на этапе сборки (в конфиге заменить на литерал `api:8080` — значение константно во всех окружениях; резолвер 127.0.0.11 остаётся для `resolve`). Проверить актуальные версии пакетов `nginx`/`nginx-mod-http-brotli` в alpine:3.24 (`docker run --rm alpine:3.24 apk search -e 'nginx(-mod-http-brotli)?$'`) и запинить ровно их. Убрать `ENV NGINX_ENVSUBST_FILTER`/`ENV API_UPSTREAM`. Проверить, что в alpine-пакете nginx есть всё, что использует конфиг (limit_req/limit_conn/proxy_cache — стандартные модули, входят в пакет; эмпирически: `nginx -t` на реальном конфиге в контейнере).

- [ ] **Step 2: Включить отдачу в `apps/web/nginx.conf`**

В `server` (до location-ов):

```nginx
    gzip_static on;
    gzip_vary on;
    brotli_static on;
```

Существующий on-the-fly `gzip on` + `gzip_types` оставить как фолбэк для статических файлов без предсжатой копии. `load_module /usr/lib/nginx/modules/ngx_http_brotli_static_module.so;` — самое начало файла (alpine-nginx грузит модули отсюда; проверь фактический путь `find /usr/lib/nginx/modules -name '*brotli*'`).

- [ ] **Step 3: Локальная контейнерная проверка**

Собрать образ web (target production) из корня репо и прогнать:
1. `docker run -d -p 127.0.0.1:3199:3000 <image>` (без API — статику это не мешает отдавать).
2. `curl -sI -H 'Accept-Encoding: br' http://127.0.0.1:3199/assets/<какой-то js>` → `Content-Encoding: br`, `Vary: Accept-Encoding`, `200`.
3. `curl -sI -H 'Accept-Encoding: gzip' ...` → `Content-Encoding: gzip`.
4. `curl -sI -H 'Accept-Encoding: identity' ...` → без `Content-Encoding`.
5. `curl -s --compressed http://127.0.0.1:3199/` → HTML распаковывается, совпадает с `dist/index.html` по сути (маркер `<div id="app">`).
6. `Accept-Encoding: gzip;q=0, br` → `Content-Encoding: br`.
7. Тело `.br`-файла реально brotli: `curl -s -H 'Accept-Encoding: br' ... | brotli -d | head` не падает (или сравнить байты с dist `.br`).
8. `index.html` отдаётся с его no-cache заголовками и CSP (наследуются из location).

- [ ] **Step 4: pnpm check + Commit**

```bash
git add apps/web/Dockerfile apps/web/nginx.conf
git commit -m "build: serve precompressed assets via brotli_static and gzip_static"
```

### Task 3: Релиз v1.0.9 и деплой

**Files:** нет изменений кода; операционная задача (контроллер).

- [ ] **Step 1: Бамп 1.0.9, push main, тег v1.0.9, GitHub release.**
- [ ] **Step 2: Деплой по процедуре AGENTS.md** (бэкапы → git archive → сборка трёх образов → staging на 3004). Дополнительно на staging: curl-проверки Step 3 из Task 2 против staging-порта + пиксельная сверка против прода (0 px; сжатие не меняет контент).
- [ ] **Step 3: Переключение, верификация** (healthy, футер 1.0.9, gRPC `grpc-status: 0`, `curl -sI -H 'Accept-Encoding: br' https://periodic.mamontov.tech/assets/<js>` → `Content-Encoding: br` через всю цепочку NPM→nginx).
- [ ] **Step 4: Чистка** (staging, build-каталог, compose-after-снапшот).
