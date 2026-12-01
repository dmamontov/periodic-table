import { formatSpectrumOriginHtml } from '../element/isotopes';
import { getElementRouteSymbol } from '../element/lookup';
import type { LocalizedLabel } from '../localizedLabel';
import type { Locale } from '../../locales/types';
import type { Element } from '../../typings/element/element';
import type {
  ElementCollectionPhysical,
  ElementCollectionRadioactive,
  ElementCollectionSpectrum,
  SpectrumAnnotation,
} from '../../typings/collection/collection';
import { formatCollectionSampleLabel } from './labels';

export type SpectrumEntryStatus =
  | { kind: 'current' }
  | { kind: 'history'; retained: boolean | null | undefined }
  | { kind: 'alternate'; retained: boolean | null | undefined };

export interface SpectrumEntry {
  symbol: string;
  routeSymbol: string;
  color: string;
  spectrumId: string;
  originHtml: string;
  sampleLabel: string;
  annotations: SpectrumAnnotation[] | null | undefined;
  leadShielded: boolean | null | undefined;
  backgroundSpectrumId: string | null | undefined;
  note: LocalizedLabel | null | undefined;
  isCurrent: boolean;
  isPast: boolean;
  isAlternate: boolean;
  retained: boolean | null | undefined;
}

export function buildSpectrumEntry(
  el: Element,
  physical: ElementCollectionPhysical | null | undefined,
  radioactive: ElementCollectionRadioactive | null | undefined,
  spectrum: ElementCollectionSpectrum,
  status: SpectrumEntryStatus,
  locale: Locale,
): SpectrumEntry {
  const originHtml = formatSpectrumOriginHtml(el.symbol, radioactive?.isotope, radioactive?.decayParent);
  return {
    symbol: el.symbol,
    routeSymbol: getElementRouteSymbol(el.symbol),
    color: el.color,
    spectrumId: spectrum.id,
    originHtml,
    sampleLabel: formatCollectionSampleLabel(physical, locale),
    annotations: spectrum.annotations,
    leadShielded: spectrum.leadShielded,
    backgroundSpectrumId: spectrum.backgroundSpectrumId,
    note: spectrum.note,
    isCurrent: status.kind === 'current',
    isPast: status.kind === 'history',
    isAlternate: status.kind === 'alternate',
    retained: status.kind === 'current' ? undefined : status.retained,
  };
}

export function buildSpectrumEntries(elements: Element[], locale: Locale): SpectrumEntry[] {
  return [
    ...elements.flatMap((el) => {
      const liveSpectrum = el.collection?.spectrum;
      if (!liveSpectrum?.id) return [];
      return [
        buildSpectrumEntry(
          el,
          el.collection?.physical,
          el.collection?.radioactive,
          liveSpectrum,
          {
            kind: 'current',
          },
          locale,
        ),
      ];
    }),
    ...elements.flatMap((el) =>
      (el.collection?.history ?? []).flatMap((historyEntry) => {
        const pastSpectrum = historyEntry.spectrum;
        if (!pastSpectrum?.id) return [];
        return [
          buildSpectrumEntry(
            el,
            historyEntry.physical,
            historyEntry.radioactive,
            pastSpectrum,
            {
              kind: 'history',
              retained: historyEntry.retained,
            },
            locale,
          ),
        ];
      }),
    ),
    ...elements.flatMap((el) =>
      (el.collection?.alternates ?? []).flatMap((alternate) => {
        const altSpectrum = alternate.spectrum;
        if (!altSpectrum?.id) return [];
        return [
          buildSpectrumEntry(
            el,
            alternate.physical,
            alternate.radioactive,
            altSpectrum,
            {
              kind: 'alternate',
              retained: alternate.retained,
            },
            locale,
          ),
        ];
      }),
    ),
  ];
}
