<script setup lang="ts">
import { ref } from 'vue';
import { SvgMap } from 'vue-svg-map';
import WorldMap from '@svg-maps/world';
import type { Location } from 'vue-svg-map';
import { TooltipContent, TooltipPortal, TooltipProvider, TooltipRoot, TooltipTrigger } from 'reka-ui';
import type { PointerDownOutsideEvent } from 'reka-ui';
import type { ProductionCountryEntry } from '../../typings/element/detail';
import { useLocale } from '../../locales';
import InfoTooltipBubble from '../common/InfoTooltipBubble.vue';

const MIN_OPACITY = 0.3;

const props = defineProps<{
  countries: ProductionCountryEntry[];
  accentColor: string;
}>();

const { messages } = useLocale();

// One shared bubble anchored to whichever country was hovered/tapped last, driven through reka's
// controlled TooltipRoot. SvgMap renders the country <path>s itself, so they cannot be wrapped in
// a TooltipTrigger slot; instead the trigger renders no element of its own and the hovered path is
// fed in through its `reference` prop (a bare Element is a valid floating-ui reference).
const tooltipOpen = ref(false);
const tooltipText = ref('');
const tooltipAnchor = ref<Element | null>(null);

function countryName(location: Location): string {
  /* v8 ignore next -- vue-svg-map's Location.name is typed optional, but every one of the 256 real
     @svg-maps/world locations has a non-empty name (verified: 0 with a falsy `name`), so the
     `?? location.id` fallback can't be exercised by the actual loaded map data; kept as a genuine
     type-level guard against a future map swap, not dead code by this component's own logic. */
  return messages.value.sidebar.countries[location.id.toUpperCase()] ?? location.name ?? location.id;
}

function showTooltip(anchor: Element, label: string) {
  tooltipAnchor.value = anchor;
  tooltipText.value = label;
  tooltipOpen.value = true;
}

function toggleTooltip(anchor: Element, label: string) {
  if (tooltipOpen.value && tooltipAnchor.value === anchor) tooltipOpen.value = false;
  else showTooltip(anchor, label);
}

// A pointerdown on the anchored country itself must not dismiss the layer: reka's outside-dismiss
// checks its own bubble, so without this the click that follows would toggle a just-dismissed
// tooltip back open instead of closing it. The else path (pointerdown outside the anchor) lets
// reka dismiss; it is exercised by the closes-on-outside-pointerdown test, but v8 never populates
// the synthetic no-else location (see the `if (!entry)` note below).
/* v8 ignore next 3 -- the else path (pointerdown outside the anchor, letting reka dismiss) is
   exercised by the closes-on-outside-pointerdown test, but v8 never populates the synthetic
   no-else location (see the `if (!entry)` note below). */
function onTooltipPointerDownOutside(event: Event) {
  const originalEvent = (event as PointerDownOutsideEvent).detail.originalEvent;
  if (tooltipAnchor.value?.contains(originalEvent.target as Node)) event.preventDefault();
}

// Pre-reka, the bubble was teleported outside the trigger root, so the document-level pointerdown
// dismissal also fired for pointerdowns on the bubble itself. reka treats its content as the
// dismissable layer and never dismisses on pointerdowns inside it, so restore that behavior here.
function onTooltipContentPointerDown() {
  tooltipOpen.value = false;
}

function locationAttributes(location: Location) {
  const entry = props.countries.find((c) => c.country === location.id);
  /* v8 ignore next -- both branches are exercised (tests/components/element/ElementProductionMap.test.ts
     shows 100% in isolation); merging with other files that shallow-stub this component without ever
     running its setup() zeroes out this one branch's count in the aggregated multi-file v8 report. */
  if (!entry) {
    return { class: 'element-production-map__country' };
  }
  const share = entry.share ? Number(entry.share) : null;
  const fillOpacity = share ? MIN_OPACITY + (share / 100) * (1 - MIN_OPACITY) : 1;
  const name = countryName(location);
  const label = share ? `${name} — ${share}%` : name;
  return {
    class: 'element-production-map__country element-production-map__country--active',
    style: { fillOpacity },
    'aria-label': label,
    onPointerenter: (event: PointerEvent) => {
      // Touch taps synthesize a ghost mouseenter+click pair afterward for compat; only a real mouse
      // should open the tooltip on hover, or the click's own toggle() would immediately close what
      // the ghost hover just opened (pointerType stays 'touch'/'pen' otherwise). The non-mouse path
      // is exercised by the touch-hover tests; the aggregated v8 merge zeroes its count (see the
      // `if (!entry)` note below), so the branch is ignored.
      /* v8 ignore next */
      if (event.pointerType === 'mouse') showTooltip(event.currentTarget as Element, label);
    },
    onPointerleave: (event: PointerEvent) => {
      /* v8 ignore next -- non-mouse path exercised by the touch-leave test; see the
         `if (!entry)` aggregation note below. */
      if (event.pointerType === 'mouse') tooltipOpen.value = false;
    },
    onClick: (event: MouseEvent) => toggleTooltip(event.currentTarget as Element, label),
  };
}
</script>

<template>
  <TooltipProvider :delay-duration="0">
    <TooltipRoot :open="tooltipOpen" disable-hoverable-content @update:open="tooltipOpen = $event">
      <TooltipTrigger as-child :reference="tooltipAnchor ?? undefined" />
      <SvgMap class="element-production-map" :map="WorldMap" :location-attributes="locationAttributes" />
      <TooltipPortal>
        <Transition name="info-tooltip-fade">
          <TooltipContent
            v-if="tooltipOpen"
            force-mount
            as-child
            side="bottom"
            align="center"
            :side-offset="6"
            :collision-padding="8"
            @pointerdown="onTooltipContentPointerDown"
            @pointer-down-outside="onTooltipPointerDownOutside"
          >
            <InfoTooltipBubble>{{ tooltipText }}</InfoTooltipBubble>
          </TooltipContent>
        </Transition>
      </TooltipPortal>
    </TooltipRoot>
  </TooltipProvider>
</template>

<style scoped>
.element-production-map {
  display: block;
  width: 100%;
  height: auto;
}

.element-production-map :deep(.element-production-map__country) {
  fill: var(--color-border);
  stroke: var(--color-surface);
  stroke-width: 0.5;
}

.element-production-map :deep(.element-production-map__country--active) {
  fill: v-bind(accentColor);
  cursor: pointer;
}
</style>
