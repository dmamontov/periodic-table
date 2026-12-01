import { describe, expect, it } from 'vitest';
import type { ComponentMountingOptions } from '@vue/test-utils';
import { h } from 'vue';
import PillSwitcherButton from '../../../src/components/common/PillSwitcherButton.vue';
import PillSwitcherGroup from '../../../src/components/common/PillSwitcherGroup.vue';
import { mountComponent } from '../../helpers/mountComponent';
import { expectNoRekaWarnings, spyOnConsoleWarn } from '../../helpers/consoleWarnSpy';

function mountButton(props: ComponentMountingOptions<typeof PillSwitcherButton>['props'], slotContent = 'RU') {
  return mountComponent(PillSwitcherGroup, {
    slots: { default: () => h(PillSwitcherButton, props, { default: () => slotContent }) },
  });
}

describe('PillSwitcherButton', () => {
  it('renders inactive by default and emits click', async () => {
    const warnSpy = spyOnConsoleWarn();
    const wrapper = mountButton(undefined);

    const button = wrapper.find('button');
    expect(button.attributes('aria-pressed')).toBe('false');
    expect(button.attributes('data-state')).toBe('off');
    expect(button.classes()).not.toContain('pill-switcher-btn--active');

    await button.trigger('click');
    expect(wrapper.findComponent(PillSwitcherButton).emitted('click')).toHaveLength(1);

    expectNoRekaWarnings(warnSpy);
    warnSpy.mockRestore();
  });

  it('keeps aria-pressed and data-state driven by the active prop after a click', async () => {
    const warnSpy = spyOnConsoleWarn();
    const wrapper = mountButton({ active: false, ariaLabel: 'Russian' });

    const button = wrapper.find('button');
    await button.trigger('click');
    expect(wrapper.findComponent(PillSwitcherButton).emitted('click')).toHaveLength(1);
    expect(button.attributes('aria-pressed')).toBe('false');
    expect(button.attributes('data-state')).toBe('off');

    expectNoRekaWarnings(warnSpy);
    warnSpy.mockRestore();
  });

  it('renders active state and the given aria-label', () => {
    const warnSpy = spyOnConsoleWarn();
    const wrapper = mountButton({ active: true, ariaLabel: 'Russian' });

    const button = wrapper.find('button');
    expect(button.attributes('aria-pressed')).toBe('true');
    expect(button.attributes('data-state')).toBe('on');
    expect(button.attributes('aria-label')).toBe('Russian');
    expect(button.classes()).toContain('pill-switcher-btn--active');

    expectNoRekaWarnings(warnSpy);
    warnSpy.mockRestore();
  });
});
