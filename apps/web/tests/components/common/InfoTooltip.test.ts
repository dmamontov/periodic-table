import { afterEach, describe, expect, it } from 'vitest';
import { defineComponent, h, ref } from 'vue';
import InfoTooltip from '../../../src/components/common/InfoTooltip.vue';
import { mountComponent } from '../../helpers/mountComponent';
import { expectNoRekaWarnings, spyOnConsoleWarn } from '../../helpers/consoleWarnSpy';

// Tests never unmount (VTU cannot cleanly unmount Teleported popper content), so every test must
// end with the tooltip CLOSED: reka keeps a module-level dismissable-layer registry, and a layer
// left registered by one test suppresses Escape/outside handling in the next one. VTU's default
// Transition stub is kept: it tracks teleported slot changes given a macrotask flush.
async function flush() {
  // Two macrotasks: reka's delayed-open timer and popper settle across macrotasks.
  await new Promise((r) => setTimeout(r, 0));
  await new Promise((r) => setTimeout(r, 0));
}

// Harness mirrors the real consumers: a controlled open state the consumer toggles on click, with
// hover/focus left to reka's trigger.
const Harness = defineComponent({
  setup(_, { slots }) {
    const open = ref(false);
    const toggle = () => {
      open.value = !open.value;
    };
    return () =>
      h(
        InfoTooltip,
        { open: open.value, 'onUpdate:open': (v: boolean) => (open.value = v) },
        {
          trigger: () => h('span', { class: 'trigger', 'data-testid': 'trigger', onClick: toggle }),
          default: () => slots.default?.() ?? 'Iron',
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

describe('InfoTooltip', () => {
  it('renders nothing on body while closed, and the bubble with the slot content while open', async () => {
    const warnSpy = spyOnConsoleWarn();
    const wrapper = await mountHarness();
    expect(document.body.querySelector('.info-tooltip__bubble')).toBeNull();

    await wrapper.find('[data-testid="trigger"]').trigger('click');
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')?.textContent).toBe('Iron');

    // Ends closed: reka's dismissable-layer registry must not carry an open layer into the next test.
    await wrapper.find('[data-testid="trigger"]').trigger('click');
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).toBeNull();

    expectNoRekaWarnings(warnSpy);
    warnSpy.mockRestore();
  });

  it('opens on a real mouse hover of the trigger and closes on leave', async () => {
    const warnSpy = spyOnConsoleWarn();
    const wrapper = await mountHarness();
    const trigger = wrapper.find('[data-testid="trigger"]');

    await trigger.trigger('pointermove', { pointerType: 'mouse' });
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')?.textContent).toBe('Iron');

    await trigger.trigger('pointerleave', { pointerType: 'mouse' });
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).toBeNull();

    expectNoRekaWarnings(warnSpy);
    warnSpy.mockRestore();
  });

  it('does not open on a touch hover', async () => {
    const wrapper = await mountHarness();
    await wrapper.find('[data-testid="trigger"]').trigger('pointermove', { pointerType: 'touch' });
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).toBeNull();
  });

  it('toggles closed on a second click while still hovering (no double toggle)', async () => {
    const warnSpy = spyOnConsoleWarn();
    const wrapper = await mountHarness();
    const trigger = wrapper.find('[data-testid="trigger"]');

    await trigger.trigger('pointermove', { pointerType: 'mouse' });
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).not.toBeNull();

    await trigger.trigger('click');
    await flush();
    expect(document.body.querySelector('.info-tooltip__bubble')).toBeNull();

    expectNoRekaWarnings(warnSpy);
    warnSpy.mockRestore();
  });
});
