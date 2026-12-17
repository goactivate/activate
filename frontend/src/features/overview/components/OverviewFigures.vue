<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed } from "vue";
import { RouterLink } from "vue-router";

import type { Counts, RequestCounts } from "@/api/types";
import { useTime } from "@/composables/useTime";
import { num, plural } from "@/utils/numbers";

// Four figures that matter, said large: the machines active, the requests today, the machines new this week, and those
// gone quiet or lapsed, each with a line that says what it is made of or where it leads.
const props = defineProps<{
  counts: Counts;
  requests: RequestCounts;
  newest: { name: string; first_seen: string } | null;
}>();
const { ago } = useTime();

const lookingAt = computed(() => props.counts.quiet + props.counts.lapsed);
</script>

<template>
  <div class="ac-figures">
    <div class="ac-figure">
      <span class="ac-fig-n">{{ num(counts.active) }}</span>
      <span class="ac-fig-l">{{ counts.active === 1 ? "machine" : "machines" }} active</span>
      <span class="ac-fig-d text-body-secondary">seen in the last 14 days</span>
    </div>
    <div class="ac-figure">
      <span class="ac-fig-n">{{ num(requests.today) }}</span>
      <span class="ac-fig-l">{{ requests.today === 1 ? "request" : "requests" }} today</span>
      <span class="ac-fig-d text-body-secondary"
        >{{ num(requests.today_windows) }} Windows, {{ num(requests.today_office) }} Office</span
      >
    </div>
    <div class="ac-figure">
      <span class="ac-fig-n">{{ num(counts.new_week) }}</span>
      <span class="ac-fig-l">new this week</span>
      <span v-if="newest && counts.new_week" class="ac-fig-d"
        ><RouterLink :to="{ name: 'machine', params: { name: newest.name } }">{{ newest.name }}</RouterLink
        >{{ " " }}<span class="text-body-secondary">{{ ago(newest.first_seen) }}</span></span
      >
      <span v-else class="ac-fig-d text-body-secondary">none in the last 7 days</span>
    </div>
    <div class="ac-figure">
      <span class="ac-fig-n">{{ num(lookingAt) }}</span>
      <span class="ac-fig-l">quiet or lapsed</span>
      <span v-if="lookingAt" class="ac-fig-d"
        ><RouterLink :to="{ name: 'machines', query: { show: 'look' } }"
          >{{ num(counts.quiet) }} quiet, {{ plural(counts.lapsed, "lapsed", "lapsed") }}</RouterLink
        ></span
      >
      <span v-else class="ac-fig-d text-body-secondary">every machine is renewing</span>
    </div>
  </div>
</template>
