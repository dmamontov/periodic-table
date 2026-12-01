<script setup lang="ts">
import { ToggleGroupItem } from 'reka-ui';
import { getCurrentInstance, useId } from 'vue';

defineProps<{
  active?: boolean;
  ariaLabel?: string;
}>();

defineEmits<{ click: [] }>();

// ToggleGroupItem requires a value. Consumers never bind one (they toggle the active prop
// themselves), so each button registers a unique synthetic value and the group model stays
// consumer-agnostic; reka's roving-focus bookkeeping is the only thing reading it.
const value = useId();

// reka's Toggle renders a fragment (button plus a hidden-input v-if comment), so Vue's
// scope-id fallthrough stops there and the consumer's scoped styles (e.g.
// .lang-switcher__btn font rules) stop matching the button. reka already forwards
// ToggleGroupItem's own scope id (this file's) onto the button; forward the consumer's
// scope id the same way, as a plain attribute carried through fallthrough attrs.
const consumerScopeId = getCurrentInstance()?.vnode.scopeId;
const consumerScopeIdAttrs = consumerScopeId ? { [consumerScopeId]: '' } : {};
</script>

<template>
  <!--
 No as-child: the item must render reka's real single-root button, with our classes and
       aria bindings falling through onto it. Our aria-pressed and data-state follow the active
       prop and merge after reka's internal model-driven ones, so they win. 
-->
  <ToggleGroupItem
    v-bind="consumerScopeIdAttrs"
    :value="value"
    class="pill-switcher-btn"
    :class="{ 'pill-switcher-btn--active': active }"
    type="button"
    :aria-pressed="active"
    :aria-label="ariaLabel"
    :data-state="active ? 'on' : 'off'"
    @click="$emit('click')"
  >
    <slot />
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
