import { describe, expect, it, vi } from 'vitest';
import type { StoredElementDetail } from '../../../src/typings/element/detail';

// Synthetic manifest entries are initialized in the test setup.
const DETAILS: Record<string, StoredElementDetail> = {
  Fe: { overview: { hasImage: true, hasSpectre: true } },
  He: { overview: { hasImage: false } },
  // hasImage/hasSpectre true, but no 9999.jpg/9999.webp file actually exists - exercises the "not
  // in the manifest" fallback branch, distinct from the "hasImage/hasSpectre is false" one.
  Zz: { overview: { hasImage: true, hasSpectre: true } },
};

vi.mock('../../../src/catalog/elements', () => ({
  storedElementDetails: DETAILS,
}));

vi.mock('../../../src/utils/element/lookup', () => ({
  getSymbolByNumber: (number: number) => (number === 26 ? 'Fe' : number === 2 ? 'He' : number === 9999 ? 'Zz' : null),
}));

const { hasElementImage, getElementImageUrl, getElementSpectrumUrl, getGridStructureImageUrlByNum } =
  await import('../../../src/utils/element/assets');

describe('hasElementImage / getElementImageUrl', () => {
  it('is false, and resolves no url, when the number has no matching symbol', () => {
    expect(hasElementImage(-1)).toBe(false);
    expect(getElementImageUrl(-1)).toBeNull();
  });

  it('is false, and resolves no url, when overview.hasImage is not true', () => {
    expect(hasElementImage(2)).toBe(false);
    expect(getElementImageUrl(2)).toBeNull();
  });

  it('is true and resolves the manifest URL when overview.hasImage is true', () => {
    expect(hasElementImage(26)).toBe(true);
    expect(getElementImageUrl(26)).toEqual('/media/iron-photo');
  });

  it('is true but resolves no url when hasImage is true yet no matching file was loaded', () => {
    expect(hasElementImage(9999)).toBe(true);
    expect(getElementImageUrl(9999)).toBeNull();
  });
});

describe('getElementSpectrumUrl', () => {
  it('returns null when the number has no matching symbol', () => {
    expect(getElementSpectrumUrl(-1)).toBeNull();
  });

  it('returns null when overview.hasSpectre is missing', () => {
    expect(getElementSpectrumUrl(2)).toBeNull();
  });

  it('resolves the manifest URL when overview.hasSpectre is true', () => {
    expect(getElementSpectrumUrl(26)).toEqual('/media/iron-spectrum');
  });

  it('returns null when the spectrum has no matching media entry', () => {
    expect(getElementSpectrumUrl(9999)).toBeNull();
  });
});

describe('getGridStructureImageUrlByNum', () => {
  it('returns null for a nullish num', () => {
    expect(getGridStructureImageUrlByNum(null)).toBeNull();
    expect(getGridStructureImageUrlByNum(undefined)).toBeNull();
  });

  it('returns null when no image is registered for the num', () => {
    expect(getGridStructureImageUrlByNum(999)).toBeNull();
  });

  it('resolves the manifest URL for a registered num', () => {
    expect(getGridStructureImageUrlByNum(5)).toMatch(/\/grid-structures\/5\.gif$/);
  });
});
