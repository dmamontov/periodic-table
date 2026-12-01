import { ref, watch, type Ref } from 'vue';
import { getCollectionSpectrum } from '../utils/collection/spectrumLoader';
import type { CollectionSpectrumData } from '../typings/collection/spectrum';

export interface UseSpectrumFetchOptions {
  enabled?: Ref<boolean>;
  cache?: Map<string, CollectionSpectrumData | null>;
  transform?: (data: CollectionSpectrumData) => CollectionSpectrumData | null;
  clearOnRefetch?: boolean;
  clearWhenDisabled?: boolean;
}

export function useSpectrumFetch(
  id: Ref<string | null | undefined>,
  options: UseSpectrumFetchOptions = {},
): { data: Ref<CollectionSpectrumData | null>; pending: Ref<boolean> } {
  const { enabled, cache, transform, clearOnRefetch = false, clearWhenDisabled = false } = options;
  const isEnabled = enabled ?? ref(true);

  const data = ref<CollectionSpectrumData | null>(null);
  const pending = ref(false);

  watch(
    [id, isEnabled],
    async ([currentId, active], _, onCleanup) => {
      if (!active) {
        pending.value = false;
        if (clearWhenDisabled) data.value = null;
        return;
      }
      if (!currentId) {
        data.value = null;
        pending.value = false;
        return;
      }
      if (cache?.has(currentId)) {
        data.value = cache.get(currentId) ?? null;
        pending.value = false;
        return;
      }
      if (clearOnRefetch) data.value = null;
      pending.value = true;

      let stale = false;
      onCleanup(() => {
        stale = true;
      });

      const fetched = await getCollectionSpectrum(currentId).catch(() => null);
      cache?.set(currentId, fetched);
      if (stale) return;
      data.value = fetched ? (transform ? transform(fetched) : fetched) : null;
      pending.value = false;
    },
    { immediate: true },
  );

  return { data, pending };
}
