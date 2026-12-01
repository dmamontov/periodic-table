import { afterEach, describe, expect, it } from 'vitest';
import { mount } from '@vue/test-utils';
import InfoTooltipBubble from '../../../src/components/common/InfoTooltipBubble.vue';
import { expectNoRekaWarnings, spyOnConsoleWarn } from '../../helpers/consoleWarnSpy';

afterEach(() => {
  document.body.innerHTML = '';
});

describe('InfoTooltipBubble', () => {
  it('renders the bubble class with the slot content and no warnings', () => {
    const warnSpy = spyOnConsoleWarn();
    const wrapper = mount(InfoTooltipBubble, { slots: { default: 'Iron' } });

    expect(wrapper.classes()).toEqual(['info-tooltip__bubble']);
    expect(wrapper.text()).toBe('Iron');

    expectNoRekaWarnings(warnSpy);
    warnSpy.mockRestore();
  });
});
