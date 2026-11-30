import { create } from '@bufbuild/protobuf';
import { describe, expect, it, vi } from 'vitest';
import { catalog, initializeCatalog } from '../../src/catalog/current';
import { GetCatalogSnapshotResponseSchema, MediaKind } from '../../src/gen/catalog/v1/catalog_pb';

vi.unmock('../../src/catalog/current');

const encode = (value: unknown) => new TextEncoder().encode(JSON.stringify(value));

describe('installing a catalog in the Vue application', () => {
  it('loads raw data, localized names, collection entries and canonical media URLs', () => {
    initializeCatalog(
      create(GetCatalogSnapshotResponseSchema, {
        elements: [
          {
            number: 26,
            symbol: 'Fe',
            name: { ru: 'Железо', en: 'Iron', zh: '铁' },
            baseJson: encode({ symbol: 'Fe', number: 26 }),
            detailJson: encode({ properties: { density: '7.874' } }),
          },
        ],
        collection: [{ symbol: 'Fe', sampleJson: encode({ physical: { weight: { mg: 240, approx: false } } }) }],
        wishlist: [{ symbol: 'H', candidatesJson: encode([{ isotope: '' }]) }],
        media: [{ kind: MediaKind.ELEMENT_IMAGE, logicalId: '26', sha256: 'sample' }],
      }),
    );
    expect(catalog.elements[0]?.symbol).toBe('Fe');
    expect(catalog.details.Fe?.properties?.density).toBe('7.874');
    expect(catalog.names).toEqual({ ru: { Fe: 'Железо' }, en: { Fe: 'Iron' }, zh: { Fe: '铁' } });
    expect(catalog.collection.Fe?.physical?.weight?.approx).toBe(false);
    expect(catalog.wishlist.H).toEqual([{ isotope: '' }]);
    expect(catalog.media[`${MediaKind.ELEMENT_IMAGE}:26`]).toBe('/media/sample');
  });

  it('rejects an element without names', () => {
    expect(() => initializeCatalog(create(GetCatalogSnapshotResponseSchema, { elements: [{ symbol: 'H' }] }))).toThrow(
      'Missing names for H',
    );
  });
});
