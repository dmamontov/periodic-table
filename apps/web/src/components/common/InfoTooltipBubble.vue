<template>
  <div class="info-tooltip__bubble">
    <slot />
  </div>
</template>

<!--
  Unscoped on purpose. The fade classes are applied by the consumer's Vue Transition to reka's
  popper wrapper element (the content component's root), which carries no scope attribute, and the
  bubble class itself lands on an element merged via as-child. Class names here are unique to this
  bubble, so global scoping is safe. Single source shared by InfoTooltip (reka Tooltip) and
  InfoPopover (reka Popover).
-->
<style>
.info-tooltip__bubble {
  z-index: 320;
  max-width: 240px;
  padding: 8px 10px;
  border-radius: 6px;
  background: var(--color-bg-elevated);
  border: 1px solid var(--color-border);
  box-shadow: 0 4px 16px var(--color-shadow-md);
  color: var(--color-text);
  font-size: 11px;
  font-weight: 500;
  line-height: 1.4;
}

.info-tooltip-fade-enter-active,
.info-tooltip-fade-leave-active {
  transition: opacity 0.12s ease;
}

.info-tooltip-fade-enter-from,
.info-tooltip-fade-leave-to {
  opacity: 0;
}
</style>
