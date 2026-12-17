<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed } from "vue";
import { RouterLink, useRoute } from "vue-router";

import KeyBox from "@/components/KeyBox.vue";
import type { CatalogProduct } from "@/features/products/api";
import { num } from "@/utils/numbers";

// Products with their client keys, under a heading for each group, or flat with the group under each name when they
// come from a search across families. Every key whole, in a fixed-width font, with a button that copies it; how many
// machines here have each; and a way to open it.
const props = defineProps<{ products: CatalogProduct[]; flat?: boolean }>();
const route = useRoute();

const rows = computed(() => {
  const out: ({ group: string } | { product: CatalogProduct })[] = [];
  let group = "";
  for (const p of props.products) {
    if (!props.flat && p.group !== group) {
      group = p.group;
      out.push({ group });
    }
    out.push({ product: p });
  }
  return out;
});
</script>

<template>
  <table class="table ac-table ac-stack table-hover align-middle">
    <thead>
      <tr>
        <th scope="col">Product</th>
        <th scope="col">Client key</th>
        <th scope="col" class="text-end">Machines</th>
        <th scope="col" class="ac-cell-end"><span class="visually-hidden">Open</span></th>
      </tr>
    </thead>
    <tbody>
      <template v-for="row in rows" :key="'group' in row ? `g:${row.group}` : row.product.sku_id">
        <tr v-if="'group' in row" class="ac-group-row">
          <th colspan="4" scope="colgroup">{{ row.group }}</th>
        </tr>
        <tr v-else :class="{ 'is-chosen': route.params.sku === row.product.sku_id }">
          <td>
            <RouterLink :to="{ name: 'product', params: { sku: row.product.sku_id }, query: route.query }"
              ><span class="ac-row-name wrap">{{ row.product.name }}</span></RouterLink
            >
            <span v-if="flat" class="ac-row-sub">{{ row.product.group }}</span>
          </td>
          <td data-l="Key"><KeyBox :value="row.product.key" :what="`the key for ${row.product.name}`" /></td>
          <td class="text-end" data-l="Machines">
            <RouterLink
              v-if="row.product.machines"
              :to="{ name: 'machines', query: { product: row.product.sku_id } }"
              >{{ num(row.product.machines) }}</RouterLink
            >
            <span v-else class="text-body-secondary">—</span>
          </td>
          <td class="ac-cell-end">
            <RouterLink
              :to="{ name: 'product', params: { sku: row.product.sku_id }, query: route.query }"
              class="ac-row-go"
              :aria-label="`Open ${row.product.name}`"
              ><i class="bi bi-chevron-right" aria-hidden="true"></i
            ></RouterLink>
          </td>
        </tr>
      </template>
    </tbody>
  </table>
</template>
