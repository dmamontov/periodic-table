import { describe, expect, it } from 'vitest';
import { buildHistoryTimeline, groupTimelineByDate } from '../../../src/utils/collection/historyTimeline';
import { CURRENT_COLOR, NOT_RETAINED_COLOR } from '../../../src/theme/colors';
import { makeElement } from '../../helpers/syntheticElements';

describe('buildHistoryTimeline', () => {
  it('builds one item per dated version, isCurrent only for the last version, sorted by date desc', () => {
    const elements = [
      makeElement({
        symbol: 'Fe',
        color: '#ffcc00',
        inCollection: true,
        collection: {
          physical: { acquiredDate: '2024-01-01' },
          history: [{ physical: { acquiredDate: '2022-01-01' }, retained: false, reason: 'betterSample' }],
        },
      }),
      makeElement({
        symbol: 'Ra',
        color: '#ff6666',
        inCollection: true,
        collection: { physical: { acquiredDate: '2020-05-05' } },
      }),
    ];

    const items = buildHistoryTimeline(elements);

    expect(items.map((i) => i.key)).toEqual(['Fe-1', 'Fe-0', 'Ra-0']);
    expect(items.map((i) => i.rawDate)).toEqual(['2024-01-01', '2022-01-01', '2020-05-05']);
    expect(items.map((i) => i.symbol)).toEqual(['Fe', 'Fe', 'Ra']);
    expect(items.map((i) => i.markerColor)).toEqual([CURRENT_COLOR, NOT_RETAINED_COLOR, CURRENT_COLOR]);
    expect(items.map((i) => i.upgrade)).toEqual([true, false, false]);
  });

  it('skips versions without acquiredDate and elements without collection', () => {
    const elements = [
      makeElement({ inCollection: true, collection: { physical: { acquiredDate: '2024-01-01' } } }),
      makeElement({ inCollection: true, collection: {} }),
      makeElement({ inCollection: false }),
    ];

    const items = buildHistoryTimeline(elements);

    expect(items).toHaveLength(1);
    expect(items[0]!.rawDate).toBe('2024-01-01');
    expect(items[0]!.upgrade).toBe(false);
  });
});

describe('groupTimelineByDate', () => {
  it('groups same-date items together and preserves input order within groups', () => {
    const elements = [
      makeElement({ symbol: 'Fe', collection: { physical: { acquiredDate: '2024-01-01' } } }),
      makeElement({ symbol: 'Ra', collection: { physical: { acquiredDate: '2024-01-01' } } }),
      makeElement({ symbol: 'Xx', collection: { physical: { acquiredDate: '2020-05-05' } } }),
    ];
    const items = buildHistoryTimeline(elements);

    const groups = groupTimelineByDate(items);

    expect(groups).toHaveLength(2);
    expect(groups[0]!.rawDate).toBe('2024-01-01');
    expect(groups[0]!.items.map((i) => i.symbol)).toEqual(['Fe', 'Ra']);
    expect(groups[1]!.rawDate).toBe('2020-05-05');
    expect(groups[1]!.items.map((i) => i.symbol)).toEqual(['Xx']);
  });
});
