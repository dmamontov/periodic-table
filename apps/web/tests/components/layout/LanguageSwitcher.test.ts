import { describe, expect, it } from 'vitest';
import LanguageSwitcher from '../../../src/components/layout/LanguageSwitcher.vue';
import { localeMessages } from '../../../src/locales';
import { mountComponent } from '../../helpers/mountComponent';
import { expectNoRekaWarnings, spyOnConsoleWarn } from '../../helpers/consoleWarnSpy';

describe('LanguageSwitcher', () => {
  it('renders one button per locale option, labeled Рус/EN/中文', () => {
    const warnSpy = spyOnConsoleWarn();
    const wrapper = mountComponent(LanguageSwitcher);
    const labels = wrapper.findAll('button').map((btn) => btn.text());
    expect(labels).toEqual(['Рус', 'EN', '中文']);

    expectNoRekaWarnings(warnSpy);
    warnSpy.mockRestore();
  });

  it('renders each button with its own and the consumer scope id, so scoped styles match', () => {
    const warnSpy = spyOnConsoleWarn();
    const wrapper = mountComponent(LanguageSwitcher);

    const buttons = wrapper.findAll('button');
    expect(buttons).toHaveLength(3);
    for (const button of buttons) {
      const scopeIds = Object.keys(button.attributes()).filter((name) => name.startsWith('data-v-'));
      expect(scopeIds).toHaveLength(2);
      expect(button.classes()).toContain('lang-switcher__btn');
      expect(button.classes()).toContain('pill-switcher-btn');
    }

    const group = wrapper.find('.pill-switcher-group');
    const groupScopeIds = Object.keys(group.attributes()).filter((name) => name.startsWith('data-v-'));
    expect(groupScopeIds.length).toBeGreaterThanOrEqual(2);
    expect(group.classes()).toContain('pill-switcher-group');

    expectNoRekaWarnings(warnSpy);
    warnSpy.mockRestore();
  });

  it('switches the active locale on click, updating the group aria-label to match', async () => {
    const warnSpy = spyOnConsoleWarn();
    const wrapper = mountComponent(LanguageSwitcher);
    const buttons = wrapper.findAll('button');
    const zhButton = buttons[2]!;

    await zhButton.trigger('click');

    expect(zhButton.attributes('aria-pressed')).toBe('true');
    expect(buttons[0]!.attributes('aria-pressed')).toBe('false');
    expect(buttons[1]!.attributes('aria-pressed')).toBe('false');
    expect(wrapper.find('.pill-switcher-group').attributes('aria-label')).toBe(localeMessages.zh.language);

    expectNoRekaWarnings(warnSpy);
    warnSpy.mockRestore();
  });
});
