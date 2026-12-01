import { afterEach, describe, expect, it } from 'vitest';
import ElementProductionMap from '../../../src/components/element/ElementProductionMap.vue';
import { mountComponent } from '../../helpers/mountComponent';
import { expectNoRekaWarnings, spyOnConsoleWarn } from '../../helpers/consoleWarnSpy';

// reka's portal and dismissal listeners settle across macrotasks; every state change is followed
// by a flush before asserting on the teleported bubble.
async function flush() {
  await new Promise((r) => setTimeout(r, 0));
  await new Promise((r) => setTimeout(r, 0));
}

function mountMap(countries: { country: string; share?: string | null }[]) {
  // attachTo: reka's dismissal handling listens on the document, so the map's DOM must be connected
  // for pointerdown on a country path to reach it (VTU's default container is detached).
  return mountComponent(ElementProductionMap, {
    props: { countries, accentColor: '#ff0000' },
    attachTo: document.body,
  });
}

afterEach(() => {
  document.body.innerHTML = '';
});

describe('ElementProductionMap', () => {
  it('marks countries with production data active, with a share-scaled opacity and a labeled tooltip', () => {
    const warnSpy = spyOnConsoleWarn();
    const wrapper = mountMap([{ country: 'us', share: '40' }]);

    const activePaths = wrapper.findAll('path.element-production-map__country--active');
    expect(activePaths).toHaveLength(1);
    expect(activePaths[0]!.attributes('aria-label')).toContain('40%');
    expect((activePaths[0]!.element as unknown as SVGPathElement).style.fillOpacity).not.toBe('');
    expectNoRekaWarnings(warnSpy);
    warnSpy.mockRestore();
  });

  it('falls back to the real map name for a country with no translation', () => {
    const wrapper = mountMap([{ country: 'ad', share: null }]); // Andorra - not in sidebar.countries

    const active = wrapper.find('path.element-production-map__country--active');
    expect(active.attributes('aria-label')).toBe('Andorra');
  });

  it('gives a country with no share full opacity and a plain name label', () => {
    const wrapper = mountMap([{ country: 'gb', share: null }]);

    const active = wrapper.find('path.element-production-map__country--active');
    expect(active.attributes('aria-label')).not.toContain('%');
    expect((active.element as unknown as SVGPathElement).style.fillOpacity).toBe('1');
  });

  it('leaves countries with no production data inactive', () => {
    const wrapper = mountMap([{ country: 'us', share: '40' }]);

    const activeCount = wrapper.findAll('path.element-production-map__country--active').length;
    const totalCount = wrapper.findAll('path').length;
    expect(activeCount).toBe(1);
    expect(totalCount).toBeGreaterThan(activeCount);
  });

  it('opens a tooltip with the country label on hover, and toggles it closed on click', async () => {
    const wrapper = mountMap([{ country: 'us', share: '40' }]);

    const active = wrapper.find('path.element-production-map__country--active');
    await active.trigger('pointerenter', { pointerType: 'mouse' });
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')?.textContent).toContain('40%');

    await active.trigger('pointerleave', { pointerType: 'mouse' });
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).toBeNull();

    await active.trigger('pointerenter', { pointerType: 'mouse' });
    await flush();
    await active.trigger('click');
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).toBeNull();
  });

  it('does not open the tooltip on touch hover, and does not close on a touch pointerleave', async () => {
    const wrapper = mountMap([{ country: 'us', share: '40' }]);

    const active = wrapper.find('path.element-production-map__country--active');
    await active.trigger('pointerenter', { pointerType: 'touch' });
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).toBeNull();

    await active.trigger('click');
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')?.textContent).toContain('40%');

    await active.trigger('pointerleave', { pointerType: 'touch' });
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).not.toBeNull();

    // Ends closed: reka's dismissable-layer registry must not carry an open layer into the next test.
    await active.trigger('click');
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).toBeNull();
  });

  it('re-anchors to the last hovered country while open, and toggles closed per country', async () => {
    const wrapper = mountMap([
      { country: 'us', share: '40' },
      { country: 'gb', share: null },
    ]);

    const us = wrapper.find('path[aria-label*="40%"]');
    const gb = wrapper.find('path[aria-label="United Kingdom"]');
    await us.trigger('pointerenter', { pointerType: 'mouse' });
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')?.textContent).toContain('40%');

    await gb.trigger('pointerenter', { pointerType: 'mouse' });
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')?.textContent).toBe('United Kingdom');

    await gb.trigger('click');
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).toBeNull();
  });

  it('closes on Escape', async () => {
    const wrapper = mountMap([{ country: 'us', share: '40' }]);

    const active = wrapper.find('path.element-production-map__country--active');
    await active.trigger('pointerenter', { pointerType: 'mouse' });
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).not.toBeNull();

    document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).toBeNull();
  });

  it('closes on a pointerdown outside the anchored country and bubble', async () => {
    const wrapper = mountMap([{ country: 'us', share: '40' }]);

    const active = wrapper.find('path.element-production-map__country--active');
    await active.trigger('pointerenter', { pointerType: 'mouse' });
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).not.toBeNull();

    document.body.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }));
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).toBeNull();
  });

  it('closes on a pointerdown on the open bubble itself', async () => {
    const warnSpy = spyOnConsoleWarn();
    const wrapper = mountMap([{ country: 'us', share: '40' }]);

    const active = wrapper.find('path.element-production-map__country--active');
    await active.trigger('pointerenter', { pointerType: 'mouse' });
    await flush();
    const bubble = document.body.querySelector('.info-tooltip__bubble');
    expect(bubble).not.toBeNull();

    // Pre-reka, the teleported bubble was never inside the trigger root, so a pointerdown on it
    // dismissed the tooltip too.
    bubble!.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }));
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).toBeNull();

    expectNoRekaWarnings(warnSpy);
    warnSpy.mockRestore();
  });

  it('keeps the tooltip open on a pointerdown on the anchored country itself, letting the click toggle it closed', async () => {
    const warnSpy = spyOnConsoleWarn();
    const wrapper = mountMap([{ country: 'us', share: '40' }]);

    const active = wrapper.find('path.element-production-map__country--active');
    await active.trigger('pointerenter', { pointerType: 'mouse' });
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).not.toBeNull();

    // Without the pointer-down-outside preventDefault, reka dismisses here and the click below
    // would re-open instead of closing.
    active.element.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true, pointerType: 'mouse' }));
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).not.toBeNull();

    await active.trigger('click');
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).toBeNull();

    expectNoRekaWarnings(warnSpy);
    warnSpy.mockRestore();
  });
});
