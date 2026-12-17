<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { RouterLink, useRoute } from "vue-router";

import type { Request } from "@/api/types";
import ProductName from "@/components/ProductName.vue";
import StatusBadge from "@/components/StatusBadge.vue";
import { useTime } from "@/composables/useTime";

// Every request, the newest first: when, who asked, for what, in which version of the protocol, and what came of it,
// which opens the request beside the list. Something on the port that was not a KMS request has an address and no
// machine.
defineProps<{ requests: Request[] }>();
const route = useRoute();
const { dateTime } = useTime();
</script>

<template>
  <table class="table ac-table ac-stack table-hover align-middle">
    <thead>
      <tr>
        <th scope="col">Time</th>
        <th scope="col">Machine</th>
        <th scope="col" class="ac-cell-wide">Product</th>
        <th scope="col" class="ac-cell-hide ac-cell-lg">Protocol</th>
        <th scope="col" class="text-end ac-cell-end">Result</th>
      </tr>
    </thead>
    <tbody>
      <tr v-for="r in requests" :key="r.id" :class="{ 'is-chosen': String(route.params.id) === String(r.id) }">
        <td class="text-nowrap ac-cell-late">
          <span class="text-body-secondary">{{ dateTime(r.at) }}</span>
        </td>
        <td>
          <template v-if="r.machine_name">
            <RouterLink v-if="r.has_machine" :to="{ name: 'machine', params: { name: r.machine_name } }"
              ><span class="ac-row-name">{{ r.machine_name }}</span></RouterLink
            >
            <span v-else class="ac-row-name">{{ r.machine_name }}</span>
            <span class="ac-row-sub">{{ r.address }}</span>
          </template>
          <template v-else>
            <span class="ac-row-name">{{ r.address }}</span><span class="ac-row-sub">no machine name</span>
          </template>
        </td>
        <td class="ac-cell-wide">
          <ProductName v-if="r.product" :name="r.product.name" :family="r.product.family" />
          <span v-else class="text-body-secondary">Not a KMS request</span>
        </td>
        <td class="ac-cell-hide ac-cell-lg">{{ r.protocol || "—" }}</td>
        <td class="text-end ac-cell-end">
          <RouterLink :to="{ name: 'request', params: { id: r.id }, query: route.query }" class="text-decoration-none"
            ><StatusBadge :status="r.result" /><span class="visually-hidden">: open the request</span></RouterLink
          >
        </td>
      </tr>
    </tbody>
  </table>
</template>
