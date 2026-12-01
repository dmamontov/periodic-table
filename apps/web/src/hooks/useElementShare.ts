import { onBeforeUnmount, ref, type Ref } from 'vue';

export function useElementShare(target: () => { url: string; title: string }): {
  share: () => Promise<void>;
  copied: Ref<boolean>;
} {
  const copied = ref(false);
  let copiedTimeout: ReturnType<typeof setTimeout> | undefined;

  async function share(): Promise<void> {
    const { url, title } = target();

    if (navigator.share) {
      try {
        await navigator.share({ title, url });
      } catch {
        return;
      }
      return;
    }

    try {
      await navigator.clipboard.writeText(url);
    } catch {
      return;
    }
    copied.value = true;
    clearTimeout(copiedTimeout);
    copiedTimeout = setTimeout(() => {
      copied.value = false;
    }, 1500);
  }

  onBeforeUnmount(() => clearTimeout(copiedTimeout));

  return { share, copied };
}
