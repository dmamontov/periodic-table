import { expect, vi, type MockInstance } from 'vitest';

/**
 * Spies on console.warn so tests can assert reka emitted no dev warnings (vitest captures
 * console output, so an empty stderr proves nothing; the spy sees the calls). Returns the spy;
 * call `expectNoRekaWarnings(warnSpy)` at the end of a test, or assert on it directly.
 */
export function spyOnConsoleWarn(): MockInstance<typeof console.warn> {
  return vi.spyOn(console, 'warn').mockImplementation(() => undefined);
}

/** Asserts the spy recorded no reka dev warnings (matched loosely: any warning naming reka components or its a11y checks). */
export function expectNoRekaWarnings(warnSpy: MockInstance<typeof console.warn>): void {
  const rekaWarnings = warnSpy.mock.calls
    .map((args) => args.map(String).join(' '))
    .filter((text) => /Tooltip|Popover|Description|DialogTitle|Reka|reka/i.test(text));
  expect(rekaWarnings).toEqual([]);
}
