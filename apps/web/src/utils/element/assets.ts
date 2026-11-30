import { catalog } from '../../catalog/current';
import { MediaKind } from '../../gen/catalog/v1/catalog_pb';
import { storedElementDetails } from '../../data';
import { getSymbolByNumber } from './lookup';

export function hasElementImage(number: number): boolean {
  const symbol = getSymbolByNumber(number);
  return symbol ? storedElementDetails[symbol]?.overview?.hasImage === true : false;
}

export function getElementImageUrl(number: number): string | null {
  if (!hasElementImage(number)) return null;
  return catalog.media[`${MediaKind.ELEMENT_IMAGE}:${number}`] ?? null;
}

export function hasElementSpectrum(number: number): boolean {
  const symbol = getSymbolByNumber(number);
  return symbol ? storedElementDetails[symbol]?.overview?.hasSpectre === true : false;
}

export function getElementSpectrumUrl(number: number): string | null {
  if (!hasElementSpectrum(number)) return null;
  return catalog.media[`${MediaKind.OPTICAL_SPECTRUM}:${number}`] ?? null;
}

export function parseGridStructureNum(value: string | null | undefined): number | null {
  if (!value) return null;
  const trimmed = value.trim();
  if (!/^\d+$/.test(trimmed)) return null;
  const num = Number(trimmed);
  return num >= 1 && num <= 12 ? num : null;
}

export function getPrimaryGridStructureNum(structureCode: string | null | undefined): number | null {
  if (!structureCode) return null;
  const first = structureCode.split('|')[0]?.trim();
  return parseGridStructureNum(first);
}

export function getGridStructureImageUrlByNum(num: number | null | undefined): string | null {
  if (num === null || num === undefined) return null;
  return catalog.media[`${MediaKind.CRYSTAL_GRID}:${num}`] ?? null;
}

export function getGridStructureImageUrl(structureCode: string | null | undefined): string | null {
  return getGridStructureImageUrlByNum(getPrimaryGridStructureNum(structureCode));
}
