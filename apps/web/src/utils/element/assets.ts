import { catalog } from '../../catalog/current';
import { MediaKind } from '../../gen/catalog/v1/catalog_pb';
import { storedElementDetails } from '../../catalog/elements';
import { getSymbolByNumber } from './lookup';

export function hasElementImage(number: number): boolean {
  const symbol = getSymbolByNumber(number);
  return symbol ? storedElementDetails[symbol]?.overview?.hasImage === true : false;
}

export function getElementImageUrl(number: number): string | null {
  if (!hasElementImage(number)) return null;
  return catalog.media[`${MediaKind.ELEMENT_IMAGE}:${number}`] ?? null;
}

export function getElementSpectrumUrl(number: number): string | null {
  const symbol = getSymbolByNumber(number);
  if (!symbol || storedElementDetails[symbol]?.overview?.hasSpectre !== true) return null;
  return catalog.media[`${MediaKind.OPTICAL_SPECTRUM}:${number}`] ?? null;
}

const gridImages = import.meta.glob<string>('../../assets/grid-structures/*.gif', {
  eager: true,
  query: '?url',
  import: 'default',
});

export function getGridStructureImageUrlByNum(num: number | null | undefined): string | null {
  if (num === null || num === undefined) return null;
  return gridImages[`../../assets/grid-structures/${num}.gif`] ?? null;
}
