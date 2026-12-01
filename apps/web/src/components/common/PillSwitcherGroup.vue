<script setup lang="ts">
import { ToggleGroupRoot } from 'reka-ui';

defineProps<{
  ariaLabel?: string;
}>();
</script>

<template>
  <!--
 No as-child: reka must render its own single-root div, otherwise the v-if comment of the
       hidden form input makes the rendered root a fragment and Vue drops both the consumer's
       scope id and fallthrough class from it, breaking consumer scoped styles. 
-->
  <ToggleGroupRoot type="single" class="pill-switcher-group" :aria-label="ariaLabel">
    <slot />
  </ToggleGroupRoot>
</template>

<style scoped>
.pill-switcher-group {
  display: inline-flex;
  gap: 2px;
  padding: 2px;
  border-radius: 6px;
  background: var(--color-bg-muted);
}
</style>
