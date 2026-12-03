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

  it('appends the scaling keys on android-like standalone', () => {
    const env = loadWithMeta({});
    expect(env.querySelector).toHaveBeenCalledWith('meta[name="viewport"]');
    expect(env.meta.content).toBe('width=device-width, initial-scale=1, user-scalable=no, maximum-scale=1');
  });
});

describe('iPhone page rotation', () => {
  it('commits a camera side only when the orientation angle and viewport agree', () => {
    const dataset: Record<string, string> = {};
    const landscape = Object.assign(new EventTarget(), { matches: false });
    const orientation = Object.assign(new EventTarget(), { angle: 0 });
    const window = Object.assign(new EventTarget(), {
      navigator: { standalone: true, userAgent: 'iPhone' },
      matchMedia: () => landscape,
      screen: { orientation },
    });
    runInNewContext(script, {
      window,
      document: { documentElement: { classList: { add: vi.fn() }, dataset }, addEventListener: vi.fn() },
    });
    expect(dataset).toEqual({ cameraSide: 'portrait' });
    landscape.matches = true;
    landscape.dispatchEvent(new Event('change'));
    expect(dataset.cameraSide).toBe('portrait');
    orientation.angle = 90;
    orientation.dispatchEvent(new Event('change'));
    expect(dataset).toEqual({ cameraSide: 'left' });
    Object.assign(window, { orientation: -90 });
    window.dispatchEvent(new Event('orientationchange'));
    expect(dataset.cameraSide).toBe('right');
    Object.assign(window, { orientation: 0 });
    window.dispatchEvent(new Event('orientationchange'));
    expect(dataset.cameraSide).toBe('right');
    landscape.matches = false;
    landscape.dispatchEvent(new Event('change'));
    window.dispatchEvent(new Event('pageshow'));
    expect(dataset).toEqual({ cameraSide: 'portrait' });
  });
});

describe('iPhone standalone touch handling', () => {
  it('lets controls receive consecutive taps while suppressing double taps on the background', () => {
    const landscape = Object.assign(new EventTarget(), { matches: false });
    const window = Object.assign(new EventTarget(), {
      navigator: { standalone: true, userAgent: 'iPhone' },
      matchMedia: () => landscape,
      screen: {},
    });
    const surface = document.createElement('section');
    const button = surface.appendChild(document.createElement('button'));
    const icon = button.appendChild(document.createElement('span'));
    runInNewContext(script, {
      window,
      Date: { now: () => 1000 },
      document: { documentElement: surface, addEventListener: surface.addEventListener.bind(surface) },
    });
    function tap(target: Element): boolean {
      const point = { clientX: 22, clientY: 36 };
      const end = Object.assign(new Event('touchend', { bubbles: true, cancelable: true }), {
        touches: [],
        changedTouches: [point],
      });
      target.dispatchEvent(end);
      return end.defaultPrevented;
    }
    expect([tap(surface), tap(surface)]).toEqual([false, true]);
    expect([tap(surface), tap(icon), tap(icon), tap(surface)]).toEqual([false, false, false, false]);
  });
});
