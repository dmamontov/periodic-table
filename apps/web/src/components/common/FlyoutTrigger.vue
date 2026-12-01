<script setup lang="ts">
import { PopoverContent, PopoverRoot } from 'reka-ui';
import type { PointerDownOutsideEvent } from 'reka-ui';
import { computed, ref, useTemplateRef, watch } from 'vue';

const props = defineProps<{
  toggleAriaLabel: string;
  flyoutAriaLabel?: string;
  /** Element type for the flyout panel — 'nav' for a semantic menu, 'div' (default) otherwise. */
  panelTag?: string;
}>();

const emit = defineEmits<{ open: []; close: [] }>();

const rootEl = useTemplateRef<HTMLElement>('rootEl');
const isOpen = ref(false);

function open() {
  isOpen.value = true;
}

function close() {
  isOpen.value = false;
}

function toggle() {
  isOpen.value = !isOpen.value;
}

watch(isOpen, (value) => {
  if (value) return;
  emit('close');
});

function onPanelMounted() {
  /* v8 ignore next */
  if (isOpen.value) emit('open');
}

/* v8 ignore next */
const flyoutAnchor = computed(() => rootEl.value?.parentElement ?? undefined);

const panelStyle = { width: 'min(var(--reka-popper-anchor-width, 280px), calc(100vw - 24px))' };

function onPointerDownOutside(event: Event) {
  const originalEvent = (event as PointerDownOutsideEvent).detail.originalEvent;
  /* v8 ignore next */
  if (rootEl.value?.contains(originalEvent.target as Node)) event.preventDefault();
}

defineExpose({ open, close });
</script>

<template>
  <div ref="rootEl" class="flyout-trigger" :class="{ 'flyout-trigger--open': isOpen }">
    <button
      type="button"
      class="flyout-trigger__toggle"
      :aria-label="toggleAriaLabel"
      :aria-expanded="isOpen"
      @click="toggle"
    >
      <slot name="icon" />
    </button>

    <PopoverRoot as-child :open="isOpen" @update:open="isOpen = $event">
      <Transition name="flyout-trigger-fade">
        <PopoverContent
          v-if="isOpen"
          force-mount
          as-child
          side="bottom"
          align="start"
          :side-offset="6"
          :collision-padding="12"
          :reference="flyoutAnchor"
          @pointer-down-outside="onPointerDownOutside"
          @open-auto-focus.prevent
          @close-auto-focus.prevent
        >
          <component
            :is="props.panelTag ?? 'div'"
            class="flyout-trigger__panel"
            :style="panelStyle"
            :aria-label="flyoutAriaLabel"
            :role="props.panelTag === 'nav' ? 'navigation' : undefined"
            @vue:mounted="onPanelMounted"
          >
            <slot />
          </component>
        </PopoverContent>
      </Transition>
    </PopoverRoot>
  </div>
</template>

<style scoped>
.flyout-trigger {
  position: relative;
  display: inline-flex;
  align-items: center;
  padding: 2px;
  border-radius: 6px;
  background: var(--color-bg-muted);
}

.flyout-trigger__toggle {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  width: var(--pill-switcher-height);
  height: var(--pill-switcher-height);
  border: none;
  border-radius: 4px;
  background: transparent;
  color: var(--color-text-muted);
  cursor: pointer;
  transition:
    background-color 0.15s ease,
    color 0.15s ease;
}

.flyout-trigger__toggle:hover {
  color: var(--color-text);
}

.flyout-trigger--open .flyout-trigger__toggle {
  background: var(--color-bg-elevated);
  color: var(--color-text);
  box-shadow: 0 1px 2px var(--color-shadow);
}

.flyout-trigger__panel {
  z-index: 50;
  display: flex;
  flex-direction: column;
  border: 1px solid var(--color-border);
  border-radius: 6px;
  background: var(--color-bg-elevated);
  box-shadow: 0 8px 24px var(--color-shadow-lg);
  overflow: hidden;
}
</style>

<style>
.flyout-trigger-fade-enter-active,
.flyout-trigger-fade-leave-active {
  transition:
    opacity 0.15s ease,
    translate 0.15s ease;
}

.flyout-trigger-fade-enter-from,
.flyout-trigger-fade-leave-to {
  opacity: 0;
  translate: 0 -4px;
}
</style>
