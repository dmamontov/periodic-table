<script setup lang="ts">
import { PopoverContent, PopoverPortal, PopoverRoot, PopoverTrigger } from 'reka-ui';
import InfoTooltipBubble from './InfoTooltipBubble.vue';

const open = defineModel<boolean>('open', { default: false });

// Touch taps synthesize a ghost mouseenter+click pair afterward for compat; opening on pointerenter
// there would race the click's own toggle, so hover-to-preview only reacts to a real mouse
// (pointerType stays 'touch'/'pen' otherwise).
function onPointerEnter(event: PointerEvent) {
  if (event.pointerType === 'mouse') open.value = true;
}

function onPointerLeave(event: PointerEvent) {
  if (event.pointerType === 'mouse') open.value = false;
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
    <PopoverTrigger as-child @pointerenter="onPointerEnter" @pointerleave="onPointerLeave">
      <slot name="trigger" />
    </PopoverTrigger>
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
          @open-auto-focus.prevent
          @close-auto-focus.prevent
        >
          <InfoTooltipBubble><slot /></InfoTooltipBubble>
        </PopoverContent>
      </Transition>
    </PopoverPortal>
  </PopoverRoot>
</template>
