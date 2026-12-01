import type { Element } from '../../typings/element/element';
import type { Locale, LocaleMessages } from '../../locales/types';
import { catalog } from '../../catalog/current';
import { storedElementDetails } from '../../catalog/elements';

const MAX_RESULTS = 8;
const LOCALES: Locale[] = ['ru', 'en', 'zh'];

export function searchElements(query: string, elements: readonly Element[], messages: LocaleMessages): Element[] {
  const q = query.trim().toLowerCase();
  if (!q) return [];

  const otherLocaleNames = LOCALES.filter((locale) => catalog.names[locale] !== messages.elements).map(
    (locale) => catalog.names[locale],
  );

  const ranked: { element: Element; rank: number }[] = [];

  for (const element of elements) {
    const symbol = element.symbol.toLowerCase();
    const number = String(element.number);
    const name = (messages.elements[element.symbol] ?? '').toLowerCase();
    const latin = (storedElementDetails[element.symbol]?.overview?.latinName ?? '').toLowerCase();

    let rank = -1;
    if (symbol === q || number === q) rank = 0;
    else if (symbol.startsWith(q)) rank = 1;
    else if (name.startsWith(q)) rank = 2;
    else if (name.includes(q)) rank = 3;
    else if (
      latin.startsWith(q) ||
      otherLocaleNames.some((names) => (names[element.symbol] ?? '').toLowerCase().startsWith(q))
    )
      rank = 4;
    else if (
      latin.includes(q) ||
      otherLocaleNames.some((names) => (names[element.symbol] ?? '').toLowerCase().includes(q))
    )
      rank = 5;
    else if (number.startsWith(q)) rank = 6;

    if (rank >= 0) ranked.push({ element, rank });
  }

  ranked.sort((a, b) => a.rank - b.rank || a.element.number - b.element.number);

  return ranked.slice(0, MAX_RESULTS).map((r) => r.element);
}
