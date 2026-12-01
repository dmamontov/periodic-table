import { beforeEach, describe, expect, it, vi } from 'vitest';
import { nextTick, ref, type Ref } from 'vue';
import { useStickyWhileScrolled } from '../../src/hooks/useStickyWhileScrolled';
import { withSetup } from '../helpers/withSetup';

interface CapturedObserver {
  callback: IntersectionObserverCallback;
  options: { root: Ref<HTMLElement | null>; threshold: number };
  pause: ReturnType<typeof vi.fn>;
  resume: ReturnType<typeof vi.fn>;
}

const { observers } = vi.hoisted(() => ({ observers: [] as unknown[] }));

vi.mock('@vueuse/core', () => ({
  useIntersectionObserver: (
    _target: unknown,
    callback: IntersectionObserverCallback,
    options: { root: Ref<HTMLElement | null>; threshold: number },
  ) => {
    const observer = { callback, options, pause: vi.fn(), resume: vi.fn() };
    observers.push(observer);
    return observer;
  },
}));

function intersectionEntry(isIntersecting: boolean): IntersectionObserverEntry {
  return { isIntersecting } as IntersectionObserverEntry;
}

function setup(enabled: Ref<boolean>) {
  const containerRef = ref<HTMLElement | null>(null);
  const sentinelRef = ref<HTMLElement | null>(null);
  const [showStickyNav, wrapper] = withSetup(() => useStickyWhileScrolled(containerRef, sentinelRef, { enabled }));
  return { containerRef, showStickyNav, wrapper };
}

describe('useStickyWhileScrolled', () => {
  beforeEach(() => {
    observers.length = 0;
  });

  it('observes the sentinel with the container as root and threshold 0', () => {
    const { containerRef, wrapper } = setup(ref(true));
    expect(observers).toHaveLength(1);
    const observer = observers[0] as CapturedObserver;
    expect(observer.options.root).toBe(containerRef);
    expect(observer.options.threshold).toBe(0);
    wrapper.unmount();
  });

  it('shows sticky nav for a non-intersecting sentinel and hides it again when it intersects', () => {
    const { showStickyNav, wrapper } = setup(ref(true));
    const observer = observers[0] as CapturedObserver;
    expect(showStickyNav.value).toBe(false);

    observer.callback([intersectionEntry(false)], undefined as never);
    expect(showStickyNav.value).toBe(true);

    observer.callback([intersectionEntry(true)], undefined as never);
    expect(showStickyNav.value).toBe(false);
    wrapper.unmount();
  });

  it('keeps the current state for an entry-less callback', () => {
    const { showStickyNav, wrapper } = setup(ref(true));
    const observer = observers[0] as CapturedObserver;

    observer.callback([], undefined as never);
    expect(showStickyNav.value).toBe(false);

    observer.callback([intersectionEntry(false)], undefined as never);
    expect(showStickyNav.value).toBe(true);

    observer.callback([], undefined as never);
    expect(showStickyNav.value).toBe(true);
    wrapper.unmount();
  });

  it('resets to false and pauses when enabled flips false', async () => {
    const enabled = ref(true);
    const { showStickyNav, wrapper } = setup(enabled);
    const observer = observers[0] as CapturedObserver;

    observer.callback([intersectionEntry(false)], undefined as never);
    expect(showStickyNav.value).toBe(true);

    enabled.value = false;
    await nextTick();
    expect(observer.pause).toHaveBeenCalled();
    expect(showStickyNav.value).toBe(false);
    wrapper.unmount();
  });

  it('resets to false and resumes when enabled flips back on', async () => {
    const enabled = ref(false);
    const { showStickyNav, wrapper } = setup(enabled);
    const observer = observers[0] as CapturedObserver;
    expect(observer.pause).toHaveBeenCalled();
    expect(observer.resume).not.toHaveBeenCalled();
    expect(showStickyNav.value).toBe(false);

    enabled.value = true;
    await nextTick();
    expect(observer.resume).toHaveBeenCalled();
    expect(showStickyNav.value).toBe(false);

    observer.callback([intersectionEntry(false)], undefined as never);
    expect(showStickyNav.value).toBe(true);
    wrapper.unmount();
  });
});
