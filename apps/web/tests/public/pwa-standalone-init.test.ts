import { readFileSync } from 'node:fs';
import { runInNewContext } from 'node:vm';
import { describe, expect, it, vi } from 'vitest';

const script = readFileSync('public/pwa-standalone-init.js', 'utf8');

describe('standalone mode before Vue mounts', () => {
  it.each([
    { displayMode: true, standalone: undefined, expected: true },
    { displayMode: false, standalone: true, expected: true },
    { displayMode: false, standalone: undefined, expected: false },
  ])('handles display mode $displayMode and iOS standalone $standalone', ({ displayMode, standalone, expected }) => {
    const add = vi.fn();
    const matchMedia = vi.fn(() => ({ matches: displayMode }));

    runInNewContext(script, {
      document: { documentElement: { classList: { add } } },
      window: { matchMedia, navigator: { standalone } },
    });

    expect(matchMedia).toHaveBeenCalledWith('(display-mode: standalone)');
    expect(add.mock.calls).toEqual(expected ? [['pwa-standalone']] : []);
  });
});
