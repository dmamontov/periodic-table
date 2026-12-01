import type { ElementCollection, WishlistEntry } from '../typings/collection/collection';
import type { StoredElementDetail } from '../typings/element/detail';
import type { RawElement } from '../typings/element/element';
import type { Locale } from '../locales/types';
import type { GetCatalogSnapshotResponse } from '../gen/catalog/v1/catalog_pb';

export interface CatalogData {
  elements: RawElement[];
  details: Record<string, StoredElementDetail>;
  names: Record<Locale, Record<string, string>>;
  collection: Record<string, ElementCollection>;
  wishlist: Record<string, WishlistEntry[]>;
  media: Record<string, string>;
}

export let catalog: CatalogData = {
  elements: [],
  details: {},
  names: { ru: {}, en: {}, zh: {} },
  collection: {},
  wishlist: {},
  media: {},
};

function parse<T>(data: Uint8Array): T {
  return JSON.parse(new TextDecoder().decode(data)) as T;
}

export function mediaUrl(hash: string): string {
  return `/media/${hash}`;
}

export function initializeCatalog(snapshot: GetCatalogSnapshotResponse): void {
  const names: CatalogData['names'] = { ru: {}, en: {}, zh: {} };
  for (const { symbol, name } of snapshot.elements) {
    if (!name) throw new Error(`Missing names for ${symbol}`);
    names.ru[symbol] = name.ru;
    names.en[symbol] = name.en;
    names.zh[symbol] = name.zh;
  }
  catalog = {
    elements: snapshot.elements.map((row) => parse<RawElement>(row.baseJson)),
    details: Object.fromEntries(
      snapshot.elements.map((row) => [row.symbol, parse<StoredElementDetail>(row.detailJson)]),
    ),
    names,
    collection: Object.fromEntries(
      snapshot.collection.map((row) => [row.symbol, parse<ElementCollection>(row.sampleJson)]),
    ),
    wishlist: Object.fromEntries(
      snapshot.wishlist.map((row) => [row.symbol, parse<WishlistEntry[]>(row.candidatesJson)]),
    ),
    media: Object.fromEntries(snapshot.media.map((file) => [`${file.kind}:${file.logicalId}`, mediaUrl(file.sha256)])),
  };
}
