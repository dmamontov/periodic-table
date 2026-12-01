<script setup lang="ts">
import { DialogContent, DialogPortal, DialogRoot, DialogTitle, VisuallyHidden } from 'reka-ui';

defineProps<{
  isOpen: boolean;
  closeLabel: string;
  /** Accessible dialog name (reka warns without a DialogTitle). Consumers own the visible heading; this mirrors its text for screen readers. */
  title: string;
  /** Class applied to the drawer's own <aside> (not just the wrapping Teleport root) — needed since Teleport content isn't a reliable target for automatic attr fallthrough. */
  panelClass?: string;
}>();

const emit = defineEmits<{ close: [] }>();

// reka returns focus on close only while focus never left the dialog scope. A real backdrop
// click focuses the backdrop button (outside the scope), so blur it first: reka treats focus
// dropped to <body> as "not moved on" and still restores it to the element focused before open.
function onBackdropClick(event: MouseEvent): void {
  (event.currentTarget as HTMLElement).blur();
  emit('close');
}
</script>

<template>
  <!-- modal=false on purpose: this drawer must keep body scroll usable, exactly like the pre-reka version. -->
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

      <!-- Outside-dismissal stays with the backdrop button only: interactOutside is prevented so neither pointer-down nor focus-outside closes the drawer behind this component's back. -->
      <DialogContent :aria-describedby="undefined" as-child force-mount tabindex="-1" @interact-outside.prevent>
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
  padding-top: env(safe-area-inset-top, 0px);
  padding-bottom: env(safe-area-inset-bottom, 0px);
  box-sizing: border-box;
  background: var(--color-bg);
  border-left: 1px solid var(--color-border);
  box-shadow: -4px 0 24px var(--color-shadow-md);
  transform: translateX(100%);
  transition: transform 0.28s cubic-bezier(0.4, 0, 0.2, 1);
  overflow: hidden;
}

.drawer-shell--open {
  transform: translateX(0);
}
</style>
