import { beforeEach, describe, expect, it, vi } from 'vitest';
import { nextTick, ref } from 'vue';
import { flushPromises } from '@vue/test-utils';
import type { CollectionSpectrumData } from '../../src/typings/collection/spectrum';
import { withSetup } from '../helpers/withSetup';

const { getCollectionSpectrumMock } = vi.hoisted(() => ({
  getCollectionSpectrumMock: vi.fn<(id: string | null | undefined) => Promise<CollectionSpectrumData | null>>(),
}));

vi.mock('../../src/utils/collection/spectrumLoader', () => ({
  getCollectionSpectrum: getCollectionSpectrumMock,
}));

const { useSpectrumFetch } = await import('../../src/hooks/useSpectrumFetch');

const SPECTRUM = { channels: [] } as unknown as CollectionSpectrumData;
const OTHER = { channels: [1] } as unknown as CollectionSpectrumData;

function deferred<T>() {
  let resolve!: (value: T) => void;
  const promise = new Promise<T>((res) => {
    resolve = res;
  });
  return { promise, resolve };
}

describe('useSpectrumFetch', () => {
  beforeEach(() => {
    getCollectionSpectrumMock.mockReset();
  });

  it('fetches immediately on mount with a truthy id and exposes the result with pending false after resolve', async () => {
    getCollectionSpectrumMock.mockResolvedValue(SPECTRUM);
    const [hook, wrapper] = withSetup(() => useSpectrumFetch(ref('a')));
    try {
      expect(getCollectionSpectrumMock).toHaveBeenCalledWith('a');
      expect(hook.pending.value).toBe(true);
      expect(hook.data.value).toBeNull();

      await flushPromises();
      expect(hook.data.value).toStrictEqual(SPECTRUM);
      expect(hook.pending.value).toBe(false);
    } finally {
      wrapper.unmount();
    }
  });

  it('stays empty and never pending with an undefined id', async () => {
    getCollectionSpectrumMock.mockResolvedValue(SPECTRUM);
    const [hook, wrapper] = withSetup(() => useSpectrumFetch(ref<string | null | undefined>(undefined)));
    try {
      await flushPromises();
      expect(getCollectionSpectrumMock).not.toHaveBeenCalled();
      expect(hook.data.value).toBeNull();
      expect(hook.pending.value).toBe(false);
    } finally {
      wrapper.unmount();
    }
  });

  it('does not fetch while disabled and fetches once enabled flips true', async () => {
    getCollectionSpectrumMock.mockResolvedValue(SPECTRUM);
    const enabled = ref(false);
    const id = ref<string | null | undefined>('a');
    const [hook, wrapper] = withSetup(() => useSpectrumFetch(id, { enabled }));
    try {
      expect(getCollectionSpectrumMock).not.toHaveBeenCalled();
      expect(hook.data.value).toBeNull();
      expect(hook.pending.value).toBe(false);

      enabled.value = true;
      await nextTick();
      await flushPromises();
      expect(getCollectionSpectrumMock).toHaveBeenCalledWith('a');
      expect(hook.data.value).toStrictEqual(SPECTRUM);
    } finally {
      wrapper.unmount();
    }
  });

  it('retains data when disabled by default and clears it when clearWhenDisabled is true', async () => {
    getCollectionSpectrumMock.mockResolvedValue(SPECTRUM);
    const enabled = ref(true);
    const id = ref('a');
    const [kept, keptWrapper] = withSetup(() => useSpectrumFetch(id, { enabled }));
    await flushPromises();
    try {
      expect(kept.data.value).toStrictEqual(SPECTRUM);

      enabled.value = false;
      await nextTick();
      expect(getCollectionSpectrumMock).toHaveBeenCalledTimes(1);
      expect(kept.data.value).toStrictEqual(SPECTRUM);

      const [cleared, clearedWrapper] = withSetup(() => useSpectrumFetch(id, { enabled, clearWhenDisabled: true }));
      try {
        enabled.value = true;
        await nextTick();
        await flushPromises();
        expect(cleared.data.value).toStrictEqual(SPECTRUM);

        enabled.value = false;
        await nextTick();
        expect(cleared.data.value).toBeNull();
      } finally {
        clearedWrapper.unmount();
      }
    } finally {
      keptWrapper.unmount();
    }
  });

  it('serves a cache hit synchronously without refetching', async () => {
    getCollectionSpectrumMock.mockResolvedValue(SPECTRUM);
    const cache = new Map<string, CollectionSpectrumData | null>();
    const [first, firstWrapper] = withSetup(() => useSpectrumFetch(ref('a'), { cache }));
    await flushPromises();
    try {
      expect(first.data.value).toStrictEqual(SPECTRUM);
      expect(getCollectionSpectrumMock).toHaveBeenCalledTimes(1);

      const [second, secondWrapper] = withSetup(() => useSpectrumFetch(ref('a'), { cache }));
      try {
        expect(second.data.value).toStrictEqual(SPECTRUM);
        expect(second.pending.value).toBe(false);
        expect(getCollectionSpectrumMock).toHaveBeenCalledTimes(1);
        await flushPromises();
        expect(getCollectionSpectrumMock).toHaveBeenCalledTimes(1);
      } finally {
        secondWrapper.unmount();
      }
    } finally {
      firstWrapper.unmount();
    }
  });

  it('serves a cached null synchronously without refetching', async () => {
    getCollectionSpectrumMock.mockResolvedValue(null);
    const cache = new Map<string, CollectionSpectrumData | null>();
    const [first, firstWrapper] = withSetup(() => useSpectrumFetch(ref('empty'), { cache }));
    await flushPromises();
    try {
      expect(first.data.value).toBeNull();
      expect(getCollectionSpectrumMock).toHaveBeenCalledTimes(1);

      const [second, secondWrapper] = withSetup(() => useSpectrumFetch(ref('empty'), { cache }));
      try {
        expect(second.data.value).toBeNull();
        expect(second.pending.value).toBe(false);
        expect(getCollectionSpectrumMock).toHaveBeenCalledTimes(1);
        await flushPromises();
        expect(getCollectionSpectrumMock).toHaveBeenCalledTimes(1);
      } finally {
        secondWrapper.unmount();
      }
    } finally {
      firstWrapper.unmount();
    }
  });

  it('clears data to null while the new id is in flight when clearOnRefetch is true', async () => {
    const pendingFetch = deferred<CollectionSpectrumData | null>();
    getCollectionSpectrumMock.mockImplementation(async (id) => (id === 'a' ? SPECTRUM : pendingFetch.promise));
    const id = ref<string | null | undefined>('a');
    const [hook, wrapper] = withSetup(() => useSpectrumFetch(id, { clearOnRefetch: true }));
    await flushPromises();
    try {
      expect(hook.data.value).toStrictEqual(SPECTRUM);

      id.value = 'b';
      await nextTick();
      expect(hook.data.value).toBeNull();
      expect(hook.pending.value).toBe(true);

      pendingFetch.resolve(OTHER);
      await flushPromises();
      expect(hook.data.value).toStrictEqual(OTHER);
      expect(hook.pending.value).toBe(false);
    } finally {
      wrapper.unmount();
    }
  });

  it('keeps the previous data until the new id resolves when clearOnRefetch is false', async () => {
    const pendingFetch = deferred<CollectionSpectrumData | null>();
    getCollectionSpectrumMock.mockImplementation(async (id) => (id === 'a' ? SPECTRUM : pendingFetch.promise));
    const id = ref<string | null | undefined>('a');
    const [hook, wrapper] = withSetup(() => useSpectrumFetch(id));
    await flushPromises();
    try {
      expect(hook.data.value).toStrictEqual(SPECTRUM);

      id.value = 'b';
      await nextTick();
      expect(hook.data.value).toStrictEqual(SPECTRUM);
      expect(hook.pending.value).toBe(true);

      pendingFetch.resolve(OTHER);
      await flushPromises();
      expect(hook.data.value).toStrictEqual(OTHER);
    } finally {
      wrapper.unmount();
    }
  });

  it('discards a late response when the id changes while a fetch is pending', async () => {
    const slowFetch = deferred<CollectionSpectrumData | null>();
    const fastFetch = deferred<CollectionSpectrumData | null>();
    getCollectionSpectrumMock.mockImplementation(async (id) => (id === 'a' ? slowFetch.promise : fastFetch.promise));
    const id = ref<string | null | undefined>('a');
    const [hook, wrapper] = withSetup(() => useSpectrumFetch(id));
    try {
      id.value = 'b';
      await nextTick();

      fastFetch.resolve(OTHER);
      await flushPromises();
      expect(hook.data.value).toStrictEqual(OTHER);

      slowFetch.resolve(SPECTRUM);
      await flushPromises();
      expect(hook.data.value).toStrictEqual(OTHER);
    } finally {
      wrapper.unmount();
    }
  });

  it('applies transform to the fetched value and stores the raw value in the cache', async () => {
    getCollectionSpectrumMock.mockImplementation((id) => Promise.resolve(id === 'a' ? SPECTRUM : OTHER));
    const cache = new Map<string, CollectionSpectrumData | null>();
    const transform = vi.fn((data: CollectionSpectrumData) => (data === SPECTRUM ? data : null));
    const id = ref<string | null | undefined>('a');
    const [hook, wrapper] = withSetup(() => useSpectrumFetch(id, { cache, transform }));
    await flushPromises();
    try {
      expect(hook.data.value).toStrictEqual(SPECTRUM);
      expect(cache.get('a')).toBe(SPECTRUM);

      id.value = 'b';
      await nextTick();
      await flushPromises();
      expect(hook.data.value).toBeNull();
      expect(cache.get('b')).toBe(OTHER);
      expect(transform).toHaveBeenCalledWith(OTHER);
    } finally {
      wrapper.unmount();
    }
  });

  it('maps a rejected fetch to null and caches the null', async () => {
    getCollectionSpectrumMock.mockRejectedValue(new Error('aborted'));
    const cache = new Map<string, CollectionSpectrumData | null>();
    const [hook, wrapper] = withSetup(() => useSpectrumFetch(ref('a'), { cache }));
    try {
      await flushPromises();
      expect(hook.data.value).toBeNull();
      expect(hook.pending.value).toBe(false);
      expect(cache.get('a')).toBeNull();
    } finally {
      wrapper.unmount();
    }
  });

  it('skips transform and stays null when the fetch resolves to null', async () => {
    getCollectionSpectrumMock.mockResolvedValue(null);
    const transform = vi.fn((data: CollectionSpectrumData) => data);
    const [hook, wrapper] = withSetup(() => useSpectrumFetch(ref('a'), { transform }));
    try {
      await flushPromises();
      expect(hook.data.value).toBeNull();
      expect(transform).not.toHaveBeenCalled();
    } finally {
      wrapper.unmount();
    }
  });
});
