<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed, ref } from "vue";
import { RouterLink } from "vue-router";

import BaseCard from "@/components/BaseCard.vue";
import CommandBox from "@/components/CommandBox.vue";
import EmptyState from "@/components/EmptyState.vue";
import PageHead from "@/components/PageHead.vue";
import { useLive } from "@/composables/useLive";
import { useLoad } from "@/composables/useLoad";
import { useReach } from "@/composables/useReach";
import { useTime } from "@/composables/useTime";
import { getOverview } from "@/features/overview/api";
import DailyChart from "@/features/overview/components/DailyChart.vue";
import InUseList from "@/features/overview/components/InUseList.vue";
import LatestRequests from "@/features/overview/components/LatestRequests.vue";
import ListenBand from "@/features/overview/components/ListenBand.vue";
import NeedsALook from "@/features/overview/components/NeedsALook.vue";
import OverviewFigures from "@/features/overview/components/OverviewFigures.vue";
import SelfTestModal from "@/features/overview/components/SelfTestModal.vue";
import { useServerStore } from "@/stores/server";

// Seeing at a glance that the server is answering, how busy it is, and what needs a look. Before any machine has asked,
// it says how to connect one instead.
const server = useServerStore();
const { longDay, today } = useTime();
const { script } = useReach();
const overview = useLoad(getOverview, { page: true });
void overview.load();
useLive(overview.load);

const testing = ref(false);
const status = computed(() => server.status);
const down = computed(() => status.value !== null && !status.value.answering);
const first = computed(() => {
  const o = overview.data.value;
  return o !== null && o.counts.machines === 0 && o.requests.all === 0;
});
</script>

<template>
  <PageHead title="Overview" :sub="longDay" />

  <div v-if="down && status" class="alert alert-danger d-flex gap-3 align-items-start" role="alert">
    <i class="bi bi-x-octagon-fill flex-none mt-1" aria-hidden="true"></i>
    <div v-if="status.port_taken">
      <b>Activate can't answer machines: port {{ status.port }} is taken.</b> Another program is listening on
      <code>{{ status.listen }}</code>. It is most likely another KMS server, still running. Stop it, and Activate
      starts answering on its own within a minute. Machines keep their activation meanwhile.
    </div>
    <div v-else>
      <b>Activate can't answer machines.</b> {{ status.problem }} It tries again every 30 seconds on its own. Machines
      keep their activation meanwhile.
    </div>
  </div>
  <div v-if="overview.error.value && !server.lost" class="alert alert-danger" role="alert">
    {{ overview.error.value }}
  </div>

  <template v-if="overview.data.value && first">
    <BaseCard><ListenBand first @test="testing = true" /></BaseCard>
    <div class="card mt-3">
      <EmptyState icon="bi-plug" title="No machine has asked yet">
        Point a machine at this server, and it shows up here the moment it activates.
        <template #actions>
          <RouterLink :to="{ name: 'connect' }" class="btn btn-primary d-inline-flex align-items-center gap-2"
            ><i class="bi bi-plug" aria-hidden="true"></i>Connect a machine</RouterLink
          >
        </template>
        <template #after>
          <div class="w-100 mt-4 text-start ac-empty-more">
            <CommandBox
              :lines="[`irm ${script} | iex`]"
              icon="bi-terminal"
              label="On a Windows machine, in PowerShell as administrator"
            />
          </div>
        </template>
      </EmptyState>
    </div>
  </template>

  <template v-else-if="overview.data.value">
    <BaseCard>
      <ListenBand @test="testing = true" />
      <hr class="my-3" />
      <OverviewFigures
        :counts="overview.data.value.counts"
        :requests="overview.data.value.requests"
        :newest="overview.data.value.newest"
      />
      <hr class="my-3" />
      <h2 class="h6 fw-semibold mb-1">Requests a day</h2>
      <p class="small text-body-secondary mb-2">The last 30 days</p>
      <DailyChart :days="overview.data.value.days" :today="today" />
    </BaseCard>
    <div class="row g-3 mt-0">
      <div class="col-lg-5">
        <BaseCard head="Needs a look" class="h-100">
          <NeedsALook
            :counts="overview.data.value.counts"
            :clock-off="overview.data.value.clock_off"
            :knocks="overview.data.value.knocks"
          />
        </BaseCard>
      </div>
      <div class="col-lg-7">
        <BaseCard head="Latest requests" flush class="h-100">
          <template #tools><RouterLink :to="{ name: 'activity' }">All activity</RouterLink></template>
          <LatestRequests v-if="overview.data.value.latest.length" :requests="overview.data.value.latest" />
          <p v-else class="card-body text-body-secondary mb-0">No KMS request yet.</p>
        </BaseCard>
      </div>
    </div>
    <div v-if="overview.data.value.in_use.length" class="mt-3">
      <BaseCard head="Products in use">
        <template #tools>
          <span class="small text-body-secondary">machines with each</span>
          <RouterLink :to="{ name: 'products' }">All products</RouterLink>
        </template>
        <InUseList :products="overview.data.value.in_use" />
      </BaseCard>
    </div>
  </template>

  <SelfTestModal v-model:open="testing" />
</template>
