<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";

import { isRefusal } from "@/api/http";
import BasePanel from "@/components/BasePanel.vue";
import ProductName from "@/components/ProductName.vue";
import StatusBadge from "@/components/StatusBadge.vue";
import { useLoad } from "@/composables/useLoad";
import { usePageTitle } from "@/composables/usePageTitle";
import { useTime } from "@/composables/useTime";
import { getRequest } from "@/features/activity/api";
import { clientCount, elapsed, minutes } from "@/utils/intervals";
import { skew } from "@/utils/time";

// One request, opened beside the activity: what the machine asked (the product, its licence, the clients it needs, its
// clock) and what Activate answered (the ePID, the count, the intervals, the hardware ID). Closing it goes back to the
// list as it was.
const route = useRoute();
const router = useRouter();
const { dateTime, time } = useTime();

const id = computed(() => Number(route.params.id));
const request = useLoad(() => getRequest(id.value));
void request.load();
watch(id, () => void request.load());

const open = ref(true);
const r = computed(() => request.data.value);
const missing = computed(() => isRefusal(request.failure.value, "not_found"));

const title = computed(() => {
  const x = r.value;
  if (!x) {
    return missing.value ? "No such request" : "";
  }
  if (x.result === "notkms") {
    return `${x.address} knocked, not speaking KMS`;
  }
  if (x.result === "activated") {
    return `${x.machine_name} asked to activate`;
  }
  if (x.result === "renewed") {
    return `${x.machine_name} asked to renew`;
  }
  return `${x.machine_name} asked, its clock off`;
});
usePageTitle(title);

const clock = computed(() => {
  const x = r.value;
  if (!x?.client_time) {
    return "";
  }
  return x.result === "clock" ? `${time(x.client_time)}, ${skew(x.clock_skew)}` : `${time(x.client_time)}, in step`;
});

function closed(): void {
  void router.push({ name: "activity", query: route.query });
}
</script>

<template>
  <BasePanel v-model:open="open" :kicker="r ? dateTime(r.at) : ''" @closed="closed">
    <template #title>{{ title }}</template>
    <p v-if="missing" class="text-body-secondary">
      It may have been deleted with its machine, or once it was older than requests are kept.
    </p>
    <div v-else-if="request.error.value" class="alert alert-danger" role="alert">{{ request.error.value }}</div>
    <template v-else-if="r && r.result === 'notkms'">
      <p>
        Something at <code class="ac-mono">{{ r.address }}</code> reached the KMS port and didn't speak KMS: a network
        scanner, a browser pointed at the port, or a stray connection. Nothing was answered.
      </p>
    </template>
    <template v-else-if="r">
      <h3 class="h6 mt-2">What it asked</h3>
      <dl class="ac-rows">
        <div>
          <dt>Product</dt>
          <dd><ProductName v-if="r.product" :name="r.product.name" :family="r.product.family" /></dd>
        </div>
        <div>
          <dt>SKU ID</dt>
          <dd>
            <code class="ac-mono">{{ r.product?.sku_id }}</code>
          </dd>
        </div>
        <div>
          <dt>Application</dt>
          <dd>{{ r.application }}</dd>
        </div>
        <div>
          <dt>Machine ID</dt>
          <dd>
            <code class="ac-mono">{{ r.cmid }}</code>
          </dd>
        </div>
        <div>
          <dt>Address</dt>
          <dd>
            <code class="ac-mono">{{ r.address }}</code>
          </dd>
        </div>
        <div>
          <dt>Its licence</dt>
          <dd>{{ r.licence }}</dd>
        </div>
        <div>
          <dt>Clients it needs</dt>
          <dd>{{ r.clients_needed }}</dd>
        </div>
        <div v-if="clock">
          <dt>Its clock</dt>
          <dd>{{ clock }}</dd>
        </div>
      </dl>
      <h3 class="h6 mt-4">What Activate answered</h3>
      <dl class="ac-rows">
        <div>
          <dt>Result</dt>
          <dd><StatusBadge :status="r.result" /></dd>
        </div>
        <div>
          <dt>Host ePID</dt>
          <dd>
            <code class="ac-mono">{{ r.epid }}</code>
          </dd>
        </div>
        <div>
          <dt>Client count</dt>
          <dd>{{ clientCount(r.client_count, r.clients_needed) }}</dd>
        </div>
        <div>
          <dt>Renew every</dt>
          <dd>{{ minutes(r.renewal_interval) }}</dd>
        </div>
        <div>
          <dt>Retry every</dt>
          <dd>{{ minutes(r.activation_interval) }}, if not activated</dd>
        </div>
        <div v-if="r.hwid">
          <dt>HWID</dt>
          <dd>
            <code class="ac-mono">{{ r.hwid }}</code>
          </dd>
        </div>
        <div>
          <dt>Protocol</dt>
          <dd>{{ r.protocol }}, answered in {{ elapsed(r.elapsed_us) }}</dd>
        </div>
      </dl>
      <p v-if="r.has_machine" class="mt-4 mb-0">
        <RouterLink :to="{ name: 'machine', params: { name: r.machine_name } }">Open {{ r.machine_name }}</RouterLink>
      </p>
    </template>
  </BasePanel>
</template>
