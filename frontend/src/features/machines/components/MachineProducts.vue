<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { RouterLink } from "vue-router";

import type { MachineProduct } from "@/api/types";
import ProductName from "@/components/ProductName.vue";
import StatusBadge from "@/components/StatusBadge.vue";
import { useTime } from "@/composables/useTime";
import { num } from "@/utils/numbers";

// Each product a machine has activated: when it last renewed, how long its activation lasts from then, how often it
// has asked, the protocol it speaks, what it reported of its own licence, and the host ePID it was given.
defineProps<{ products: MachineProduct[] }>();
const { date, dateTime, shortDate } = useTime();
</script>

<template>
  <div class="ac-product-list">
    <div v-for="p in products" :key="p.sku_id" class="ac-product">
      <div class="d-flex flex-wrap align-items-center gap-2 mb-2">
        <h3 class="h6 m-0">
          <RouterLink v-if="p.known" :to="{ name: 'product', params: { sku: p.sku_id } }"
            ><ProductName :name="p.name" :family="p.family"
          /></RouterLink>
          <ProductName v-else :name="p.name" :family="p.family" />
        </h3>
        <StatusBadge :status="p.requests === 1 ? 'activated' : 'renewed'" />
      </div>
      <dl class="ac-facts">
        <div>
          <dt>{{ p.requests === 1 ? "Activated" : "Last renewed" }}</dt>
          <dd>{{ dateTime(p.last_seen) }}</dd>
        </div>
        <div>
          <dt>Good until</dt>
          <dd>{{ date(p.good_until) }}</dd>
        </div>
        <div>
          <dt>Requests</dt>
          <dd>{{ num(p.requests) }} since {{ shortDate(p.first_seen) }}</dd>
        </div>
        <div>
          <dt>Protocol</dt>
          <dd>{{ p.protocol }}</dd>
        </div>
        <div>
          <dt>It reported</dt>
          <dd>{{ p.licence }}</dd>
        </div>
        <div>
          <dt>Host ePID given</dt>
          <dd>
            <code class="ac-mono">{{ p.epid }}</code>
          </dd>
        </div>
      </dl>
    </div>
  </div>
</template>
