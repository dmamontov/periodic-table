<script setup lang="ts">
import { PopoverContent, PopoverPortal, PopoverRoot, PopoverTrigger } from 'reka-ui';
import type { PointerDownOutsideEvent } from 'reka-ui';
import { useTemplateRef } from 'vue';
import InfoTooltipBubble from './InfoTooltipBubble.vue';

const open = defineModel<boolean>('open', { default: false });

const triggerRoot = useTemplateRef<HTMLElement>('triggerRoot');

function onPointerEnter(event: PointerEvent) {
  if (event.pointerType === 'mouse') open.value = true;
}

function onPointerLeave(event: PointerEvent) {
  if (event.pointerType === 'mouse') open.value = false;
}

function onTriggerPointerDownOutside(event: Event) {
  const originalEvent = (event as PointerDownOutsideEvent).detail.originalEvent;
  /* v8 ignore next */
  if (triggerRoot.value?.contains(originalEvent.target as Node)) event.preventDefault();
}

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
.info-popover__trigger-root {
  display: contents;
}
</style>
