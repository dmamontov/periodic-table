<script setup lang="ts">
import { ToggleGroupItem } from 'reka-ui';
import { useId } from 'vue';

defineProps<{
  active?: boolean;
  ariaLabel?: string;
}>();

defineEmits<{ click: [] }>();

// ToggleGroupItem requires a value. Consumers never bind one (they toggle the active prop
// themselves), so each button registers a unique synthetic value and the group model stays
// consumer-agnostic; reka's roving-focus bookkeeping is the only thing reading it.
const value = useId();
</script>

<template>
  <ToggleGroupItem :value="value" as-child>
    <button
      type="button"
      class="pill-switcher-btn"
      :class="{ 'pill-switcher-btn--active': active }"
      :aria-pressed="active"
      :aria-label="ariaLabel"
      :data-state="active ? 'on' : 'off'"
      @click="$emit('click')"
    >
      <slot />
    </button>
  </ToggleGroupItem>
</template>

<style scoped>
.pill-switcher-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: var(--pill-switcher-min-width);
  height: var(--pill-switcher-height);
  padding: 0 var(--pill-switcher-padding-x);
  border: none;
  border-radius: 4px;
  background: transparent;
  color: var(--color-text-muted);
  cursor: pointer;
  transition:
    background-color 0.15s ease,
    color 0.15s ease;
}

.pill-switcher-btn:hover {
  color: var(--color-text);
}

.pill-switcher-btn--active {
  background: var(--color-bg-elevated);
  color: var(--color-text);
  box-shadow: 0 1px 2px var(--color-shadow);
}

@media (max-width: 900px) {
  .pill-switcher-btn {
    min-width: 32px;
    padding-inline: 6px;
  }
}
</style>
