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

describe('viewport meta mutation', () => {
  const loadWithMeta = (navigatorValue: Record<string, unknown>) => {
    const add = vi.fn();
    const meta = { content: 'width=device-width, initial-scale=1' };
    const querySelector = vi.fn(() => meta);

    runInNewContext(script, {
      document: { documentElement: { classList: { add } }, querySelector },
      window: { matchMedia: vi.fn(() => ({ matches: true })), navigator: navigatorValue },
    });

    return { add, meta, querySelector };
  };

  it('leaves the meta untouched on ios standalone', () => {
    const env = loadWithMeta({ standalone: true });
    expect(env.add).toHaveBeenCalledWith('pwa-standalone');
    expect(env.querySelector).not.toHaveBeenCalled();
    expect(env.meta.content).toBe('width=device-width, initial-scale=1');
  });

  it('selects the iPhone layout before mount only for an installed iPhone app', () => {
    expect(loadWithMeta({ standalone: true, userAgent: 'iPhone' }).add).toHaveBeenCalledWith('pwa-iphone');
    expect(loadWithMeta({ standalone: true, userAgent: 'iPad' }).add).not.toHaveBeenCalledWith('pwa-iphone');
    expect(loadWithMeta({ userAgent: 'iPhone' }).add).not.toHaveBeenCalledWith('pwa-iphone');
  });

  it('appends the scaling keys on android-like standalone', () => {
    const env = loadWithMeta({});
    expect(env.querySelector).toHaveBeenCalledWith('meta[name="viewport"]');
    expect(env.meta.content).toBe('width=device-width, initial-scale=1, user-scalable=no, maximum-scale=1');
  });
});
