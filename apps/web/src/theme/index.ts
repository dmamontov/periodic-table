import { computed, inject, watch, type App, type InjectionKey } from 'vue';
import { usePreferredDark, useStorage } from '@vueuse/core';
import { applyTheme, isThemePreference, resolveTheme } from '../utils/theme';
import type { ThemePreference } from '../utils/theme';

export type { ThemePreference, ResolvedTheme } from '../utils/theme';

const STORAGE_KEY = 'periodic-table-theme';

export const themeOptions: { value: ThemePreference }[] = [{ value: 'light' }, { value: 'dark' }, { value: 'auto' }];

type ThemeContext = ReturnType<typeof createTheme>;

const themeKey: InjectionKey<ThemeContext> = Symbol('theme');

function createTheme() {
  // The serializer rejects invalid stored values exactly like the previous readStorage validator.
  // The old code only persisted on setTheme (its watch was not immediate), so nothing was written
  // on install: writeDefaults: false keeps that read-only fallback until the user picks a theme.
  const theme = useStorage<ThemePreference>(STORAGE_KEY, 'auto', localStorage, {
    writeDefaults: false,
    serializer: {
      read: (raw) => (isThemePreference(raw) ? raw : 'auto'),
      write: (value) => value,
    },
    // Cross-tab theme sync never existed with the old writeStorage wiring, so keep it off.
    listenToStorageChanges: false,
  });
  const prefersDark = usePreferredDark();
  const resolvedTheme = computed(() => resolveTheme(theme.value, prefersDark.value));

  watch(
    resolvedTheme,
    (value) => {
      applyTheme(value);
    },
    { immediate: true },
  );

  function setTheme(next: ThemePreference) {
    theme.value = next;
  }

  return { theme, resolvedTheme, setTheme };
}

export function installTheme(app: App) {
  const theme = createTheme();
  app.provide(themeKey, theme);
  return theme;
}

export function useTheme() {
  // Explicit null default suppresses Vue's own "injection not found" warning - the check right
  // below already throws a clearer, purpose-specific error for the same condition.
  const theme = inject(themeKey, null);
  if (!theme) throw new Error('useTheme must be used within theme provider');
  return theme;
}
