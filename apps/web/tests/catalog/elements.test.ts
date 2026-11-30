import { describe, expect, it, vi } from 'vitest';
import { collectionSpectrumFilenames } from '../../src/catalog/elements';

vi.mock('../../src/catalog/current', () => ({
  catalog: {
    elements: [],
    details: {},
    wishlist: {},
    collection: {
      U: {
        spectrum: { id: 'current', filename: 'current.xml' },
        history: [{ spectrum: { id: 'old', filename: 'previous.xml' } }],
        alternates: [{ spectrum: { id: 'alt', filename: { en: 'alternate.xml' } } }],
      },
      Fe: { spectrum: { id: 'missing-filename' } },
    },
  },
}));

describe('collection spectrum filenames', () => {
  it('includes the available filenames of current, historical and alternate samples', () => {
    expect(collectionSpectrumFilenames).toEqual({
      current: 'current.xml',
      old: 'previous.xml',
      alt: { en: 'alternate.xml' },
    });
  });
});
