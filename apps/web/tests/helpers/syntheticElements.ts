import type { Element } from '../../src/typings/element/element';

export function makeElement(overrides: Partial<Element>): Element {
  return {
    number: 1,
    symbol: 'H',
    mass: '1.008',
    group: 1,
    oldGroup: 'IA',
    row: 1,
    col: 1,
    periodEnd: false,
    color: '#00ccff',
    category: 'nonmetal',
    inCollection: false,
    ...overrides,
  };
}
