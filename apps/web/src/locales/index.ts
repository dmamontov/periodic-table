import { computed, inject, watch, type App, type InjectionKey } from 'vue';
import { useStorage } from '@vueuse/core';
import { collectionName as collectionNameConfig } from '../config/site';
import { getSymbolByNumber } from '../utils/element/lookup';
import { resolveLocalizedLabel } from '../utils/localizedLabel';
import {
  detectLocale,
  formatMass as formatMassFor,
  isLocale,
  resolveElementName,
  resolveLegendLabel,
} from '../utils/locale';
import { catalog } from '../catalog/current';
import ru from './langs/ru';
import en from './langs/en';
import zh from './langs/zh';
import type { Locale, LocaleMessages } from './types';

const STORAGE_KEY = 'periodic-table-locale';

export const localeMessages: Record<Locale, LocaleMessages> = {
  ru: { ...ru, elements: catalog.names.ru },
  en: { ...en, elements: catalog.names.en },
  zh: { ...zh, elements: catalog.names.zh },
};

export const localeOptions: { value: Locale; label: string }[] = [
  { value: 'ru', label: 'Рус' },
  { value: 'en', label: 'EN' },
  { value: 'zh', label: '中文' },
];

type SidebarStringKey = {
  [K in keyof LocaleMessages['sidebar']]: LocaleMessages['sidebar'][K] extends string ? K : never;
}[keyof LocaleMessages['sidebar']];

type LocaleContext = ReturnType<typeof createLocale>;

const localeKey: InjectionKey<LocaleContext> = Symbol('locale');

function createLocale() {
  // The serializer rejects invalid stored values exactly like the previous readStorage validator.
  // The old code wrote the locale on install via its immediate watch (overwriting even an invalid
  // stored value); writeDefaults still seeds an absent key with the detected locale, the parity
  // delta being that an invalid stored value now survives until the user changes the locale.
  const fallback = detectLocale(navigator.language);
  const locale = useStorage<Locale>(STORAGE_KEY, fallback, localStorage, {
    serializer: {
      read: (raw) => (isLocale(raw) ? raw : fallback),
      write: (value) => value,
    },
    // Cross-tab locale sync never existed with the old writeStorage wiring, so keep it off.
    listenToStorageChanges: false,
  });
  const messages = computed(() => localeMessages[locale.value]);

  watch(
    locale,
    (value) => {
      document.documentElement.lang = value === 'zh' ? 'zh-CN' : value;
    },
    { immediate: true },
  );

  function setLocale(next: Locale) {
    locale.value = next;
  }

  function tLegend(id: string) {
    return resolveLegendLabel(messages.value, id);
  }

  function tCategories(key: keyof LocaleMessages['categories']) {
    return messages.value.categories[key];
  }

  function tSidebar(key: SidebarStringKey) {
    return messages.value.sidebar[key];
  }

  function tElement(number: number) {
    return resolveElementName(messages.value, getSymbolByNumber(number));
  }

  function formatMass(mass: string) {
    return formatMassFor(locale.value, mass);
  }

  const collectionName = computed(() => resolveLocalizedLabel(collectionNameConfig, locale.value));

  return {
    locale,
    messages,
    setLocale,
    tLegend,
    tCategories,
    tSidebar,
    tElement,
    formatMass,
    collectionName,
  };
}

export function installLocale(app: App) {
  const locale = createLocale();
  app.provide(localeKey, locale);
  return locale;
}

export function useLocale() {
  // Explicit null default suppresses Vue's own "injection not found" warning - the check right
  // below already throws a clearer, purpose-specific error for the same condition.
  const locale = inject(localeKey, null);
  if (!locale) throw new Error('useLocale must be used within locale provider');
  return locale;
}
