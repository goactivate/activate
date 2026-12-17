<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed } from "vue";
import { RouterLink, type RouteLocationRaw } from "vue-router";

import type { Counts } from "@/api/types";
import { useTime } from "@/composables/useTime";
import type { Overview } from "@/features/overview/api";
import { num, plural } from "@/utils/numbers";
import { skew } from "@/utils/time";

// What needs a look, one line each, its tone in an icon and its words: a machine whose clock is too far off, the
// machines gone quiet and those lapsed, and anything that knocked on the KMS port without speaking KMS. Each leads to
// where it can be seen whole.
const props = defineProps<{ counts: Counts; clockOff: Overview["clock_off"]; knocks: Overview["knocks"] }>();
const { shortDate } = useTime();

interface Item {
  key: string;
  tone: "" | "muted" | "danger";
  icon: string;
  title: string;
  text: string;
  code?: string;
  to: RouteLocationRaw;
  link: string;
}

const items = computed<Item[]>(() => {
  const out: Item[] = [];
  for (const m of props.clockOff) {
    out.push({
      key: `clock-${m.name}`,
      tone: "",
      icon: "bi-clock",
      title: `${m.name}'s clock is ${skew(m.clock_skew)}`,
      text: "Activate answered it anyway, but Microsoft's own KMS hosts refuse a clock more than 4 hours off. Set it right with",
      code: "w32tm /resync",
      to: { name: "machine", params: { name: m.name } },
      link: "Open it",
    });
  }
  if (props.counts.quiet) {
    out.push({
      key: "quiet",
      tone: "",
      icon: "bi-moon",
      title: `${plural(props.counts.quiet, "machine has", "machines have")} gone quiet`,
      text: "No word for over 14 days. Each keeps working until 180 days pass.",
      to: { name: "machines", query: { show: "look" } },
      link: "See them",
    });
  }
  if (props.counts.lapsed) {
    out.push({
      key: "lapsed",
      tone: "muted",
      icon: "bi-hourglass-bottom",
      title: `${plural(props.counts.lapsed, "machine has", "machines have")} lapsed`,
      text: "No word for 180 days, so their activation has run out.",
      to: { name: "machines", query: { show: "look" } },
      link: "See them",
    });
  }
  for (const k of props.knocks) {
    const when =
      shortDate(k.first) === shortDate(k.last)
        ? `On ${shortDate(k.last)}.`
        : `Between ${shortDate(k.first)} and ${shortDate(k.last)}.`;
    out.push({
      key: `knock-${k.address}`,
      tone: "danger",
      icon: "bi-shield-exclamation",
      title: `${k.address} knocked ${k.times === 1 ? "once" : `${num(k.times)} times`}, not speaking KMS`,
      text: `${when} Most likely a network scanner, or a browser pointed at the port. Nothing was answered.`,
      to: { name: "activity", query: { show: "problems", q: k.address } },
      link: "See them",
    });
  }
  return out;
});
</script>

<template>
  <ul v-if="items.length" class="ac-attn">
    <li v-for="item in items" :key="item.key">
      <span class="ac-attn-ic" :class="item.tone"><i class="bi" :class="item.icon" aria-hidden="true"></i></span>
      <div class="min-w-0">
        <b>{{ item.title }}</b>
        <p>
          {{ item.text }}
          <template v-if="item.code"
            ><code class="ac-mono">{{ item.code }}</code
            >.{{ " " }}</template
          >
          <RouterLink :to="item.to">{{ item.link }}</RouterLink>
        </p>
      </div>
    </li>
  </ul>
  <p v-else class="d-flex gap-2 align-items-start mb-0 text-body-secondary">
    <i class="bi bi-check-circle text-success mt-1" aria-hidden="true"></i>
    <span>Nothing needs a look. Every machine has asked in the last 14 days, and no clock is too far off.</span>
  </p>
</template>
