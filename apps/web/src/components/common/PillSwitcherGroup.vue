<script setup lang="ts">
import { ToggleGroupRoot } from 'reka-ui';

defineProps<{
  ariaLabel?: string;
}>();
</script>

<template>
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
