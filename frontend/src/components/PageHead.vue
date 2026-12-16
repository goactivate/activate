<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { RouterLink, type RouteLocationRaw } from "vue-router";

// What every page begins with: where it is (crumbs, on a page under another, ending with here, which is the title
// unless said), its title, a line under it, and what can be done from it. A title that is more than words, as a
// machine's has its status beside its name, is drawn in the title slot; a line that is, in the sub slot.
withDefaults(
  defineProps<{ title: string; sub?: string; here?: string; crumbs?: { words: string; to: RouteLocationRaw }[] }>(),
  { sub: "", here: "", crumbs: () => [] },
);
</script>

<template>
  <div class="ac-head">
    <div class="min-w-0">
      <nav v-if="crumbs.length" aria-label="Breadcrumb">
        <ol class="breadcrumb">
          <li v-for="crumb in crumbs" :key="crumb.words" class="breadcrumb-item">
            <RouterLink :to="crumb.to">{{ crumb.words }}</RouterLink>
          </li>
          <li class="breadcrumb-item active" aria-current="page">{{ here || title }}</li>
        </ol>
      </nav>
      <h1>
        <slot name="title">{{ title }}</slot>
      </h1>
      <p v-if="sub || $slots.sub" class="ac-sub">
        <slot name="sub">{{ sub }}</slot>
      </p>
    </div>
    <div v-if="$slots.actions" class="ac-actions"><slot name="actions" /></div>
  </div>
</template>
