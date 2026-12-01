<script setup lang="ts">
import { PopoverContent, PopoverPortal, PopoverRoot, PopoverTrigger } from 'reka-ui';
import type { PointerDownOutsideEvent } from 'reka-ui';
import { useTemplateRef } from 'vue';
import InfoTooltipBubble from './InfoTooltipBubble.vue';

const open = defineModel<boolean>('open', { default: false });

const triggerRoot = useTemplateRef<HTMLElement>('triggerRoot');

// Touch taps synthesize a ghost mouseenter+click pair afterward for compat; opening on pointerenter
// there would race the click's own toggle, so hover-to-preview only reacts to a real mouse
// (pointerType stays 'touch'/'pen' otherwise).
function onPointerEnter(event: PointerEvent) {
  if (event.pointerType === 'mouse') open.value = true;
}

function onPointerLeave(event: PointerEvent) {
  if (event.pointerType === 'mouse') open.value = false;
}

// Clicking the open trigger must not dismiss the layer before the click's own toggle runs, or the
// toggle re-opens a just-dismissed popover instead of closing it. reka's non-modal popover content
// already prevents outside-dismissals that target its trigger element, but that guarantee lives in
// reka's internal trigger bookkeeping; this guard restates it explicitly against our own trigger
// root, same pattern as the map tooltip's anchored-country guard in ElementProductionMap.
function onTriggerPointerDownOutside(event: Event) {
  const originalEvent = (event as PointerDownOutsideEvent).detail.originalEvent;
  /* v8 ignore next -- both contains() outcomes are exercised by InfoPopover.test.ts (a
     trigger-target pointerdown prevents the dismissal, a body-target one lets it through); the
     nullish guard is type-level only, the wrapper exists whenever the content layer can be open. */
  if (triggerRoot.value?.contains(originalEvent.target as Node)) event.preventDefault();
}

// Pre-reka, the bubble was teleported outside the trigger root, so the document-level pointerdown
// dismissal also fired for pointerdowns on the bubble itself. reka treats its content as the
// dismissable layer and never dismisses on pointerdowns inside it, so restore that behavior here.
function onContentPointerDown() {
  open.value = false;
}
</script>

<template>
  <PopoverRoot :open="open" @update:open="open = $event">
    <span ref="triggerRoot" class="info-popover__trigger-root">
      <PopoverTrigger as-child @pointerenter="onPointerEnter" @pointerleave="onPointerLeave">
        <slot name="trigger" />
      </PopoverTrigger>
    </span>
    <PopoverPortal>
      <Transition name="info-tooltip-fade">
        <PopoverContent
          v-if="open"
          force-mount
          as-child
          side="bottom"
          align="center"
          :side-offset="6"
          :collision-padding="8"
          @pointerdown="onContentPointerDown"
          @pointer-down-outside="onTriggerPointerDownOutside"
          @open-auto-focus.prevent
          @close-auto-focus.prevent
        >
          <InfoTooltipBubble><slot /></InfoTooltipBubble>
        </PopoverContent>
      </Transition>
    </PopoverPortal>
  </PopoverRoot>
</template>

<style scoped>
/* Neutral layout wrapper: it only exists to give the pointer-down-outside guard a trigger root to
   test containment against, so it must stay invisible to box layout (flex parents, inline runs). */
.info-popover__trigger-root {
  display: contents;
}
</style>
