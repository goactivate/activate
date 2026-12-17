<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { RouterLink } from "vue-router";

import type { Machine } from "@/api/types";
import BasePager from "@/components/BasePager.vue";
import EmptyState from "@/components/EmptyState.vue";
import PageHead from "@/components/PageHead.vue";
import SearchBox from "@/components/SearchBox.vue";
import SegFilter from "@/components/SegFilter.vue";
import { useLive } from "@/composables/useLive";
import { useLoad } from "@/composables/useLoad";
import { useQueryPage, useQueryParam } from "@/composables/useQueryParam";
import { listMachines, machinesCSV } from "@/features/machines/api";
import ForgetManyModal from "@/features/machines/components/ForgetManyModal.vue";
import MachineTable from "@/features/machines/components/MachineTable.vue";
import { useServerStore } from "@/stores/server";
import { plural } from "@/utils/numbers";

// Every machine that has asked this server for activation, with what it runs and when it last asked. The filter is in
// the address (?show=look&q=sales&sort=name&page=2), so a list can be shared and gone back to as it was. A product's
// "have it" leads here with ?product=, the machines that have that product.
const LIMIT = 15;

const server = useServerStore();
const show = useQueryParam("show");
const q = useQueryParam("q");
const sort = useQueryParam("sort");
const product = useQueryParam("product");
const page = useQueryPage();

const filter = computed(() => ({ show: show.value, q: q.value, sort: sort.value, product: product.value }));
const list = useLoad(() => listMachines(filter.value, LIMIT, (page.value - 1) * LIMIT), { page: true });
void list.load();
watch([filter, page], () => void list.load());
useLive(list.load);

const counts = computed(() => server.status?.counts);
// The product the list is narrowed to, named as its machines name it.
const productName = computed(
  () => list.data.value?.items[0]?.products.find((p) => p.sku_id === product.value)?.name ?? "",
);
const choices = computed(() => [
  { key: "", words: "All", count: counts.value?.machines },
  { key: "office", words: "With Office", count: counts.value?.office },
  { key: "look", words: "Need a look", count: counts.value?.look },
]);
const sub = computed(() =>
  counts.value
    ? `${plural(counts.value.machines, "machine")} · ${plural(counts.value.products, "product")} activated`
    : "",
);

// Choosing machines to forget, on the list of those that need a look. What is chosen is kept across pages of the list,
// and as the machines themselves, so the window can name them.
const looking = computed(() => show.value === "look");
const chosenIds = ref<number[]>([]);
const known = ref(new Map<number, Machine>());
watch(
  () => list.data.value,
  (data) => data?.items.forEach((m) => known.value.set(m.id, m)),
);
watch(looking, () => (chosenIds.value = []));
const chosen = computed(() => chosenIds.value.map((id) => known.value.get(id)).filter((m): m is Machine => !!m));
const forgetting = ref(false);

function forgotten(): void {
  chosenIds.value = [];
  void list.load();
}

const sorts = [
  { key: "", words: "Last seen, newest first" },
  { key: "oldest", words: "Last seen, oldest first" },
  { key: "name", words: "Name" },
  { key: "address", words: "Address" },
];
</script>

<template>
  <PageHead title="Machines" :sub="sub">
    <template #actions>
      <a class="btn btn-outline-secondary d-inline-flex align-items-center gap-2" :href="machinesCSV(filter)" download
        ><i class="bi bi-download" aria-hidden="true"></i>Export CSV</a
      >
    </template>
  </PageHead>

  <div class="ac-filters">
    <SearchBox v-model="q" placeholder="Name, address or machine ID" />
    <SegFilter v-model="show" label="Show" :choices="choices" />
    <div class="ac-filters-end">
      <label class="visually-hidden" for="machines-sort">Sort</label>
      <select id="machines-sort" v-model="sort" class="form-select">
        <option v-for="s in sorts" :key="s.key" :value="s.key">{{ s.words }}</option>
      </select>
    </div>
  </div>

  <div v-if="product" class="d-flex flex-wrap align-items-center gap-2 mb-3 small">
    <span class="text-body-secondary"
      >Only those with <b class="text-body">{{ productName || "one product" }}</b></span
    >
    <button type="button" class="btn btn-sm btn-link p-0" @click="product = ''">Show every machine</button>
  </div>

  <div v-if="list.error.value && !server.lost" class="alert alert-danger" role="alert">{{ list.error.value }}</div>

  <div v-if="list.data.value" class="card">
    <div
      v-if="looking && list.data.value.total"
      class="d-flex flex-wrap align-items-center gap-2 px-3 py-2 border-bottom"
    >
      <span class="small text-body-secondary"
        >{{ plural(list.data.value.total, "machine needs", "machines need") }} a look. Quiet ones still work; lapsed
        ones no longer do.</span
      >
      <span v-if="chosen.length" class="ms-auto small fw-semibold">{{ chosen.length }} chosen</span>
      <button
        type="button"
        class="btn btn-sm btn-outline-danger d-inline-flex align-items-center gap-2"
        :class="{ 'ms-auto': !chosen.length }"
        :disabled="!chosen.length"
        @click="forgetting = true"
      >
        <i class="bi bi-trash3" aria-hidden="true"></i>Forget
        {{ chosen.length ? plural(chosen.length, "machine") : "machines" }}
      </button>
    </div>

    <template v-if="list.data.value.items.length">
      <MachineTable v-model:chosen="chosenIds" :machines="list.data.value.items" :choosing="looking" />
      <BasePager v-model:page="page" :total="list.data.value.total" :limit="LIMIT" />
    </template>
    <EmptyState v-else-if="q" icon="bi-search" :title="`No machine matches “${q}”`">
      Search looks in names, addresses and machine IDs.
      <template #actions>
        <button type="button" class="btn btn-outline-secondary" @click="q = ''">Show all machines</button>
      </template>
    </EmptyState>
    <EmptyState v-else-if="show" icon="bi-check2-circle" title="None here">
      {{ looking ? "Every machine has asked in the last 14 days, and no clock is off." : "No machine has Office yet." }}
    </EmptyState>
    <EmptyState v-else icon="bi-pc-display" title="No machine has asked yet">
      Point a machine at this server, and it shows up here the moment it activates.
      <template #actions>
        <RouterLink :to="{ name: 'connect' }" class="btn btn-primary d-inline-flex align-items-center gap-2"
          ><i class="bi bi-plug" aria-hidden="true"></i>Connect a machine</RouterLink
        >
      </template>
    </EmptyState>
  </div>

  <ForgetManyModal v-model:open="forgetting" :machines="chosen" @forgotten="forgotten" />
</template>
