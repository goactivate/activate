<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { ref } from "vue";
import { RouterLink, useRouter } from "vue-router";

import type { Machine } from "@/api/types";
import BaseCard from "@/components/BaseCard.vue";
import EmptyState from "@/components/EmptyState.vue";
import PageHead from "@/components/PageHead.vue";
import SearchBox from "@/components/SearchBox.vue";
import { listMachines } from "@/features/machines/api";

// An address that names a machine Activate doesn't have: it may have been forgotten, or the link may be wrong. A search
// leads to the list, and the machines with the closest names are offered: those that share the name's first part, the
// letters before its number.
const props = defineProps<{ name: string }>();
const router = useRouter();

const q = ref("");
function search(value: string): void {
  void router.push({ name: "machines", query: value ? { q: value } : {} });
}

const close = ref<Machine[]>([]);
const stem = props.name.replace(/[\d\s_-]+$/, "");
if (stem.length >= 3) {
  listMachines({ show: "", q: stem, sort: "name" }, 3, 0)
    .then((page) => (close.value = page.items.filter((m) => m.name !== props.name)))
    .catch(() => undefined);
}
</script>

<template>
  <PageHead
    :title="`No machine called ${name}`"
    :here="name"
    :crumbs="[{ words: 'Machines', to: { name: 'machines' } }]"
  >
    <template #sub>It may have been forgotten, or the link may be wrong.</template>
  </PageHead>
  <BaseCard>
    <EmptyState icon="bi-search" title="Look for it">
      <template #after>
        <div class="w-100 ac-empty-more">
          <SearchBox :model-value="q" placeholder="Name, address or machine ID" @update:model-value="search" />
        </div>
        <p v-if="close.length" class="small text-body-secondary mt-3 mb-0">
          Close:
          <template v-for="(m, i) in close" :key="m.id"
            ><template v-if="i > 0">, </template
            ><RouterLink :to="{ name: 'machine', params: { name: m.name } }">{{ m.name }}</RouterLink></template
          >
        </p>
      </template>
    </EmptyState>
  </BaseCard>
</template>
