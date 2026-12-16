<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { ref } from "vue";
import { RouterLink, type RouteLocationRaw } from "vue-router";
import { useCurrentInView } from "@/composables/useCurrentInView";

// The parts of a page that has more than one, as a row of links with the one shown underlined: each part has an
// address of its own, so a part can be linked to and gone back to.
defineProps<{ label: string; tabs: { words: string; to: RouteLocationRaw }[] }>();
const row = ref<HTMLElement | null>(null);
useCurrentInView(row);
</script>

<template>
  <nav ref="row" class="nav nav-underline ac-tabs mb-4" :aria-label="label">
    <RouterLink v-for="t in tabs" :key="t.words" :to="t.to" class="nav-link" exact-active-class="active">{{
      t.words
    }}</RouterLink>
  </nav>
</template>
