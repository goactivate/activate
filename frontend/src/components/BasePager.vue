<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed } from "vue";

import { num } from "@/utils/numbers";

// The foot of a list too long for one page: which of its rows are shown, of how many, and the pages, as the drawings
// number them: the first five (or those around the one open), then the last. page counts from 1 (v-model:page); a page
// holds limit rows. A list on one page says how many it has, and no more.
const page = defineModel<number>("page", { required: true });
const props = defineProps<{ total: number; limit: number }>();

const pages = computed(() => Math.max(1, Math.ceil(props.total / props.limit)));
const first = computed(() => (props.total === 0 ? 0 : (page.value - 1) * props.limit + 1));
const last = computed(() => Math.min(page.value * props.limit, props.total));
const shown = computed(() => (pages.value === 1 ? num(props.total) : `${num(first.value)}–${num(last.value)}`));

// The pages to number: five in a row, from the one open or before it, and the last after a gap when it is not among
// them.
const numbered = computed(() => {
  const count = Math.min(5, pages.value);
  const start = Math.max(1, Math.min(page.value - 2, pages.value - count + 1));
  return Array.from({ length: count }, (_, i) => start + i);
});
const gap = computed(() => (numbered.value.at(-1) ?? 1) < pages.value);

function go(to: number): void {
  page.value = Math.min(Math.max(1, to), pages.value);
}
</script>

<template>
  <div class="ac-table-foot">
    <span>Showing {{ shown }} of {{ num(total) }}</span>
    <nav v-if="pages > 1" aria-label="Pages">
      <ul class="pagination pagination-sm">
        <li class="page-item" :class="{ disabled: page === 1 }">
          <button type="button" class="page-link" :disabled="page === 1" aria-label="Previous" @click="go(page - 1)">
            <i class="bi bi-chevron-left" aria-hidden="true"></i>
          </button>
        </li>
        <li v-for="n in numbered" :key="n" class="page-item" :class="{ active: n === page }">
          <button type="button" class="page-link" :aria-current="n === page ? 'page' : undefined" @click="go(n)">
            {{ num(n) }}
          </button>
        </li>
        <template v-if="gap">
          <li class="page-item disabled"><span class="page-link">…</span></li>
          <li class="page-item">
            <button type="button" class="page-link" @click="go(pages)">{{ num(pages) }}</button>
          </li>
        </template>
        <li class="page-item" :class="{ disabled: page === pages }">
          <button type="button" class="page-link" :disabled="page === pages" aria-label="Next" @click="go(page + 1)">
            <i class="bi bi-chevron-right" aria-hidden="true"></i>
          </button>
        </li>
      </ul>
    </nav>
  </div>
</template>
