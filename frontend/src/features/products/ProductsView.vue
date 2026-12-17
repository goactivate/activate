<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { RouterView } from "vue-router";

import EmptyState from "@/components/EmptyState.vue";
import PageHead from "@/components/PageHead.vue";
import SearchBox from "@/components/SearchBox.vue";
import SegFilter from "@/components/SegFilter.vue";
import { useLive } from "@/composables/useLive";
import { useLoad } from "@/composables/useLoad";
import { useQueryParam } from "@/composables/useQueryParam";
import { FAMILIES, listProducts, matches, type CatalogProduct } from "@/features/products/api";
import { provideCatalog } from "@/features/products/catalog";
import ProductTable from "@/features/products/components/ProductTable.vue";
import { useServerStore } from "@/stores/server";
import { plural } from "@/utils/numbers";

// Finding the client key for an edition, and seeing which products the network uses: Windows, Windows Server and
// Office, each grouped by version, newest first. Versions older than Windows 10, Server 2016 and Office 2016 fold away.
// A search looks across every family. The list is built into Activate, and read whole once: searching it is instant.
const server = useServerStore();
const family = useQueryParam("family", "windows");
const q = useQueryParam("q");
const inUse = useQueryParam("in_use");

const list = useLoad(listProducts, { page: true });
void list.load();
useLive(list.load);

const all = computed<CatalogProduct[] | null>(() => list.data.value?.items ?? null);
provideCatalog(all);

const used = (p: CatalogProduct): boolean => inUse.value !== "1" || p.machines > 0;
const found = computed(() => (all.value ?? []).filter((p) => used(p) && (!q.value || matches(p, q.value))));

// While searching, no family is chosen: the list is every family's, and the choices count what was found in each.
// Choosing one leaves the search.
const choices = computed(() =>
  FAMILIES.map((f) => ({ key: f.key, words: f.words, count: found.value.filter((p) => p.family === f.key).length })),
);
const shownFamily = computed({
  get: () => (q.value ? "" : family.value),
  set: (value: string) => {
    if (q.value) {
      q.value = "";
    }
    family.value = value;
  },
});

const ofFamily = computed(() => found.value.filter((p) => p.family === family.value));
const current = computed(() => ofFamily.value.filter((p) => p.current));
const older = computed(() => ofFamily.value.filter((p) => !p.current));
const olderShown = ref(false);
watch(family, () => (olderShown.value = false));
const shown = computed(() => (q.value ? found.value : olderShown.value ? ofFamily.value : current.value));
// How far back the older versions go, as the toggle says it: the group of the oldest, without the letter and the
// editions a server group is split by ("Windows Server 2008 A (Web and HPC)" is Windows Server 2008).
const backTo = computed(() => older.value.at(-1)?.group.replace(/ [A-C] \(.*\)$/, "") ?? "");

const sub = computed(() =>
  all.value ? `${all.value.length} Windows and Office products Activate activates, with their public client keys` : "",
);
</script>

<template>
  <PageHead title="Products" :sub="sub" />

  <div class="ac-filters">
    <SearchBox v-model="q" placeholder="Product or key" />
    <SegFilter v-model="shownFamily" label="Family" :choices="choices" />
    <div class="ac-filters-end">
      <div class="form-check form-switch m-0">
        <input
          id="in-use"
          class="form-check-input"
          type="checkbox"
          role="switch"
          :checked="inUse === '1'"
          @change="inUse = ($event.target as HTMLInputElement).checked ? '1' : ''"
        />
        <label class="form-check-label small" for="in-use">In use here</label>
      </div>
    </div>
  </div>

  <div v-if="list.error.value && !server.lost" class="alert alert-danger" role="alert">{{ list.error.value }}</div>

  <div v-if="all" class="card">
    <template v-if="shown.length">
      <ProductTable :products="shown" :flat="!!q" />
      <div v-if="q" class="ac-table-foot">
        <span>{{ plural(found.length, "product") }} named “{{ q }}”</span>
      </div>
      <div v-else-if="older.length" class="ac-table-foot">
        <button
          type="button"
          class="btn btn-sm btn-link px-0 d-inline-flex align-items-center gap-1"
          :aria-expanded="olderShown"
          @click="olderShown = !olderShown"
        >
          <i class="bi" :class="olderShown ? 'bi-chevron-up' : 'bi-chevron-down'" aria-hidden="true"></i>
          {{ olderShown ? "Fewer versions" : "Older versions" }}
          <span v-if="!olderShown" class="text-body-secondary">({{ older.length }}, back to {{ backTo }})</span>
        </button>
      </div>
    </template>
    <EmptyState v-else-if="q" icon="bi-search" :title="`No product matches “${q}”`">
      Search looks in names, groups and keys.
    </EmptyState>
    <EmptyState v-else icon="bi-key" title="None in use here">
      No machine here has activated one of these yet.
      <template #actions>
        <button type="button" class="btn btn-outline-secondary" @click="inUse = ''">Show them all</button>
      </template>
    </EmptyState>
  </div>

  <RouterView />
</template>
