# Frontend Composables Extraction Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Extract reactive logic duplicated in components into `src/hooks` composables and pure derivations into `src/utils/collection`, with behavior preserved 1:1.

**Architecture:** Six independent refactors, each reversible and independently testable: a spectrum-fetch hook unifying three watch-fetch blocks in `CollectionGammaSpectrum.vue`, a cyclic-pager hook shared by two components, vueuse-based document keydown listeners, a sticky-header composable in `ElementSidebar.vue`, an element-share composable, and two pure data-derivation modules out of `CollectionPanel.vue`.

**Tech Stack:** Vue 3 `<script setup>`, `@vueuse/core` (already a dependency), vitest + `@vue/test-utils`, existing helpers `tests/helpers/withSetup.ts` / `mountComponent.ts`.

**Spec:** this plan (decisions fixed in the grill-me session of 2026-12-01, see "Decisions" below).

## Decisions (grill-me, fixed)

- Scope: all six items.
- `useSpectrumFetch`: specialized hook (spectrum-typed), not generic `useAsyncData`. Single stale-guard mechanism (watch `onCleanup` flag) for all call sites; `transform` option covers the background case. Behavior of the three replaced blocks preserved 1:1.
- Keydown listeners: `useEventListener` from `@vueuse/core`, no own wrapper hook.
- Sticky-nav: `useIntersectionObserver` from vueuse, wrapped in own composable `useStickyWhileScrolled`.
- Share: own `useElementShare` composable, NOT vueuse `useShare`/`useClipboard` (current behavior preserved exactly).
- `useCyclicPager`: yes.
- CollectionPanel: two utils modules (`spectrumEntries.ts`, `historyTimeline.ts`); wishlist derivation stays in the component.

## Global Constraints

- All work in a fresh git worktree, never on the main checkout. Suggested branch: `frontend-composables`. Dev port: **5197** (`PORT=5197` — next free port; record it in AGENTS.md session notes after first run).
- Package manager pnpm; run all commands from `apps/web`.
- **No comments in code** (project rule 2026-12-01): no new comments in sources, tests, or configs. Existing comments are left untouched. Functional pragmas (`/* v8 ignore next */`) are the only exception and only where coverage demands.
- Coverage thresholds are 100% lines/statements/functions/branches for `src/hooks/**`, `src/utils/**`, `src/components/**` — every new hook and util module needs full-branch tests.
- Tests must mock `src/data`/`catalog` element collections with synthetic fixtures, never import the real one (see `tests/helpers/elementFixtures.ts`, existing hook tests for the pattern).
- Verification gate for every task: `pnpm check` (typecheck + lint + test:coverage) from `apps/web`.
- Commit style: conventional commits, one commit per task.
- Use `withSetup` for hook tests (see `tests/hooks/useSpectrumDisplay.test.ts` for the established pattern).

## Review Focus

- Stale fetch races in the spectrum modal: rapid sibling navigation while a chunk fetch is in flight must never land an out-of-order response on screen. → pinned in Task 2 tests (sequential fetches, late response discarded).
- Cache poisoning by null: a failed fetch stores `null`; revisiting that id must show the cached null synchronously, not refetch. → pinned in Task 2.
- Listener leaks: unmounting `CollectionGammaSpectrum` with the zoom modal open must remove the document keydown listener; `/`-shortcut listener removed on `ElementSearch` unmount. → pinned in Task 3.
- Sticky nav false-positive: switching elements must reset `showStickyNav` to false until the user scrolls past the new sentinel. → pinned in Task 4.
- Share fallback: absence of `navigator.share` falls back to clipboard; user dismissal of the native sheet is silent (no copied state). → pinned in Task 5.
- Degenerate pager counts: count 0 (no results) and count 1 (single spectrum) — navigation must be a no-op, `canNavigate` false. → pinned in Task 1.

---

### Task 1: `useCyclicPager` + refactor two call sites

**Files:**
- Create: `apps/web/src/hooks/useCyclicPager.ts`
- Modify: `apps/web/src/components/collection/CollectionGammaSpectrum.vue` (script: replace `activeIndex`/`navigate`/`navigatePrev`/`navigateNext` lines 64–66, 102–113)
- Modify: `apps/web/src/components/layout/ElementSearch.vue` (script: replace `activeIndex` ref + `moveActive` lines 18, 42–46)
- Test: `apps/web/tests/hooks/useCyclicPager.test.ts`

**Interfaces:**
- Consumes: `cyclicIndex` from `src/utils/cyclicIndex.ts` (existing).
- Produces:
  ```ts
  export function useCyclicPager(count: Ref<number>, initial = 0): {
    index: Ref<number>;                  // initialized to `initial`
    canNavigate: ComputedRef<boolean>;   // count > 1
    navigate: (delta: number) => void;   // no-op when count < 2
    goTo: (i: number) => void;           // sets index unconditionally, no clamping
  }
  ```
- Consumes (later tasks): Task 2/3 modify `CollectionGammaSpectrum.vue` on top of this task's state.

- [ ] **Step 1: Write failing tests** in `tests/hooks/useCyclicPager.test.ts` using `withSetup`:
  - `canNavigate` is false for count 0 and 1, true for 2+.
  - `navigate(1)`/`navigate(-1)` wrap around via `cyclicIndex` semantics (e.g. index 0, count 3, `navigate(-1)` → 2).
  - `navigate` is a no-op when count ≤ 1 (index unchanged).
  - `goTo(2)` sets index to 2; `goTo` accepts any number (out-of-range values are the caller's responsibility — assert `goTo(5)` with count 3 sets 5, matching current openZoom behavior).
- [ ] **Step 2: Run** `pnpm vitest run tests/hooks/useCyclicPager.test.ts` — expect FAIL (module not found).
- [ ] **Step 3: Implement** the hook per the signature above.
- [ ] **Step 4: Refactor `CollectionGammaSpectrum.vue`**: `const { index: activeIndex, canNavigate, navigate, goTo } = useCyclicPager(siblingCount, props.siblingIndex ?? 0)`; `navigatePrev`/`navigateNext` stay as thin local functions calling `navigate(-1)`/`navigate(1)` (template uses them); `openZoom` calls `goTo(props.siblingIndex ?? 0)`.
- [ ] **Step 5: Refactor `ElementSearch.vue`**: `const { index: activeIndex, navigate: moveActive, goTo } = useCyclicPager(computed(() => results.value.length))`; `onFlyoutClose` and `onQueryInput` call `goTo(0)`. Template and keydown handlers unchanged.
- [ ] **Step 6: Run** `pnpm vitest run tests/hooks/useCyclicPager.test.ts tests/components/collection/CollectionGammaSpectrum.test.ts tests/components/layout/ElementSearch.test.ts` — all PASS.
- [ ] **Step 7: `pnpm check`** — PASS.
- [ ] **Step 8: Commit** `refactor: extract useCyclicPager composable`.

### Task 2: `useSpectrumFetch` — unify the three fetch blocks

**Files:**
- Create: `apps/web/src/hooks/useSpectrumFetch.ts`
- Modify: `apps/web/src/components/collection/CollectionGammaSpectrum.vue` (script: replace `fetchSpectrum` + the four watch blocks at lines 118–184; the `spectrum`→inline display wiring stays)
- Test: `apps/web/tests/hooks/useSpectrumFetch.test.ts`

**Interfaces:**
- Consumes: `getCollectionSpectrum` from `src/utils/collection/spectrumLoader.ts` (mocked in tests); `CollectionSpectrumData` from `src/typings/collection/spectrum.ts`.
- Produces:
  ```ts
  export interface UseSpectrumFetchOptions {
    enabled?: Ref<boolean>;                                  // default: always true
    cache?: Map<string, CollectionSpectrumData | null>;      // shared across hook instances
    transform?: (data: CollectionSpectrumData) => CollectionSpectrumData | null;
    clearOnRefetch?: boolean;        // reset data to null when a new id starts loading (default false)
    clearWhenDisabled?: boolean;     // reset data to null when enabled flips false (default false)
  }
  export function useSpectrumFetch(
    id: Ref<string | null | undefined>,
    options?: UseSpectrumFetchOptions,
  ): { data: Ref<CollectionSpectrumData | null>; pending: Ref<boolean> }
  ```
  Semantics (must match the blocks being replaced):
  - Watch is `{ immediate: true }` on `[id, enabled]`.
  - When disabled: `pending` false; `data` cleared only if `clearWhenDisabled`.
  - When enabled with falsy id: `data` null, `pending` false.
  - Cache hit: `data` set synchronously from cache (even if cached value is `null`), `pending` false, no fetch.
  - Cache miss: per `clearOnRefetch`, clear `data` first; `pending` true; fetch; store raw result in cache; apply `transform`; set `data` only if the watch context is not yet cleaned up (`onCleanup` stale flag); `pending` false.
  - Stale mechanism: watch `onCleanup` sets a stale flag (replaces the `modalFetchSeq` counter).
- Consumes (later tasks): none.

- [ ] **Step 1: Write failing tests** (`withSetup`, mock `getCollectionSpectrum` via `vi.mock('../../src/utils/collection/spectrumLoader', ...)` following `tests/hooks/useSpectrumDisplay.test.ts` mock style; use `vi.useFakeTimers`/flushes or `flushPromises`):
  - immediate fetch on mount with truthy id → `data` = fetched value, `pending` false after resolve.
  - undefined id → data null, pending never true.
  - `enabled` false at mount → no fetch; flipping true → fetch.
  - `clearWhenDisabled` true: after successful fetch, flipping enabled false clears data; false (default): data retained.
  - cache: second hook instance (or second id flip) with shared cache hits synchronously, no second fetch call, including cached `null`.
  - `clearOnRefetch`: data resets to null when id changes mid-flight; default false: previous data retained until new arrives.
  - stale guard: id changes while first fetch pending; first (slow) response must not overwrite second's data (control mock resolve order manually).
  - `transform`: returned as-is when it returns the data; null when it returns null; raw (pre-transform) value stored in cache.
- [ ] **Step 2: Run** `pnpm vitest run tests/hooks/useSpectrumFetch.test.ts` — FAIL.
- [ ] **Step 3: Implement** the hook per the semantics above.
- [ ] **Step 4: Refactor `CollectionGammaSpectrum.vue`** to four hook calls:
  1. `const { data: spectrum } = useSpectrumFetch(computed(() => props.spectrumId), { cache: modalSpectrumCache })`
  2. `const { data: background } = useSpectrumFetch(computed(() => props.backgroundSpectrumId))`
  3. `const { data: modalSpectrum } = useSpectrumFetch(activeSpectrumId, { enabled: isZoomed, cache: modalSpectrumCache, clearOnRefetch: true })`
  4. `const { data: rawModalBackground, pending: modalBackgroundPending } = useSpectrumFetch(activeBackgroundSpectrumId, { enabled: isZoomed, clearOnRefetch: true, clearWhenDisabled: true, transform: (d) => (d.measurementTimeSec > 0 ? d : null) })` with `const modalBackground = rawModalBackground` (or rename in the destructure).
  Delete `fetchSpectrum`, `modalFetchSeq`, and the four watches. Keep `modalSpectrumCache` declaration in the component.
- [ ] **Step 5: Run** `pnpm vitest run tests/hooks/useSpectrumFetch.test.ts tests/components/collection/CollectionGammaSpectrum.test.ts` — PASS (component tests must pass unchanged; if any assert on fetch-count behavior, adjust expectations only if the observable behavior is identical).
- [ ] **Step 6: `pnpm check`** — PASS.
- [ ] **Step 7: Commit** `refactor: extract useSpectrumFetch composable`.

### Task 3: vueuse `useEventListener` for document keydown

**Files:**
- Modify: `apps/web/src/components/layout/ElementSearch.vue` (replace lines 81–87: `onMounted`/`onBeforeUnmount` pair)
- Modify: `apps/web/src/components/collection/CollectionGammaSpectrum.vue` (replace lines 229–234: `watch(isZoomed, ...)` + `onUnmounted`)
- Test: existing suites only — `tests/components/layout/ElementSearch.test.ts`, `tests/components/collection/CollectionGammaSpectrum.test.ts`; extend both with one leak test each (below).

**Interfaces:**
- Consumes: `useEventListener` from `@vueuse/core` (already a dependency).
- Produces: nothing for other tasks.

- [ ] **Step 1: Add leak tests first (they should pass before and after — they pin the invariant):**
  - ElementSearch: mount, unmount, dispatch `keydown` key `/` on `document` — no router navigation / no flyout open (assert via router spy or emitted state; follow existing ElementSearch test's mocking of `useRouter`).
  - CollectionGammaSpectrum: open zoom (`isZoomed` true via props/sibling interaction used by existing tests), unmount, dispatch ArrowRight on `document` — no error, no navigation side effect observable (assert via emitted or spy on `navigatePrev`-adjacent state; follow existing test approach for arrow keys).
- [ ] **Step 2: Implement ElementSearch**: delete `onMounted`/`onBeforeUnmount` block and the two lifecycle imports if unused; `useEventListener(document, 'keydown', onGlobalKeydown)`.
- [ ] **Step 3: Implement CollectionGammaSpectrum**: replace the `watch(isZoomed, ...)` and `onUnmounted` lines with `useEventListener(document, 'keydown', (event: KeyboardEvent) => { if (isZoomed.value) onArrowKeydown(event); })`. Delete `onUnmounted` import if unused.
- [ ] **Step 4: Run** both component suites — PASS.
- [ ] **Step 5: `pnpm check`** — PASS.
- [ ] **Step 6: Commit** `refactor: use vueuse useEventListener for document keydown`.

### Task 4: `useStickyWhileScrolled` in ElementSidebar

**Files:**
- Create: `apps/web/src/hooks/useStickyWhileScrolled.ts`
- Modify: `apps/web/src/components/element/ElementSidebar.vue` (script: replace lines 185–229)
- Test: `apps/web/tests/hooks/useStickyWhileScrolled.test.ts`

**Interfaces:**
- Consumes: `useIntersectionObserver` from `@vueuse/core`.
- Produces:
  ```ts
  export function useStickyWhileScrolled(
    containerRef: Ref<HTMLElement | null>,
    sentinelRef: Ref<HTMLElement | null>,
    options: { enabled: Ref<boolean> },
  ): Ref<boolean>   // true = scroll sentinel left the container viewport → show sticky nav
  ```
  Semantics: observer root is `containerRef`, `threshold: 0`; `showStickyNav = !entry.isIntersecting` for the first entry; resets to false whenever `enabled` flips false or back on.

- [ ] **Step 1: Write failing tests** (`withSetup`; jsdom has no real IntersectionObserver — `tests/setup.ts` polyfills it, check its shape and stub `useIntersectionObserver`'s callback invocation by triggering the polyfilled observer or mocking the vueuse module; assert reset-on-disabled behavior explicitly).
- [ ] **Step 2: Run** — FAIL.
- [ ] **Step 3: Implement** the composable.
- [ ] **Step 4: Refactor `ElementSidebar.vue`**: delete `headerObserver`, `disconnectHeaderObserver`, `setupHeaderObserver`, and the IntersectionObserver watch; keep the existing watch that scrolls the container to top on element change (lines 212–225) but drop its `setupHeaderObserver` call. Call `const showStickyNav = useStickyWhileScrolled(containerRef, headerSentinelRef, { enabled: isOpen })`. Keep the `onBeforeUnmount` only if other cleanup remains (the composable owns its own teardown).
- [ ] **Step 5: Run** `pnpm vitest run tests/hooks/useStickyWhileScrolled.test.ts tests/components/element/ElementSidebar.test.ts` — PASS.
- [ ] **Step 6: `pnpm check`** — PASS.
- [ ] **Step 7: Commit** `refactor: extract useStickyWhileScrolled composable`.

### Task 5: `useElementShare` in ElementSidebar

**Files:**
- Create: `apps/web/src/hooks/useElementShare.ts`
- Modify: `apps/web/src/components/element/ElementSidebar.vue` (script: replace lines 151–180)
- Test: `apps/web/tests/hooks/useElementShare.test.ts`

**Interfaces:**
- Consumes: nothing project-specific.
- Produces:
  ```ts
  export function useElementShare(target: () => { url: string; title: string }): {
    share: () => Promise<void>;
    copied: Ref<boolean>;
  }
  ```
  Behavior (preserved from ElementSidebar): if `navigator.share` exists → `navigator.share({ title, url })`, swallow AbortError/user dismissal silently; otherwise → `navigator.clipboard.writeText(url)`, swallow errors silently; on clipboard success set `copied` true and reset after 1500 ms (clearTimeout on re-share and on unmount).

- [ ] **Step 1: Write failing tests** (`withSetup`; stub `navigator.share` / `navigator.clipboard` with `vi.spyOn`/`Object.defineProperty`; fake timers for the 1500 ms reset; assert: share-sheet path does not set copied; dismissal (rejected promise) silent; clipboard path sets copied and resets; clipboard rejection silent; second share within 1500 ms resets the previous timer).
- [ ] **Step 2: Run** — FAIL.
- [ ] **Step 3: Implement** the composable.
- [ ] **Step 4: Refactor `ElementSidebar.vue`**: `const { share, copied } = useElementShare(() => ({ url: shareUrl.value, title: \`${elementName.value} (${displaySymbol.value}) — ${resolveLocalizedLabel(siteTitle, locale.value)}\` }))`; `shareAriaLabel` reads `copied`; delete `shareCopied`, the timeout variable, the old `share()` body, and the `onBeforeUnmount(() => clearTimeout(...))` line. Template `@click="share"` unchanged.
- [ ] **Step 5: Run** `pnpm vitest run tests/hooks/useElementShare.test.ts tests/components/element/ElementSidebar.test.ts` — PASS.
- [ ] **Step 6: `pnpm check`** — PASS.
- [ ] **Step 7: Commit** `refactor: extract useElementShare composable`.

### Task 6: CollectionPanel derivations → `utils/collection`

**Files:**
- Create: `apps/web/src/utils/collection/spectrumEntries.ts`
- Create: `apps/web/src/utils/collection/historyTimeline.ts`
- Modify: `apps/web/src/components/collection/CollectionPanel.vue` (script: replace lines 56–183)
- Test: `apps/web/tests/utils/collection/spectrumEntries.test.ts`, `apps/web/tests/utils/collection/historyTimeline.test.ts`

**Interfaces:**
- Consumes: `Element`, `ElementCollection*` types from `src/typings/*`; `formatSpectrumOriginHtml` (`utils/element/isotopes`), `formatCollectionSampleLabel` (`utils/collection/labels`), `getElementRouteSymbol` (`utils/element/lookup`); `CURRENT_COLOR`/`RETAINED_COLOR`/`NOT_RETAINED_COLOR` from `theme/colors`.
- Produces (consumed by `CollectionPanel.vue` only):
  ```ts
  export type SpectrumEntryStatus = { kind: 'current' } | { kind: 'history'; retained: boolean | null | undefined } | { kind: 'alternate'; retained: boolean | null | undefined };
  export interface SpectrumEntry { symbol: string; routeSymbol: string; color: string; spectrumId: string; originHtml: string; sampleLabel: string; annotations: ...; leadShielded: ...; backgroundSpectrumId: ...; note: ...; isCurrent: boolean; isPast: boolean; isAlternate: boolean; retained: boolean | null | undefined; }
  export function buildSpectrumEntry(el: Element, physical: ElementCollectionPhysical | null | undefined, radioactive: ElementCollectionRadioactive | null | undefined, spectrum: ElementCollectionSpectrum, status: SpectrumEntryStatus, locale: Locale): SpectrumEntry;
  export function buildSpectrumEntries(elements: Element[], locale: Locale): SpectrumEntry[];
  export interface HistoryTimelineItem { key: string; element: Element; symbol: string; color: string; markerColor: string; rawDate: string; upgrade: boolean; }
  export function buildHistoryTimeline(elements: Element[]): HistoryTimelineItem[];
  export interface HistoryTimelineGroup { rawDate: string; items: HistoryTimelineItem[]; }
  export function groupTimelineByDate(items: HistoryTimelineItem[]): HistoryTimelineGroup[];
  ```
  Logic copied verbatim from `CollectionPanel.vue` lines 56–183 (three-pass ordering current→history→alternate, marker color rule, date sort desc, adjacent-date grouping). `formatWishlistSampleLabel`, `wishlistElements`, `percentOf`, and the section-collapse refs stay in the component.

- [ ] **Step 1: Write failing tests** with synthetic element fixtures (pattern: `tests/helpers/elementFixtures.ts` + existing `tests/utils/collection/*` style):
  - `buildSpectrumEntries`: element with live spectrum → one entry with `isCurrent`; element with one history entry and one alternate → ordering current-first, then history, then alternate; entries without `spectrum.id` skipped; `retained` undefined for current.
  - `buildHistoryTimeline`: mixed history+current versions, entries without `acquiredDate` skipped, `isCurrent` true only for last version, `upgrade` true when previous entry reason is `betterSample`, sorted by `rawDate` descending.
  - `groupTimelineByDate`: same-date items share a group; input order preserved within groups.
- [ ] **Step 2: Run** both — FAIL.
- [ ] **Step 3: Implement** both modules (move code verbatim; `locale` becomes a parameter instead of a composable read).
- [ ] **Step 4: Refactor `CollectionPanel.vue`**: `const spectrumElements = computed(() => buildSpectrumEntries(elements, locale.value))`; `const historyTimeline = buildHistoryTimeline(elements)`; `const historyTimelineGroups = groupTimelineByDate(historyTimeline)`; delete the moved code and now-unused imports (`formatSpectrumOriginHtml`, `getElementRouteSymbol`, `formatCollectionSampleLabel` only if still used elsewhere in the file — check wishlist path first, `CURRENT_COLOR`/`RETAINED_COLOR`/`NOT_RETAINED_COLOR`).
- [ ] **Step 5: Run** `pnpm vitest run tests/utils/collection/spectrumEntries.test.ts tests/utils/collection/historyTimeline.test.ts tests/components/collection/CollectionPanel.test.ts` — PASS.
- [ ] **Step 6: `pnpm check`** — PASS.
- [ ] **Step 7: Commit** `refactor: extract collection panel derivations to utils`.

## Out of scope

- Wishlist derivation and `percentOf` in `CollectionPanel.vue` (stays in component by decision).
- Replacing `useStorage` call sites, catalog/PWA logic, `ElementSearch` search semantics.
