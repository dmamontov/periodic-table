import { CURRENT_COLOR, NOT_RETAINED_COLOR, RETAINED_COLOR } from '../../theme/colors';
import type { Element } from '../../typings/element/element';
import type { ElementCollection, ElementCollectionHistoryEntry } from '../../typings/collection/collection';

export interface HistoryTimelineItem {
  key: string;
  element: Element;
  symbol: string;
  color: string;
  markerColor: string;
  rawDate: string;
  upgrade: boolean;
}

function timelineMarkerColor(isCurrent: boolean, retained: boolean | null | undefined): string {
  if (isCurrent) return CURRENT_COLOR;
  return retained === false ? NOT_RETAINED_COLOR : RETAINED_COLOR;
}

export function buildHistoryTimeline(elements: Element[]): HistoryTimelineItem[] {
  return elements
    .flatMap((el) => {
      if (!el.collection) return [];
      const versions: (ElementCollectionHistoryEntry | ElementCollection)[] = [
        ...(el.collection.history ?? []),
        el.collection,
      ];
      return versions.flatMap((version, index) => {
        const rawDate = version.physical?.acquiredDate;
        if (!rawDate) return [];
        const isCurrent = index === versions.length - 1;
        const retained = isCurrent ? undefined : (version as ElementCollectionHistoryEntry).retained;
        const previous = index > 0 ? (versions[index - 1] as ElementCollectionHistoryEntry) : null;
        return [
          {
            key: `${el.symbol}-${index}`,
            element: el,
            symbol: el.symbol,
            color: el.color,
            markerColor: timelineMarkerColor(isCurrent, retained),
            rawDate,
            upgrade: previous?.reason === 'betterSample',
          },
        ];
      });
    })
    .sort((a, b) => b.rawDate.localeCompare(a.rawDate));
}

export interface HistoryTimelineGroup {
  rawDate: string;
  items: HistoryTimelineItem[];
}

export function groupTimelineByDate(items: HistoryTimelineItem[]): HistoryTimelineGroup[] {
  return items.reduce<HistoryTimelineGroup[]>((groups, item) => {
    const lastGroup = groups[groups.length - 1];
    if (lastGroup?.rawDate === item.rawDate) {
      lastGroup.items.push(item);
    } else {
      groups.push({ rawDate: item.rawDate, items: [item] });
    }
    return groups;
  }, []);
}
