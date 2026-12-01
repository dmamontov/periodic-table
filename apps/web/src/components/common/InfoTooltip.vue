<script setup lang="ts">
import { TooltipContent, TooltipPortal, TooltipProvider, TooltipRoot, TooltipTrigger } from 'reka-ui';
import InfoTooltipBubble from './InfoTooltipBubble.vue';

const open = defineModel<boolean>('open', { default: false });
</script>

<template>
  <TooltipProvider :delay-duration="0">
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
