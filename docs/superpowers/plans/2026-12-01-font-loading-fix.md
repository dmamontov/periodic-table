# Font Loading Fix Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Устранить дёрганье шрифтов (FOUT с многоступенчатыми рефлоу) при жёсткой перезагрузке Chrome с очисткой кэша.

**Architecture:** Шрифты PT Sans (4 woff2: latin/cyrillic × 400/700) переезжают из fontsource-зависимости в `apps/web/public/fonts/`. `@font-face` с `unicode-range` пишутся вручную в entry CSS (`src/styles/index.css`) — они попадают в рендер-блокирующий `<link>` в `<head>` вместо ленивого JS-чанка `app-*.css`. `<link rel="preload" as="font">` в `index.html` запускает загрузку шрифтов параллельно с HTML/JS. Fallback-метрики (fontaine/capsize) устраняют сдвиг layout'а при swap'е.

**Tech Stack:** Vite 8, Vue 3, vanilla CSS, Playwright для проверки.

**Spec:** Решения владельца от 2026-12-01: стратегия «preload + inline @font-face + fallback-метрики», `font-display: swap` остаётся; реализация вручную без плагина; зависимости `@fontsource/pt-sans` и `unplugin-fonts` удаляются; `OFL.txt` копируется рядом со шрифтами; после реализации — релиз v1.0.7 + деплой по процедуре из AGENTS.md.

## Global Constraints

- Комментарии в коде запрещены (правило проекта от 2026-12-01); исключений для CSS-комментариев нет.
- `font-display: swap` сохраняется во всех `@font-face`.
- `unicode-range` копируется из fontsource CSS дословно (cyrillic и latin, они одинаковы для 400 и 700).
- Код входа/dev-сервер не нужен; вся работа в git-worktree.
- `pnpm check` (typecheck + lint + test:coverage 100%) обязан проходить.

## Review Focus

- Кириллица без `unicode-range`: если два `@font-face` одного family/weight перекрываются, последний выигрывает целиком и кириллица рендерится fallback'ом. Тест: Playwright-проверка, что `.app-header`/таблица рендерятся шрифтом с глифами PT Sans (шрифт загружен и применён), а не system-ui.
- Preload без `crossorigin`: шрифты требуют CORS-режима загрузки; preload без атрибута даст double-download. Тест: в Network не должно быть двух запросов одного woff2.
- Незакрытый импорт `unfonts.css` после удаления плагина сломает сборку. Тест: `pnpm build` проходит.
- Preload всех 4 файлов обязателен (RU-страница использует обе subset'а: кириллицу и латиницу/цифры).

---

### Task 1: Ручные @font-face + preload + удаление unfonts/fontsource

**Files:**
- Create: `apps/web/public/fonts/pt-sans-cyrillic-400-normal.woff2` (копия из `apps/web/node_modules/@fontsource/pt-sans/files/`)
- Create: `apps/web/public/fonts/pt-sans-cyrillic-700-normal.woff2`
- Create: `apps/web/public/fonts/pt-sans-latin-400-normal.woff2`
- Create: `apps/web/public/fonts/pt-sans-latin-700-normal.woff2`
- Create: `apps/web/public/fonts/LICENSE.txt` (копия `apps/web/node_modules/@fontsource/pt-sans/LICENSE`)
- Modify: `apps/web/src/styles/index.css` (перед `:root`)
- Modify: `apps/web/src/styles/index.css:8` (`--font-body`)
- Modify: `apps/web/index.html` (после `<meta name="theme-color">`)
- Modify: `apps/web/src/app/index.ts:2` (удалить `import 'unfonts.css'`)
- Modify: `apps/web/src/env.d.ts:28` (удалить `declare module 'unfonts.css'`)
- Modify: `apps/web/vite.config.ts:113-130` (удалить `Unfonts({...})` и импорт `Unfonts`)
- Modify: `apps/web/package.json` (удалить `@fontsource/pt-sans` и `unplugin-fonts`)

**Interfaces:**
- Produces: CSS-переменная `--font-body: 'PT Sans', 'PT Sans fallback', system-ui, -apple-system, sans-serif;` — все потребители (`font-family: var(--font-body)`) не меняются.

- [ ] **Step 1: Скопировать файлы шрифтов и лицензию**

```bash
mkdir -p apps/web/public/fonts
cp apps/web/node_modules/@fontsource/pt-sans/files/pt-sans-{cyrillic,latin}-{400,700}-normal.woff2 apps/web/public/fonts/
cp apps/web/node_modules/@fontsource/pt-sans/LICENSE apps/web/public/fonts/LICENSE.txt
```

- [ ] **Step 2: Добавить @font-face в `apps/web/src/styles/index.css`**

Вставить в начало файла (до `*, ...`) 6 блоков: 4 основных с `unicode-range` + 5 fallback-блоков fontaine (это единый fallback «PT Sans fallback», браузер берёт первый доступный local()). Точное содержимое:

```css
@font-face {
  font-family: 'PT Sans';
  font-style: normal;
  font-display: swap;
  font-weight: 400;
  src: url('/fonts/pt-sans-cyrillic-400-normal.woff2') format('woff2');
  unicode-range: U+0301,U+0400-045F,U+0490-0491,U+04B0-04B1,U+2116;
}

@font-face {
  font-family: 'PT Sans';
  font-style: normal;
  font-display: swap;
  font-weight: 700;
  src: url('/fonts/pt-sans-cyrillic-700-normal.woff2') format('woff2');
  unicode-range: U+0301,U+0400-045F,U+0490-0491,U+04B0-04B1,U+2116;
}

@font-face {
  font-family: 'PT Sans';
  font-style: normal;
  font-display: swap;
  font-weight: 400;
  src: url('/fonts/pt-sans-latin-400-normal.woff2') format('woff2');
  unicode-range: U+0000-00FF,U+0131,U+0152-0153,U+02BB-02BC,U+02C6,U+02DA,U+02DC,U+0304,U+0308,U+0329,U+2000-206F,U+20AC,U+2122,U+2191,U+2193,U+2212,U+2215,U+FEFF,U+FFFD;
}

@font-face {
  font-family: 'PT Sans';
  font-style: normal;
  font-display: swap;
  font-weight: 700;
  src: url('/fonts/pt-sans-latin-700-normal.woff2') format('woff2');
  unicode-range: U+0000-00FF,U+0131,U+0152-0153,U+02BB-02BC,U+02C6,U+02DA,U+02DC,U+0304,U+0308,U+0329,U+2000-206F,U+20AC,U+2122,U+2191,U+2193,U+2212,U+2215,U+FEFF,U+FFFD;
}

@font-face {
  font-family: "PT Sans fallback";
  src: local("Segoe UI"), local("Segoe UI Regular"), local("SegoeUI-Regular"), local("SegoeUI");
  size-adjust: 97.2123%;
  ascent-override: 104.7192%;
  descent-override: 28.3915%;
  line-gap-override: 0%;
}

@font-face {
  font-family: "PT Sans fallback";
  src: local("Helvetica Neue"), local("Helvetica Neue Regular"), local("HelveticaNeue-Regular"), local("HelveticaNeue");
  size-adjust: 95.7778%;
  ascent-override: 106.2877%;
  descent-override: 28.8167%;
  line-gap-override: 0%;
}

@font-face {
  font-family: "PT Sans fallback";
  src: local("Arial"), local("Arial Regular"), local("Arial-Regular"), local("ArialMT");
  size-adjust: 96.68%;
  ascent-override: 105.2959%;
  descent-override: 28.5478%;
  line-gap-override: 0%;
}

@font-face {
  font-family: "PT Sans fallback";
  src: local("Noto Sans"), local("Noto Sans Regular"), local("NotoSans-Regular");
  size-adjust: 90.9283%;
  ascent-override: 111.9564%;
  descent-override: 30.3536%;
  line-gap-override: 0%;
}

@font-face {
  font-family: "PT Sans fallback";
  src: local("Liberation Sans"), local("Liberation Sans Regular"), local("LiberationSans-Regular");
  size-adjust: 96.68%;
  ascent-override: 105.2959%;
  descent-override: 28.5478%;
  line-gap-override: 0%;
}
```

(Fallback-блоки — канонический вывод fontaine `generateFontFace` по capsize-метрикам PT Sans: ascent 1018, descent −276, lineGap 0, unitsPerEm 1000, xWidthAvg 431; источник и проверка — `readMetrics`/`getMetricsForFamily('PT Sans')`.)

- [ ] **Step 3: Обновить `--font-body` в `apps/web/src/styles/index.css:8`**

```css
  --font-body: 'PT Sans', 'PT Sans fallback', system-ui, -apple-system, sans-serif;
```

- [ ] **Step 4: Добавить preload в `apps/web/index.html`**

После строки `<meta name="theme-color" content="#ffffff" />` вставить:

```html
    <link rel="preload" as="font" type="font/woff2" href="/fonts/pt-sans-cyrillic-400-normal.woff2" crossorigin />
    <link rel="preload" as="font" type="font/woff2" href="/fonts/pt-sans-cyrillic-700-normal.woff2" crossorigin />
    <link rel="preload" as="font" type="font/woff2" href="/fonts/pt-sans-latin-400-normal.woff2" crossorigin />
    <link rel="preload" as="font" type="font/woff2" href="/fonts/pt-sans-latin-700-normal.woff2" crossorigin />
```

- [ ] **Step 5: Удалить unfonts/fontsource**

- `apps/web/src/app/index.ts`: удалить строку `import 'unfonts.css'`
- `apps/web/src/env.d.ts`: удалить строку `declare module 'unfonts.css'`
- `apps/web/vite.config.ts`: удалить импорт `Unfonts` и весь блок `Unfonts({...})` в plugins
- `pnpm --dir apps/web remove @fontsource/pt-sans unplugin-fonts`

- [ ] **Step 6: Проверить сборку и линт**

Run: `pnpm check`
Expected: typecheck, lint, tests с 100% покрытием — все зелёные.

- [ ] **Step 7: Проверить рендер шрифтов локально (жёсткая загрузка с пустым кэшем)**

Собрать и поднять preview (`pnpm --dir apps/web build && pnpm --dir apps/web preview --port 4199`), затем Playwright-скрипт (контекст с пустым кэшем, `locale: 'ru-RU'`, viewport 1440×900):

Assertions:
1. В HTML 4 `<link rel="preload" as="font">` с href `/fonts/…woff2`.
2. `document.fonts.ready` → есть загруженные faces `PT Sans` 400 и 700 (status `loaded`).
3. Ни один woff2 не запрошен дважды (нет двойной загрузки preload vs CSS).
4. `getComputedStyle(document.body).fontFamily` содержит `'PT Sans'`.
5. Информационно: количество layout-shift записей PerformanceObserver за первые 2 с — для отчёта до/после.

- [ ] **Step 8: Commit**

```bash
git add apps/web/public/fonts apps/web/src/styles/index.css apps/web/index.html apps/web/src/app/index.ts apps/web/src/env.d.ts apps/web/vite.config.ts apps/web/package.json pnpm-lock.yaml
git commit -m "fix: load PT Sans via preload and metric-matched fallback instead of lazy unfonts chunk"
```

### Task 2: Релиз v1.0.7 и деплой

**Files:** нет изменений кода; операционная задача.

**Interfaces:**
- Consumes: процедура из `AGENTS.md` («Релизы и деплой», шаги 1–8, обкатана на v1.0.6).

- [ ] **Step 1: Бамп версий** — `"version": "1.0.7"` в `package.json` и `apps/web/package.json` одним коммитом `chore: bump version to 1.0.7`, push в main.
- [ ] **Step 2: Тег и релиз** — `git tag -a v1.0.7 <commit> && git push origin v1.0.7`, `gh release create v1.0.7 --generate-notes --title v1.0.7`.
- [ ] **Step 3–8: Деплой** — шаги 2–8 процедуры AGENTS.md: бэкапы БД + снапшоты compose, `git archive` тега на сервер, сборка трёх образов 1.0.7, staging на 3004 + пиксельная сверка против прода (0 px, `img.decode()`, нормализация `.app-footer__year`), переключение compose, верификация (healthy, `192.168.31.122:3003`, gRPC-web `grpc-status: 0`, футер `1.0.7`), чистка staging/build-каталога, `compose-after-v1.0.7.yml`.

Критерий успеха деплоя: пиксельная сверка 0 px (шрифты в загруженном состоянии рендерятся идентично; fallback-метрики влияют только на момент до свапа) + при жёсткой перезагрузке прод-страницы woff2 запрашиваются по preload из HTML.
