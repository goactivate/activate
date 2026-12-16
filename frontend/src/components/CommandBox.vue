<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed } from "vue";

import CopyButton from "@/components/CopyButton.vue";

// A command to run on a machine, and only that: what a person reads about it goes outside, so the copy button never
// takes advice along with the command. A part written {like this} is a value Activate filled in from what it knows (its
// address, a key), drawn in the accent so it can be checked at a glance; it is copied without its braces.
const props = defineProps<{ lines: string[]; label?: string; icon?: string }>();

const parts = computed(() =>
  props.lines.map((line) =>
    line.split(/(\{[^}]+\})/).map((text) => ({ text: text.replace(/^\{|\}$/g, ""), arg: /^\{[^}]+\}$/.test(text) })),
  ),
);
const text = computed(() => props.lines.map((line) => line.replace(/\{([^}]+)\}/g, "$1")).join("\n"));
</script>

<template>
  <p v-if="label" class="ac-cmd-label">
    <i v-if="icon" class="bi" :class="icon" aria-hidden="true"></i>
    {{ label }}
  </p>
  <div class="ac-cmd">
    <pre><template v-for="(line, l) in parts" :key="l"><template v-if="l > 0">{{ "\n" }}</template><template v-for="(part, p) in line" :key="p"><span v-if="part.arg" class="ac-cmd-arg">{{ part.text }}</span><template v-else>{{ part.text }}</template></template></template></pre>
    <CopyButton :text="text" :what="lines.length > 1 ? 'the commands' : 'the command'" />
  </div>
</template>
