<script setup lang="ts">
import { TooltipContent, TooltipPortal, TooltipProvider, TooltipRoot, TooltipTrigger } from 'reka-ui';
import InfoTooltipBubble from './InfoTooltipBubble.vue';

const open = defineModel<boolean>('open', { default: false });
</script>

<template>
  <!--
    Provider per instance rather than one at app level: reka's docs show it wrapping each tooltip,
    and it keeps every consumer (and its unit test) self-contained. delayDuration 0 preserves the
    old open-on-hover-without-delay timing.
  -->
  <TooltipProvider :delay-duration="0">
    <!--
      disableClosingTrigger: the consumer's own click handler toggles the controlled open state, so
      reka's trigger pointerdown/click must not close it a second time (a pointerdown-close followed
      by the click toggle would leave the tooltip open instead of toggled closed).
      disableHoverableContent: closes on trigger pointerleave immediately, like the pre-reka bubble;
      without it reka keeps the tooltip open while the pointer travels toward the content.
    -->
    <TooltipRoot v-model:open="open" disable-closing-trigger disable-hoverable-content>
      <TooltipTrigger as-child>
        <slot name="trigger" />
      </TooltipTrigger>
      <TooltipPortal>
        <Transition name="info-tooltip-fade">
          <TooltipContent
            v-if="open"
            force-mount
            as-child
            side="bottom"
            align="center"
            :side-offset="6"
            :collision-padding="8"
          >
            <InfoTooltipBubble><slot /></InfoTooltipBubble>
          </TooltipContent>
        </Transition>
      </TooltipPortal>
    </TooltipRoot>
  </TooltipProvider>
</template>
