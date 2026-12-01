import { ref, watch, type Ref } from 'vue';
import { useIntersectionObserver } from '@vueuse/core';

export function useStickyWhileScrolled(
  containerRef: Ref<HTMLElement | null>,
  sentinelRef: Ref<HTMLElement | null>,
  options: { enabled: Ref<boolean> },
): Ref<boolean> {
  const showStickyNav = ref(false);

  const { pause, resume } = useIntersectionObserver(
    sentinelRef,
    ([entry]) => {
      if (entry) showStickyNav.value = !entry.isIntersecting;
    },
    { root: containerRef, threshold: 0 },
  );

  watch(
    options.enabled,
    (enabled) => {
      showStickyNav.value = false;
      if (enabled) resume();
      else pause();
    },
    { immediate: true },
  );

  return showStickyNav;
}
