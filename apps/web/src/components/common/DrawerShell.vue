<script setup lang="ts">
import { DialogContent, DialogPortal, DialogRoot, DialogTitle, VisuallyHidden } from 'reka-ui';

defineProps<{
  isOpen: boolean;
  closeLabel: string;
  title: string;
  /** Class applied to the drawer's own <aside> (not just the wrapping Teleport root) — needed since Teleport content isn't a reliable target for automatic attr fallthrough. */
  panelClass?: string;
}>();

const emit = defineEmits<{ close: [] }>();

function onBackdropClick(event: MouseEvent): void {
  (event.currentTarget as HTMLElement).blur();
  emit('close');
}
</script>

<template>
  <DialogRoot :open="isOpen" :modal="false" @update:open="emit('close')">
    <DialogPortal>
      <Transition name="drawer-shell-backdrop">
        <button
          v-if="isOpen"
          type="button"
          class="drawer-shell__backdrop"
          :aria-label="closeLabel"
          @click="onBackdropClick"
        />
      </Transition>

      <DialogContent
        :aria-describedby="undefined"
        as-child
        force-mount
        tabindex="-1"
        @interact-outside.prevent
        @open-auto-focus.prevent
      >
        <aside class="drawer-shell" :class="[panelClass, { 'drawer-shell--open': isOpen }]" :aria-hidden="!isOpen">
          <VisuallyHidden>
            <DialogTitle>{{ title }}</DialogTitle>
          </VisuallyHidden>
          <slot />
        </aside>
      </DialogContent>
    </DialogPortal>
  </DialogRoot>
</template>

<style scoped>
.drawer-shell__backdrop {
  position: fixed;
  inset: 0;
  z-index: 200;
  border: none;
  background: var(--color-overlay);
  cursor: pointer;
}

.drawer-shell-backdrop-enter-active,
.drawer-shell-backdrop-leave-active {
  transition: opacity 0.25s ease;
}

.drawer-shell-backdrop-enter-from,
.drawer-shell-backdrop-leave-to {
  opacity: 0;
}

.drawer-shell {
  position: fixed;
  top: 0;
  right: 0;
  z-index: 210;
  width: min(400px, 100vw);
  height: 100vh;
  box-sizing: border-box;
  background: var(--color-bg);
  border-left: 1px solid var(--color-border);
  box-shadow: -4px 0 24px var(--color-shadow-md);
  transform: translateX(100%);
  transition: transform 0.28s cubic-bezier(0.4, 0, 0.2, 1);
  overflow: hidden;
}

html.pwa-iphone .drawer-shell {
  bottom: 0;
  height: auto;
}

.drawer-shell--open {
  transform: translateX(0);
}

@media (orientation: portrait) {
  html.pwa-iphone .drawer-shell,
  html.pwa-iphone .drawer-shell__backdrop {
    position: absolute;
    top: var(--pwa-content-top);
    bottom: auto;
    height: 100%;
  }

  html.pwa-iphone .drawer-shell[aria-hidden='true'] {
    pointer-events: none;
  }

  html.pwa-iphone .drawer-shell--open {
    transform: none;
  }
}
</style>
