<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed, useId, watch } from "vue";

import type { Family } from "@/api/types";
import type { CatalogProduct } from "@/features/products/api";

// Choosing the edition a machine runs, for the commands below to carry its key: the products the network has first,
// the most machines first, then the rest of the current versions by name. Until one is chosen, the one most used is,
// or else the everyday one (preferred).
const props = defineProps<{
  label: string;
  products: CatalogProduct[];
  families: Family[];
  preferred: (p: CatalogProduct) => boolean;
}>();
const chosen = defineModel<string>({ required: true });
const id = useId();

const list = computed(() =>
  props.products
    .filter((p) => props.families.includes(p.family) && p.current)
    .sort((a, b) => b.machines - a.machines || a.name.localeCompare(b.name)),
);
watch(
  list,
  (all) => {
    if (!all.some((p) => p.sku_id === chosen.value)) {
      const first = all[0];
      chosen.value = (first && first.machines > 0 ? first : (all.find(props.preferred) ?? first))?.sku_id ?? "";
    }
  },
  { immediate: true },
);
</script>

<template>
  <div class="ac-pick">
    <label class="form-label" :for="id">{{ label }}</label>
    <select :id="id" v-model="chosen" class="form-select">
      <option v-for="p in list" :key="p.sku_id" :value="p.sku_id">{{ p.name }}</option>
    </select>
  </div>
</template>
