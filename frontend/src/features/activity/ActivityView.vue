<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed, watch } from "vue";
import { RouterView } from "vue-router";

import BasePager from "@/components/BasePager.vue";
import EmptyState from "@/components/EmptyState.vue";
import PageHead from "@/components/PageHead.vue";
import SearchBox from "@/components/SearchBox.vue";
import SegFilter from "@/components/SegFilter.vue";
import { useLive } from "@/composables/useLive";
import { useLoad } from "@/composables/useLoad";
import { useQueryPage, useQueryParam } from "@/composables/useQueryParam";
import { useTime } from "@/composables/useTime";
import { getRequestCounts, listRequests, requestsCSV } from "@/features/activity/api";
import RequestTable from "@/features/activity/components/RequestTable.vue";
import { useServerStore } from "@/stores/server";
import { plural } from "@/utils/numbers";
import { daysBetween } from "@/utils/time";

// Every request the server has had: who asked, for what, and what it was told. The place to look when a machine says
// it can't activate. Newest first, and live: a new request appears at the top as it arrives. A request opens beside
// the list, at an address of its own (/activity/:id).
const LIMIT = 15;

const server = useServerStore();
const { day, today } = useTime();
const show = useQueryParam("show");
const q = useQueryParam("q");
const page = useQueryPage();

const filter = computed(() => ({ show: show.value, q: q.value }));
const list = useLoad(() => listRequests(filter.value, LIMIT, (page.value - 1) * LIMIT), { page: true });
const counts = useLoad(getRequestCounts);
void list.load();
void counts.load();
watch([filter, page], () => void list.load());
useLive(() => Promise.all([list.load(), counts.load()]));

const choices = computed(() => [
  { key: "", words: "All", count: counts.data.value?.all },
  { key: "windows", words: "Windows", count: counts.data.value?.windows },
  { key: "office", words: "Office", count: counts.data.value?.office },
  { key: "problems", words: "Problems", count: counts.data.value?.problems },
]);

const sub = computed(() => {
  const c = counts.data.value;
  if (!c) {
    return "";
  }
  const kept = `kept for ${plural(c.keep_days, "day")}`;
  if (!c.oldest || c.all === 0) {
    return `No requests yet · ${kept}`;
  }
  const days = Math.max(1, daysBetween(day(c.oldest), today.value) + 1);
  const since = days === 1 ? "today" : `in the last ${days} days`;
  return `${plural(c.all, "request")} ${since} · ${kept}`;
});
</script>

<template>
  <PageHead title="Activity" :sub="sub">
    <template #actions>
      <a class="btn btn-outline-secondary d-inline-flex align-items-center gap-2" :href="requestsCSV(filter)" download
        ><i class="bi bi-download" aria-hidden="true"></i>Export CSV</a
      >
    </template>
  </PageHead>

  <div class="ac-filters">
    <SearchBox v-model="q" placeholder="Machine, product or address" />
    <SegFilter v-model="show" label="Show" :choices="choices" />
    <div class="ac-filters-end">
      <span v-if="server.lost" class="ac-pill" title="New requests appear again once Activate is back"
        ><span class="ac-dot warn" aria-hidden="true"></span>Not live</span
      >
      <span v-else class="ac-pill" title="New requests appear as they arrive"
        ><span class="ac-dot ok" aria-hidden="true"></span>Live</span
      >
    </div>
  </div>

  <div v-if="list.error.value && !server.lost" class="alert alert-danger" role="alert">{{ list.error.value }}</div>

  <div v-if="list.data.value" class="card">
    <template v-if="list.data.value.items.length">
      <RequestTable :requests="list.data.value.items" />
      <BasePager v-model:page="page" :total="list.data.value.total" :limit="LIMIT" />
    </template>
    <EmptyState v-else-if="q" icon="bi-search" :title="`No request matches “${q}”`">
      Search looks in machines' names, products and addresses.
      <template #actions>
        <button type="button" class="btn btn-outline-secondary" @click="q = ''">Show every request</button>
      </template>
    </EmptyState>
    <EmptyState v-else-if="show === 'problems'" icon="bi-check2-circle" title="No problems">
      No clock too far off, and nothing on the port that wasn't KMS.
    </EmptyState>
    <EmptyState v-else icon="bi-activity" title="No requests yet">
      Requests show up here, newest first, the moment they arrive.
    </EmptyState>
  </div>

  <RouterView />
</template>
