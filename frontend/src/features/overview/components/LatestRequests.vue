<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { RouterLink } from "vue-router";

import type { Request } from "@/api/types";
import ProductName from "@/components/ProductName.vue";
import StatusBadge from "@/components/StatusBadge.vue";
import { useTime } from "@/composables/useTime";

// The newest requests, with who asked, for what, and what came of it. A time today is the time alone.
defineProps<{ requests: Request[] }>();
const { day, today, time, dateTime } = useTime();
</script>

<template>
  <table class="table ac-table ac-stack table-hover align-middle">
    <thead>
      <tr>
        <th scope="col">Time</th>
        <th scope="col">Machine</th>
        <th scope="col">Product</th>
        <th scope="col" class="text-end">Result</th>
      </tr>
    </thead>
    <tbody>
      <tr v-for="r in requests" :key="r.id">
        <td class="text-nowrap ac-cell-late">
          <span class="text-body-secondary">{{ day(r.at) === today ? time(r.at) : dateTime(r.at) }}</span>
        </td>
        <td>
          <RouterLink v-if="r.has_machine" :to="{ name: 'machine', params: { name: r.machine_name } }"
            ><span class="ac-row-name">{{ r.machine_name }}</span></RouterLink
          >
          <span v-else class="ac-row-name">{{ r.machine_name }}</span>
        </td>
        <td class="ac-cell-wide">
          <ProductName v-if="r.product" :name="r.product.name" :family="r.product.family" />
        </td>
        <td class="text-end ac-cell-end"><StatusBadge :status="r.result" /></td>
      </tr>
    </tbody>
  </table>
</template>
