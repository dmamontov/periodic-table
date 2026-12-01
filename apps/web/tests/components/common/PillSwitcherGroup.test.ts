import { describe, expect, it } from 'vitest';
import { h } from 'vue';
import PillSwitcherGroup from '../../../src/components/common/PillSwitcherGroup.vue';
import PillSwitcherButton from '../../../src/components/common/PillSwitcherButton.vue';
import { mountComponent } from '../../helpers/mountComponent';
import { expectNoRekaWarnings, spyOnConsoleWarn } from '../../helpers/consoleWarnSpy';

describe('PillSwitcherGroup', () => {
  it('renders the slot content inside a group role with the given aria-label', () => {
    const warnSpy = spyOnConsoleWarn();
    const wrapper = mountComponent(PillSwitcherGroup, {
      props: { ariaLabel: 'Theme' },
      slots: { default: '<button>A</button>' },
    });

    const group = wrapper.find('.pill-switcher-group');
    expect(group.attributes('role')).toBe('group');
    expect(group.attributes('aria-label')).toBe('Theme');
    expect(wrapper.find('button').text()).toBe('A');

    expectNoRekaWarnings(warnSpy);
    warnSpy.mockRestore();
  });

  it('omits the aria-label attribute when none is given', () => {
    const warnSpy = spyOnConsoleWarn();
    const wrapper = mountComponent(PillSwitcherGroup);
    expect(wrapper.find('.pill-switcher-group').attributes('aria-label')).toBeUndefined();

    expectNoRekaWarnings(warnSpy);
    warnSpy.mockRestore();
  });

  it('keeps the pill-switcher-group class and consumer fallthrough attrs on the group div', () => {
    const warnSpy = spyOnConsoleWarn();
    const wrapper = mountComponent(PillSwitcherGroup, {
      props: { ariaLabel: 'Theme' },
      attrs: { class: 'header-switcher', 'data-testid': 'theme-switcher' },
      slots: { default: '<button>A</button>' },
    });

    const group = wrapper.find('.pill-switcher-group');
    expect(group.classes()).toContain('pill-switcher-group');
    expect(group.classes()).toContain('header-switcher');
    expect(group.attributes('data-testid')).toBe('theme-switcher');
    expect(group.attributes('role')).toBe('group');

    expectNoRekaWarnings(warnSpy);
    warnSpy.mockRestore();
  });

  it('moves focus between its buttons with arrow keys and tracks the roving tab stop', async () => {
    const warnSpy = spyOnConsoleWarn();
    // focus() only moves document.activeElement for elements in the document.
    const wrapper = mountComponent(PillSwitcherGroup, {
      attachTo: document.body,
      slots: {
        default: () => [
          h(PillSwitcherButton, null, { default: () => 'A' }),
          h(PillSwitcherButton, null, { default: () => 'B' }),
        ],
      },
    });

    const group = wrapper.find('.pill-switcher-group');
    const buttons = wrapper.findAll('button');
    // reka only knows the registered item count after the items mount, so the group tab stop
    // needs a macrotask before it is reachable.
    await new Promise((resolve) => setTimeout(resolve, 0));
    // With no selection the group div holds the tab stop and entry focus lands on the first item.
    expect(group.attributes('tabindex')).toBe('0');
    expect(buttons.map((btn) => btn.attributes('tabindex'))).toEqual(['-1', '-1']);

    await buttons[0]!.trigger('keydown', { key: 'ArrowRight' });
    // focusFirst runs one nextTick after the keydown; give it a macrotask.
    await new Promise((resolve) => setTimeout(resolve, 0));

    expect(document.activeElement).toBe(buttons[1]!.element);
    expect(buttons.map((btn) => btn.attributes('tabindex'))).toEqual(['-1', '0']);

    wrapper.unmount();
    expectNoRekaWarnings(warnSpy);
    warnSpy.mockRestore();
  });
});
