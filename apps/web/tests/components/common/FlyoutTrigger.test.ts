import { afterEach, describe, expect, it, vi } from 'vitest';
import { defineComponent, h } from 'vue';
import FlyoutTrigger from '../../../src/components/common/FlyoutTrigger.vue';
import { mountComponent } from '../../helpers/mountComponent';
import { expectNoRekaWarnings, spyOnConsoleWarn } from '../../helpers/consoleWarnSpy';

// Two macrotasks: reka resolves its popover content as an async component and registers its
// dismissal listeners on a setTimeout(0) after the layer mounts, so one tick is not always enough.
async function flush() {
  await new Promise((r) => setTimeout(r, 0));
  await new Promise((r) => setTimeout(r, 0));
}

afterEach(() => {
  document.body.innerHTML = '';
});

describe('FlyoutTrigger', () => {
  it('starts closed with no panel rendered', () => {
    const warnSpy = spyOnConsoleWarn();
    const wrapper = mountComponent(FlyoutTrigger, {
      props: { toggleAriaLabel: 'Menu' },
      slots: { icon: '<span class="icon" />', default: '<p>Panel</p>' },
    });

    expect(wrapper.find('.flyout-trigger__toggle').attributes('aria-expanded')).toBe('false');
    expect(wrapper.find('.flyout-trigger__panel').exists()).toBe(false);
    expect(wrapper.find('.icon').exists()).toBe(true);

    expectNoRekaWarnings(warnSpy);
    warnSpy.mockRestore();
  });

  it('opens on toggle click, emitting open only after the panel exists, then closes and emits close', async () => {
    const warnSpy = spyOnConsoleWarn();
    const panelAtOpen = vi.fn();
    const wrapper = mountComponent(FlyoutTrigger, {
      props: { toggleAriaLabel: 'Menu', flyoutAriaLabel: 'Menu panel' },
      attrs: {
        onOpen: () => {
          panelAtOpen(Boolean(wrapper.find('.flyout-trigger__panel').exists()));
        },
      },
      slots: { default: '<p>Panel</p>' },
    });

    await wrapper.find('.flyout-trigger__toggle').trigger('click');
    await flush();

    expect(wrapper.emitted('open')).toHaveLength(1);
    // Consumers focus content inside the panel from the open handler (ElementSearch), so open
    // must fire only once the panel is in the DOM, matching the old hook's nextTick ordering.
    expect(panelAtOpen).toHaveBeenCalledWith(true);
    expect(wrapper.classes()).toContain('flyout-trigger--open');
    const panel = wrapper.find('.flyout-trigger__panel');
    expect(panel.exists()).toBe(true);
    expect(panel.attributes('aria-label')).toBe('Menu panel');
    expect(panel.element.tagName).toBe('DIV');
    expect(wrapper.find('.flyout-trigger__toggle').attributes('aria-expanded')).toBe('true');

    await wrapper.find('.flyout-trigger__toggle').trigger('click');
    await flush();
    expect(wrapper.emitted('close')).toHaveLength(1);
    expect(wrapper.find('.flyout-trigger__panel').exists()).toBe(false);
    expect(wrapper.find('.flyout-trigger__toggle').attributes('aria-expanded')).toBe('false');

    expectNoRekaWarnings(warnSpy);
    warnSpy.mockRestore();
  });

  it('renders the panel with a custom tag when panelTag is given', async () => {
    const warnSpy = spyOnConsoleWarn();
    const wrapper = mountComponent(FlyoutTrigger, { props: { toggleAriaLabel: 'Menu', panelTag: 'nav' } });

    await wrapper.find('.flyout-trigger__toggle').trigger('click');
    await flush();
    expect(wrapper.find('.flyout-trigger__panel').element.tagName).toBe('NAV');
    // reka hardcodes role="dialog" on the content; the explicit role restores the nav landmark.
    expect(wrapper.find('.flyout-trigger__panel').attributes('role')).toBe('navigation');

    await wrapper.find('.flyout-trigger__toggle').trigger('click');
    await flush();

    expectNoRekaWarnings(warnSpy);
    warnSpy.mockRestore();
  });

  it('closes on Escape while open and ignores Escape while closed', async () => {
    const warnSpy = spyOnConsoleWarn();
    const wrapper = mountComponent(FlyoutTrigger, { props: { toggleAriaLabel: 'Menu' } });

    document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    await flush();
    expect(wrapper.emitted('close')).toBeUndefined();

    await wrapper.find('.flyout-trigger__toggle').trigger('click');
    await flush();
    expect(wrapper.find('.flyout-trigger__panel').exists()).toBe(true);

    document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    await flush();
    expect(wrapper.emitted('close')).toHaveLength(1);
    expect(wrapper.find('.flyout-trigger__panel').exists()).toBe(false);

    expectNoRekaWarnings(warnSpy);
    warnSpy.mockRestore();
  });

  it('ignores non-Escape keys while open', async () => {
    const warnSpy = spyOnConsoleWarn();
    const wrapper = mountComponent(FlyoutTrigger, { props: { toggleAriaLabel: 'Menu' } });

    await wrapper.find('.flyout-trigger__toggle').trigger('click');
    await flush();
    expect(wrapper.find('.flyout-trigger__panel').exists()).toBe(true);

    document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
    await flush();
    expect(wrapper.emitted('close')).toBeUndefined();
    expect(wrapper.find('.flyout-trigger__panel').exists()).toBe(true);

    await wrapper.find('.flyout-trigger__toggle').trigger('click');
    await flush();

    expectNoRekaWarnings(warnSpy);
    warnSpy.mockRestore();
  });

  it('closes on a pointerdown outside the root but not on the open toggle, so its click closes once', async () => {
    const warnSpy = spyOnConsoleWarn();
    // attachTo: the toggle must be connected for its pointerdown to reach reka's document-level
    // dismissal listener (VTU's default mount container is detached).
    const wrapper = mountComponent(FlyoutTrigger, { props: { toggleAriaLabel: 'Menu' }, attachTo: document.body });

    await wrapper.find('.flyout-trigger__toggle').trigger('click');
    await flush();
    expect(wrapper.find('.flyout-trigger__panel').exists()).toBe(true);

    // A real browser delivers pointerdown on the open toggle before its click. An outside-dismiss
    // on that pointerdown would let the click's own toggle re-open a just-dismissed flyout
    // instead of closing it; the guard preventDefaults the dismissal and the click closes once.
    wrapper.find('.flyout-trigger__toggle').element.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }));
    await flush();
    expect(wrapper.find('.flyout-trigger__panel').exists()).toBe(true);
    expect(wrapper.emitted('close')).toBeUndefined();

    document.body.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }));
    await flush();
    expect(wrapper.emitted('close')).toHaveLength(1);
    expect(wrapper.find('.flyout-trigger__panel').exists()).toBe(false);

    expectNoRekaWarnings(warnSpy);
    warnSpy.mockRestore();
  });

  it('opens and closes when the parent calls its methods', async () => {
    const warnSpy = spyOnConsoleWarn();
    const wrapper = mountComponent(FlyoutTrigger, { props: { toggleAriaLabel: 'Menu' } });

    wrapper.vm.open();
    await flush();
    expect(wrapper.emitted('open')).toHaveLength(1);
    expect(wrapper.find('.flyout-trigger__panel').exists()).toBe(true);
    expect(wrapper.classes()).toContain('flyout-trigger--open');

    wrapper.vm.close();
    await flush();
    expect(wrapper.emitted('close')).toHaveLength(1);
    expect(wrapper.find('.flyout-trigger__panel').exists()).toBe(false);

    expectNoRekaWarnings(warnSpy);
    warnSpy.mockRestore();
  });

  it('anchors the panel to the root parent element and clamps its width to the viewport', async () => {
    // The old hook measured the root's parent (the header controls row), so the reference is the
    // parent: panel 6px below it, left-aligned with it while it fits, width min(parent, vw - 24).
    // The mocked parent rect is non-zero-sized, so floating-ui's autoUpdate builds an
    // IntersectionObserver for layout-shift tracking; jsdom has none, hence the stub (existing
    // reka tests get away without one only because their anchors measure 0x0).
    class MockIntersectionObserver {
      observe = vi.fn();
      unobserve = vi.fn();
      disconnect = vi.fn();
      takeRecords(): IntersectionObserverEntry[] {
        return [];
      }
    }
    vi.stubGlobal('IntersectionObserver', MockIntersectionObserver);

    const Harness = defineComponent({
      setup() {
        return () => h('div', { class: 'controls-row' }, [h(FlyoutTrigger, { toggleAriaLabel: 'Menu' })]);
      },
    });
    const wrapper = mountComponent(Harness, { attachTo: document.body });
    const harnessRoot = document.querySelector('.controls-row')!;
    harnessRoot.getBoundingClientRect = () => ({
      top: 40,
      bottom: 80,
      left: 20,
      right: 310,
      width: 290,
      height: 40,
      x: 20,
      y: 40,
      toJSON: () => ({}),
    });

    await wrapper.find('.flyout-trigger__toggle').trigger('click');
    await flush();

    const popperWrapper = wrapper.find('[data-reka-popper-content-wrapper]');
    expect(popperWrapper.exists()).toBe(true);
    // reka's size middleware exposes the reference width; the panel width expression reads it.
    expect(popperWrapper.attributes('style')).toContain('--reka-popper-anchor-width: 290px');
    // Only the x coordinate is asserted: jsdom's viewport is zero-sized, so reka's collision
    // handling flips the panel above the anchor here (in a real viewport it stays 6px below,
    // matching the old controlsRect.bottom + 6 math).
    expect(popperWrapper.attributes('style')).toContain('translate(20px,');
    expect(wrapper.find('.flyout-trigger__panel').attributes('style')).toContain(
      'min(var(--reka-popper-anchor-width, 280px), calc(100vw - 24px))',
    );

    await wrapper.find('.flyout-trigger__toggle').trigger('click');
    await flush();
    vi.unstubAllGlobals();
  });
});
