<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed } from "vue";
import { RouterLink } from "vue-router";

import type { Overview } from "@/features/overview/api";
import { num } from "@/utils/numbers";

// The products in use, as bars: how many machines have each, most first, each bar against the most.
const props = defineProps<{ products: Overview["in_use"] }>();
const most = computed(() => Math.max(1, ...props.products.map((p) => p.machines)));
</script>

<template>
  <ol class="ac-rank">
    <li v-for="p in products" :key="p.sku_id">
      <span class="ac-rank-name">
        <RouterLink v-if="p.known" :to="{ name: 'product', params: { sku: p.sku_id } }">{{ p.name }}</RouterLink>
        <template v-else>{{ p.name }}</template>
      </span>
      <span class="ac-rank-track" aria-hidden="true"
        ><span
          class="ac-rank-fill"
          :class="{ office: p.family === 'office' }"
          :style="{ width: `${((p.machines / most) * 100).toFixed(1)}%` }"
        ></span
      ></span>
      <span class="ac-rank-n">{{ num(p.machines) }}</span>
    </li>
  </ol>
</template>
