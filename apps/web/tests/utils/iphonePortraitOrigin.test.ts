import { afterEach, describe, expect, it, vi } from 'vitest';
import { trackIphonePortraitOrigin } from '../../src/utils/iphonePortraitOrigin';

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  document.documentElement.style.removeProperty('--pwa-portrait-origin');
  document.documentElement.style.removeProperty('--pwa-return-inset');
  document.documentElement.removeAttribute('data-portrait-return');
});

describe('iPhone portrait origin', () => {
  it.each([true, false])(
    'tracks the document independently of the scrollable page, initially portrait %s',
    (initial) => {
      const portrait = Object.assign(new EventTarget(), { matches: initial });
      const viewport = initial ? new EventTarget() : null;
      const frames: FrameRequestCallback[] = [];
      const window = Object.assign(new EventTarget(), {
        matchMedia: () => portrait,
        visualViewport: viewport,
        requestAnimationFrame: (callback: FrameRequestCallback) => frames.push(callback),
      });
      vi.stubGlobal('window', window);
      let top = -62;
      vi.spyOn(document.body, 'getBoundingClientRect').mockImplementation(() => DOMRect.fromRect({ y: top }));
      const origin = () => document.documentElement.style.getPropertyValue('--pwa-portrait-origin');
      trackIphonePortraitOrigin();
      expect(origin()).toBe(initial ? '62px' : '');
      portrait.matches = true;
      portrait.dispatchEvent(new Event('change'));
      window.dispatchEvent(new Event('resize'));
      expect(frames).toHaveLength(1);
      top = -24;
      window.dispatchEvent(new Event('scroll'));
      expect(origin()).toBe('24px');
      frames.shift()!(0);
      expect(origin()).toBe('24px');
      top = 0;
      frames.shift()!(Infinity);
      expect(origin()).toBe('0px');
      expect(frames).toHaveLength(0);
      window.dispatchEvent(new Event('orientationchange'));
      portrait.matches = false;
      portrait.dispatchEvent(new Event('change'));
      frames.shift()!(Infinity);
      expect(origin()).toBe('');
      expect(frames).toHaveLength(0);
    },
  );

  it.each([34, 62])(
    'holds the reported inset %i until document scrolling takes over or the rotation settles',
    (inset) => {
      const root = document.documentElement;
      const portrait = Object.assign(new EventTarget(), { matches: true });
      const frames: FrameRequestCallback[] = [];
      const window = Object.assign(new EventTarget(), {
        matchMedia: () => portrait,
        requestAnimationFrame: (callback: FrameRequestCallback) => frames.push(callback),
      });
      let top = 0;
      const origin = () => root.style.getPropertyValue('--pwa-portrait-origin');
      vi.spyOn(document.body, 'getBoundingClientRect').mockImplementation(() => DOMRect.fromRect({ y: top }));
      vi.stubGlobal('window', window);
      root.style.setProperty('--pwa-return-inset', inset + 'px');
      trackIphonePortraitOrigin();
      expect(origin()).toBe('0px');
      for (const scroll of [true, false]) {
        portrait.matches = false;
        portrait.dispatchEvent(new Event('change'));
        expect(root.hasAttribute('data-portrait-return')).toBe(true);
        root.style.setProperty('--pwa-return-inset', inset + 'px');
        portrait.matches = true;
        portrait.dispatchEvent(new Event('change'));
        expect(origin()).toBe(inset + 'px');
        root.style.setProperty('--pwa-return-inset', '0px');
        window.dispatchEvent(new Event('resize'));
        expect(origin()).toBe(inset + 'px');
        if (scroll) {
          top = -inset;
          window.dispatchEvent(new Event('scroll'));
          expect(root.hasAttribute('data-portrait-return')).toBe(false);
          expect(origin()).toBe(inset + 'px');
        }
        frames.shift()!(Infinity);
        expect(root.hasAttribute('data-portrait-return')).toBe(false);
        top = 0;
        window.dispatchEvent(new Event('resize'));
        expect(origin()).toBe('0px');
      }
    },
  );
});
