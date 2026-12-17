<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed } from "vue";

// Nothing here yet, or nothing at this address: an icon in a tile, a heading, what would be here (the default slot), and
// the way on (the actions slot). The heading is at whichever level the page's outline needs, and is drawn the same at
// every level.
const props = withDefaults(defineProps<{ icon: string; title: string; level?: 1 | 2 | 3 }>(), { level: 2 });
const heading = computed(() => `h${props.level}`);
</script>

<template>
  <div class="ac-empty">
    <span class="ac-empty-ic"><i class="bi" :class="icon" aria-hidden="true"></i></span>
    <component :is="heading" class="ac-empty-title">{{ title }}</component>
    <p v-if="$slots.default"><slot /></p>
    <div v-if="$slots.actions" class="d-flex flex-wrap justify-content-center gap-2 mt-2">
      <slot name="actions" />
    </div>
    <slot name="after" />
  </div>
</template>
