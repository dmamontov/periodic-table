import { computed, ref, type ComputedRef, type Ref } from 'vue';
import { cyclicIndex } from '../utils/cyclicIndex';

export function useCyclicPager(
  count: Ref<number>,
  initial = 0,
): {
  index: Ref<number>;
  canNavigate: ComputedRef<boolean>;
  navigate: (delta: number) => void;
  goTo: (i: number) => void;
} {
  const index = ref(initial);
  const canNavigate = computed(() => count.value > 1);

  function navigate(delta: number) {
    if (!canNavigate.value) return;
    index.value = cyclicIndex(index.value, delta, count.value);
  }

  function goTo(i: number) {
    index.value = i;
  }

  return { index, canNavigate, navigate, goTo };
}
