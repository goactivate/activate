<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed } from "vue";

// A status in a word, always, with its tone in Bootstrap's subtle badge: a machine's state (Active, Quiet, Lapsed), a
// clock too far off, or what came of a request. The word is what says it; the colour only agrees.
const props = defineProps<{ status: string }>();

const STATUS: Record<string, [string, string]> = {
  active: ["success", "Active"],
  quiet: ["warning", "Quiet"],
  lapsed: ["secondary", "Lapsed"],
  activated: ["success", "Activated"],
  renewed: ["success", "Renewed"],
  clock: ["warning", "Clock off"],
  notkms: ["danger", "Not KMS"],
};

const shown = computed(() => STATUS[props.status] ?? ["secondary", props.status]);
</script>

<template>
  <span
    class="badge rounded-pill"
    :class="`bg-${shown[0]}-subtle text-${shown[0]}-emphasis border border-${shown[0]}-subtle`"
    >{{ shown[1] }}</span
  >
</template>
