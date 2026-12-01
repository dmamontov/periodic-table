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

// The old useDismissibleFlyout called onClose immediately on close; reka's own close paths
// (Escape, outside pointerdown) funnel through the same watcher. The open counterpart is emitted
// from the panel's mounted hook below: reka resolves its content as an async component, so the
// panel can lag the state by ticks, and consumers focus content inside the panel from the open
// handler (ElementSearch), which only works once the panel is in the DOM.
watch(isOpen, (value) => {
  if (value) return;
  emit('close');
});

function onPanelMounted() {
  /* v8 ignore next -- the guard can only take the true branch: the panel exists only while
     isOpen, since v-if renders it from the same state; see FlyoutTrigger.test.ts for the
     open-after-mount behavior this hook drives. */
  if (isOpen.value) emit('open');
}

// The old hook positioned the panel against the root's parent element (the whole header controls
// row), not the toggle button. The live parent serves as the floating-ui reference, so reka's
// autoUpdate also repositions on scroll and resize, like the old window-resize listener did.
/* v8 ignore next -- the nullish arm is unreachable by construction: this reads after mount, when
   rootEl is always set, and the parent exists whenever the component is mounted. */
const flyoutAnchor = computed(() => rootEl.value?.parentElement ?? undefined);

// Panel width: the old hook clamped the parent row's width to the viewport minus a 12px margin on
// each side. The reference width reaches the panel as reka's popper CSS variable, so the same
// clamp is expressible as pure CSS and stays correct across reka's repositions.
const panelStyle = { width: 'min(var(--reka-popper-anchor-width, 280px), calc(100vw - 24px))' };

// Clicking the open toggle must not dismiss the layer before the click's own toggle runs, or the
// toggle re-opens a just-dismissed popover instead of closing it. There is no reka PopoverTrigger
// here (the button keeps its own aria-expanded), so this guard restates the old hook's
// rootEl.contains check, same pattern as InfoPopover's trigger guard.
function onPointerDownOutside(event: Event) {
  const originalEvent = (event as PointerDownOutsideEvent).detail.originalEvent;
  /* v8 ignore next -- both outcomes are exercised by FlyoutTrigger.test.ts (a toggle-target
     pointerdown prevents the dismissal, a body-target one lets it through); the nullish guard is
     type-level only, the ref exists whenever the content layer can be open. */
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
          <!--
            reka hardcodes role="dialog" on the content; asChild merges the child's own props
            over reka's, so an explicit role restores the <nav> landmark. A div panel keeps
            reka's dialog role, which is fine for a non-semantic flyout.
          -->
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

<!--
  Unscoped on purpose. The fade classes are applied by the Vue Transition to reka's popper wrapper
  element (the PopoverContent root), which carries no scope attribute, so the scoped block above
  can never match them. The slide uses the independent `translate` property instead of `transform`
  because reka positions the wrapper with an inline transform that would override a transform
  class; translate composes with it. Class names are unique to this component, so global scoping
  is safe.
-->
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
