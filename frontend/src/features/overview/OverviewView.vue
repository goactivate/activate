<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed, ref } from "vue";

import BaseCard from "@/components/BaseCard.vue";
import PageHead from "@/components/PageHead.vue";
import { useLive } from "@/composables/useLive";
import { useLoad } from "@/composables/useLoad";
import { useTime } from "@/composables/useTime";
import { getOverview } from "@/features/overview/api";
import DailyChart from "@/features/overview/components/DailyChart.vue";
import ListenBand from "@/features/overview/components/ListenBand.vue";
import OverviewFigures from "@/features/overview/components/OverviewFigures.vue";
import SelfTestModal from "@/features/overview/components/SelfTestModal.vue";
import { useServerStore } from "@/stores/server";

// Seeing at a glance that the server is answering, and how busy it is.
const server = useServerStore();
const { longDay, today } = useTime();
const overview = useLoad(getOverview, { page: true });
void overview.load();
useLive(overview.load);

const testing = ref(false);
const status = computed(() => server.status);
const down = computed(() => status.value !== null && !status.value.answering);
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

  <template v-if="overview.data.value">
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
  </template>

  <SelfTestModal v-model:open="testing" />
</template>
