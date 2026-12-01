import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { useElementShare } from '../../src/hooks/useElementShare';
import { withSetup } from '../helpers/withSetup';

const savedDescriptors = new Map<string, PropertyDescriptor | undefined>();

function stubNavigator(prop: 'share' | 'clipboard', value: unknown): void {
  if (!savedDescriptors.has(prop)) {
    savedDescriptors.set(prop, Object.getOwnPropertyDescriptor(navigator, prop));
  }
  Object.defineProperty(navigator, prop, { value, configurable: true });
}

function restoreNavigatorProps(): void {
  for (const [prop, descriptor] of savedDescriptors) {
    Object.defineProperty(navigator, prop, descriptor ?? { value: undefined, configurable: true });
  }
  savedDescriptors.clear();
}

function setup(target: () => { url: string; title: string }) {
  const [result, wrapper] = withSetup(() => useElementShare(target));
  return { ...result, wrapper };
}

beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  restoreNavigatorProps();
  vi.useRealTimers();
});

describe('useElementShare', () => {
  it('shares via navigator.share with the target title/url and never sets copied', async () => {
    const shareMock = vi.fn().mockResolvedValue(undefined);
    stubNavigator('share', shareMock);
    const { share, copied, wrapper } = setup(() => ({ url: 'https://test.example/element/fe', title: 'Iron (Fe)' }));

    await share();

    expect(shareMock).toHaveBeenCalledWith({ url: 'https://test.example/element/fe', title: 'Iron (Fe)' });
    expect(copied.value).toBe(false);
    await vi.advanceTimersByTimeAsync(1500);
    expect(copied.value).toBe(false);
    wrapper.unmount();
  });

  it('swallows a rejected navigator.share promise silently', async () => {
    const shareMock = vi.fn().mockRejectedValue(new Error('dismissed'));
    stubNavigator('share', shareMock);
    const { share, copied, wrapper } = setup(() => ({ url: 'u', title: 't' }));

    await expect(share()).resolves.toBeUndefined();
    expect(copied.value).toBe(false);
    wrapper.unmount();
  });

  it('falls back to clipboard.writeText, sets copied, and resets it after 1500 ms', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined);
    stubNavigator('clipboard', { writeText });
    const { share, copied, wrapper } = setup(() => ({ url: 'https://test.example/element/fe', title: 't' }));

    await share();
    expect(writeText).toHaveBeenCalledWith('https://test.example/element/fe');
    expect(copied.value).toBe(true);

    await vi.advanceTimersByTimeAsync(1500);
    expect(copied.value).toBe(false);
    wrapper.unmount();
  });

  it('swallows clipboard write errors and leaves copied false', async () => {
    const writeText = vi.fn().mockRejectedValue(new Error('denied'));
    stubNavigator('clipboard', { writeText });
    const { share, copied, wrapper } = setup(() => ({ url: 'u', title: 't' }));

    await expect(share()).resolves.toBeUndefined();
    expect(writeText).toHaveBeenCalledWith('u');
    expect(copied.value).toBe(false);
    await vi.advanceTimersByTimeAsync(1500);
    expect(copied.value).toBe(false);
    wrapper.unmount();
  });

  it('clears the previous timer on re-share within 1500 ms', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined);
    stubNavigator('clipboard', { writeText });
    const { share, copied, wrapper } = setup(() => ({ url: 'u', title: 't' }));

    await share();
    expect(copied.value).toBe(true);

    await vi.advanceTimersByTimeAsync(1000);
    await share();
    await vi.advanceTimersByTimeAsync(1000);
    expect(copied.value).toBe(true);

    await vi.advanceTimersByTimeAsync(500);
    expect(copied.value).toBe(false);
    wrapper.unmount();
  });

  it('clears the pending timer on unmount so copied stays true afterwards', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined);
    stubNavigator('clipboard', { writeText });
    const { share, copied, wrapper } = setup(() => ({ url: 'u', title: 't' }));

    await share();
    expect(copied.value).toBe(true);

    wrapper.unmount();
    await vi.advanceTimersByTimeAsync(1500);
    expect(copied.value).toBe(true);
  });
});
