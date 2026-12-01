import { expect, vi, type MockInstance } from 'vitest';

export function spyOnConsoleWarn(): MockInstance<typeof console.warn> {
  return vi.spyOn(console, 'warn').mockImplementation(() => undefined);
}

export function expectNoRekaWarnings(warnSpy: MockInstance<typeof console.warn>): void {
  const rekaWarnings = warnSpy.mock.calls
    .map((args) => args.map(String).join(' '))
    .filter((text) => /Tooltip|Popover|Description|DialogTitle|Reka|reka/i.test(text));
  expect(rekaWarnings).toEqual([]);
}
