<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed } from "vue";

import { useCopy } from "@/composables/useCopy";

// The button beside a key, an ID or a command that copies it whole, and says Copied for a moment once it has. what says
// what it copies, for a screen reader ("Copy the machine ID").
const props = defineProps<{ text: string; what: string }>();
const { done, copy } = useCopy();
const label = computed(() => (done.value ? "Copied" : `Copy ${props.what}`));
</script>

<template>
  <button
    type="button"
    class="ac-copy"
    :class="{ done }"
    :aria-label="label"
    :title="done ? 'Copied' : 'Copy'"
    @click="copy(text)"
  >
    <i class="bi" :class="done ? 'bi-check2' : 'bi-copy'" aria-hidden="true"></i>
  </button>
</template>
