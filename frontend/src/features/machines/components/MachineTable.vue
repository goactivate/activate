<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed } from "vue";
import { RouterLink } from "vue-router";

import type { Machine } from "@/api/types";
import ProductName from "@/components/ProductName.vue";
import StatusBadge from "@/components/StatusBadge.vue";
import { useTime } from "@/composables/useTime";

// The machines, one row each, with each of its products: a machine with Windows and Office is one row, not two. Its last
// word, and how long its activation lasts from it (good until). choosing adds a box to each row, for forgetting
// machines; what is chosen is the model's (v-model:chosen), as IDs. On a phone each row is a block: the name and
// status, then the products, then the dates.
const props = defineProps<{ machines: Machine[]; choosing?: boolean }>();
const chosen = defineModel<number[]>("chosen", { default: () => [] });
const { ago, dateTime, shortDate } = useTime();

// A note is shown under its machine's name as far as its first sentence, as a list has room for.
const firstSentence = (note: string): string => note.split(/(?<=\.)\s/)[0]?.replace(/\.$/, "") ?? "";

const allChosen = computed(() => props.machines.length > 0 && props.machines.every((m) => chosen.value.includes(m.id)));
function chooseAll(on: boolean): void {
  const shown = props.machines.map((m) => m.id);
  chosen.value = on ? [...new Set([...chosen.value, ...shown])] : chosen.value.filter((id) => !shown.includes(id));
}
function choose(id: number, on: boolean): void {
  chosen.value = on ? [...chosen.value, id] : chosen.value.filter((c) => c !== id);
}
</script>

<template>
  <table class="table ac-table ac-stack table-hover align-middle">
    <thead>
      <tr>
        <th v-if="choosing" scope="col" class="ac-cell-hide">
          <input
            class="form-check-input"
            type="checkbox"
            aria-label="Choose every machine shown"
            :checked="allChosen"
            @change="chooseAll(($event.target as HTMLInputElement).checked)"
          />
        </th>
        <th scope="col">Machine</th>
        <th scope="col" class="ac-cell-wide">Products</th>
        <th scope="col">Last seen</th>
        <th scope="col">Good until</th>
        <th scope="col" class="text-end ac-cell-end">Status</th>
      </tr>
    </thead>
    <tbody>
      <tr v-for="m in machines" :key="m.id" :class="{ 'is-chosen': choosing && chosen.includes(m.id) }">
        <td v-if="choosing" class="ac-cell-hide">
          <input
            class="form-check-input"
            type="checkbox"
            :aria-label="`Choose ${m.name}`"
            :checked="chosen.includes(m.id)"
            @change="choose(m.id, ($event.target as HTMLInputElement).checked)"
          />
        </td>
        <td>
          <RouterLink :to="{ name: 'machine', params: { name: m.name } }"
            ><span class="ac-row-name">{{ m.name }}</span></RouterLink
          >
          <span class="ac-row-sub"
            >{{ m.address }}<template v-if="m.note"> · {{ firstSentence(m.note) }}</template></span
          >
        </td>
        <td class="ac-cell-wide">
          <div class="ac-prods">
            <ProductName v-for="p in m.products" :key="p.sku_id" :name="p.name" :family="p.family" />
          </div>
        </td>
        <td class="text-nowrap" data-l="Last seen">
          {{ ago(m.last_seen) }}<span class="ac-row-sub">{{ dateTime(m.last_seen) }}</span>
        </td>
        <td class="text-nowrap" data-l="Good until">
          <span :class="{ 'text-body-secondary': m.state === 'lapsed' }">{{ shortDate(m.good_until) }}</span>
        </td>
        <td class="text-end ac-cell-end"><StatusBadge :status="m.clock_off ? 'clock' : m.state" /></td>
      </tr>
    </tbody>
  </table>
</template>
