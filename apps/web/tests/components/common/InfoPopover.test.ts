import { afterEach, describe, expect, it } from 'vitest';
import { defineComponent, h, ref } from 'vue';
import InfoPopover from '../../../src/components/common/InfoPopover.vue';
import { mountComponent } from '../../helpers/mountComponent';
import { expectNoRekaWarnings, spyOnConsoleWarn } from '../../helpers/consoleWarnSpy';

// Tests never unmount (VTU cannot cleanly unmount Teleported popper content), so every test must
// end with the popover CLOSED: reka keeps a module-level dismissable-layer registry, and a layer
// left registered by one test suppresses Escape/outside handling in the next one. VTU's default
// Transition stub is kept: it tracks teleported slot changes given a macrotask flush.
async function flush() {
  // Two macrotasks: reka registers its outside-pointerdown listeners on a setTimeout(0) after the
  // layer mounts, so one tick is not always enough for dismissal-related state to settle.
  await new Promise((r) => setTimeout(r, 0));
  await new Promise((r) => setTimeout(r, 0));
}

// Harness mirrors the real consumers: the trigger span carries only its own click concerns, while
// hover handling and the click toggle live in InfoPopover.
const Harness = defineComponent({
  setup() {
    const open = ref(false);
    return () =>
      h(
        InfoPopover,
        { open: open.value, 'onUpdate:open': (v: boolean) => (open.value = v) },
        {
          trigger: () => h('span', { class: 'trigger', 'data-testid': 'trigger' }),
          default: () => 'Iron',
        },
      );
  },
});

async function mountHarness() {
  const wrapper = mountComponent(Harness);
  await flush();
  return wrapper;
}

afterEach(() => {
  document.body.innerHTML = '';
});

describe('InfoPopover', () => {
  it('renders nothing on body while closed, and the bubble with the slot content while open', async () => {
    const warnSpy = spyOnConsoleWarn();
    const wrapper = await mountHarness();
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).toBeNull();

    await wrapper.find('[data-testid="trigger"]').trigger('click');
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')?.textContent).toBe('Iron');
    expect(wrapper.find('[data-testid="trigger"]').attributes('aria-expanded')).toBe('true');

    // Ends closed: reka's dismissable-layer registry must not carry an open layer into the next test.
    await wrapper.find('[data-testid="trigger"]').trigger('click');
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).toBeNull();

    expectNoRekaWarnings(warnSpy);
    warnSpy.mockRestore();
  });

  it('opens on a real mouse hover of the trigger and closes on leave', async () => {
    const wrapper = await mountHarness();
    const trigger = wrapper.find('[data-testid="trigger"]');

    await trigger.trigger('pointerenter', { pointerType: 'mouse' });
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')?.textContent).toBe('Iron');

    await trigger.trigger('pointerleave', { pointerType: 'mouse' });
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).toBeNull();
  });

  it('does not open on a touch pointerenter', async () => {
    const wrapper = await mountHarness();
    await wrapper.find('[data-testid="trigger"]').trigger('pointerenter', { pointerType: 'touch' });
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).toBeNull();
  });

  it('toggles closed on a second trigger click', async () => {
    const wrapper = await mountHarness();
    const trigger = wrapper.find('[data-testid="trigger"]');

    await trigger.trigger('click');
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).not.toBeNull();

    await trigger.trigger('click');
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).toBeNull();
  });

  it('ignores a touch pointerleave while open', async () => {
    const wrapper = await mountHarness();
    const trigger = wrapper.find('[data-testid="trigger"]');

    await trigger.trigger('click');
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).not.toBeNull();

    await trigger.trigger('pointerleave', { pointerType: 'touch' });
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).not.toBeNull();

    // Ends closed: reka's dismissable-layer registry must not carry an open layer into the next test.
    await trigger.trigger('click');
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).toBeNull();
  });

  it('closes on a pointerdown outside the trigger and bubble', async () => {
    const wrapper = await mountHarness();
    await wrapper.find('[data-testid="trigger"]').trigger('click');
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).not.toBeNull();

    document.body.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }));
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).toBeNull();
  });

  it('closes once when the open trigger is pointerdowned and then clicked', async () => {
    const warnSpy = spyOnConsoleWarn();
    // attachTo: the sequence under test is reka's document-level outside-dismiss plus the trigger's
    // own click toggle, so the trigger must be connected for its pointerdown to reach the document
    // (VTU's default container is detached, and detached events never reach document listeners).
    const wrapper = mountComponent(Harness, { attachTo: document.body });
    await flush();
    const trigger = wrapper.find('[data-testid="trigger"]');
    await trigger.trigger('click');
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).not.toBeNull();

    // A real browser delivers pointerdown on the open trigger before its click. An outside-dismiss
    // on that pointerdown would let the click's own toggle re-open a just-dismissed popover
    // instead of closing it; InfoPopover preventDefaults the dismissal and the click closes once.
    trigger.element.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }));
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).not.toBeNull();

    await trigger.trigger('click');
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).toBeNull();

    expectNoRekaWarnings(warnSpy);
    warnSpy.mockRestore();
  });

  it('closes on a pointerdown on the open bubble itself, and re-opens from the trigger', async () => {
    const warnSpy = spyOnConsoleWarn();
    const wrapper = await mountHarness();
    const trigger = wrapper.find('[data-testid="trigger"]');
    await trigger.trigger('click');
    await flush();
    const bubble = document.body.querySelector('.info-tooltip__bubble');
    expect(bubble).not.toBeNull();

    // Pre-reka, the teleported bubble was never inside the trigger root, so a pointerdown on it
    // dismissed the tooltip too.
    bubble!.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }));
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).toBeNull();

    await trigger.trigger('click');
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).not.toBeNull();

    // Ends closed: reka's dismissable-layer registry must not carry an open layer into the next test.
    await trigger.trigger('click');
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).toBeNull();

    expectNoRekaWarnings(warnSpy);
    warnSpy.mockRestore();
  });

  it('closes on Escape', async () => {
    const wrapper = await mountHarness();
    await wrapper.find('[data-testid="trigger"]').trigger('click');
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).not.toBeNull();

    document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).toBeNull();
  });

  it('does not move focus into the bubble on open or close', async () => {
    const wrapper = await mountHarness();
    const trigger = wrapper.find('[data-testid="trigger"]');
    await trigger.trigger('click');
    expect(document.activeElement).not.toBe(document.body.querySelector('.info-tooltip__bubble'));

    // Ends closed: reka's dismissable-layer registry must not carry an open layer into the next test.
    await trigger.trigger('click');
    await flush();
    expect(document.activeElement).not.toBe(document.body.querySelector('.info-tooltip__bubble'));
  });
});
