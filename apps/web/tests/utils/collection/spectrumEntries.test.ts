import { describe, expect, it } from 'vitest';
import { buildSpectrumEntries } from '../../../src/utils/collection/spectrumEntries';
import { makeElement } from '../../helpers/syntheticElements';

describe('buildSpectrumEntries', () => {
  it('builds one entry for an element with a live spectrum, marked current with retained undefined', () => {
    const elements = [
      makeElement({
        symbol: 'Fe',
        color: '#ffcc00',
        inCollection: true,
        collection: {
          physical: { sampleState: 'metal', manufactureDate: '2021' },
          radioactive: { isotope: '56' },
          spectrum: { id: 'fe-current', leadShielded: true, backgroundSpectrumId: 'bg', note: { en: 'n' } },
        },
      }),
    ];

    const entries = buildSpectrumEntries(elements, 'en');

    expect(entries).toHaveLength(1);
    expect(entries[0]).toMatchObject({
      symbol: 'Fe',
      routeSymbol: 'fe',
      color: '#ffcc00',
      spectrumId: 'fe-current',
      sampleLabel: 'Metal (2021)',
      isCurrent: true,
      isPast: false,
      isAlternate: false,
      retained: undefined,
      leadShielded: true,
      backgroundSpectrumId: 'bg',
      note: { en: 'n' },
    });
    expect(entries[0]!.originHtml).toContain('Fe');
  });

  it('orders current spectra first, then history, then alternates', () => {
    const elements = [
      makeElement({
        symbol: 'Fe',
        number: 26,
        inCollection: true,
        collection: {
          spectrum: { id: 'fe-current' },
          history: [{ physical: { acquiredDate: '2023-01-01' }, spectrum: { id: 'fe-past' }, retained: false }],
          alternates: [{ spectrum: { id: 'fe-alt' }, retained: true }],
        },
      }),
      makeElement({
        symbol: 'Xx',
        number: 999,
        inCollection: true,
        collection: {
          spectrum: { id: 'xx-current' },
          history: [{ spectrum: { id: 'xx-past' }, retained: null }],
        },
      }),
    ];

    const entries = buildSpectrumEntries(elements, 'en');

    expect(entries.map((e) => e.spectrumId)).toEqual(['fe-current', 'xx-current', 'fe-past', 'xx-past', 'fe-alt']);
    expect(entries.map((e) => [e.isCurrent, e.isPast, e.isAlternate])).toEqual([
      [true, false, false],
      [true, false, false],
      [false, true, false],
      [false, true, false],
      [false, false, true],
    ]);
    expect(entries[2]!.retained).toBe(false);
    expect(entries[3]!.retained).toBeNull();
    expect(entries[4]!.retained).toBe(true);
  });

  it('skips spectrum entries without an id', () => {
    const elements = [
      makeElement({
        inCollection: true,
        collection: {
          spectrum: { id: 'kept' },
          history: [
            { spectrum: { id: '' }, retained: false },
            { spectrum: undefined, retained: false },
          ],
          alternates: [{ physical: {} }, { spectrum: { id: '' } }],
        },
      }),
      makeElement({ inCollection: true, collection: { physical: { acquiredDate: '2024-01-01' } } }),
    ];

    const entries = buildSpectrumEntries(elements, 'en');

    expect(entries.map((e) => e.spectrumId)).toEqual(['kept']);
  });

  it('passes locale into the sample label', () => {
    const elements = [
      makeElement({
        inCollection: true,
        collection: { physical: { sampleState: 'gas' }, spectrum: { id: 'kept' } },
      }),
    ];

    const [entry] = buildSpectrumEntries(elements, 'ru');

    expect(entry!.sampleLabel).toBe('Газ');
  });
});
