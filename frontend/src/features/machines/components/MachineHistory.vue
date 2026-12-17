<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import type { Request } from "@/api/types";
import ProductName from "@/components/ProductName.vue";
import StatusBadge from "@/components/StatusBadge.vue";
import { useTime } from "@/composables/useTime";

// A machine's requests, the newest first: when, for what, in which version of the protocol, what came of it, and for
// one whose clock was off, what its clock said.
defineProps<{ requests: Request[] }>();
const { dateTime, time } = useTime();
</script>

<template>
  <ul class="ac-history">
    <li v-for="r in requests" :key="r.id">
      <time :datetime="r.at">{{ dateTime(r.at) }}</time>
      <span class="min-w-0"
        ><ProductName v-if="r.product" :name="r.product.name" :family="r.product.family" />
        <span class="text-body-secondary"
          >{{ " " }}· {{ r.protocol
          }}<template v-if="r.result === 'clock' && r.client_time">
            · its clock said {{ time(r.client_time) }}</template
          ></span
        ></span
      >
      <StatusBadge :status="r.result" />
    </li>
  </ul>
</template>
