<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { RouterView } from "vue-router";

import PageHead from "@/components/PageHead.vue";
import PageTabs from "@/components/PageTabs.vue";
import { useReach } from "@/composables/useReach";

// Getting a machine activated by Activate, and working out why one won't: one command, the commands by hand for
// Windows and for Office, the DNS record that does it for every machine, and what the errors mean. Every command has
// Activate's address in it, as Settings › Server sets it.
const { address } = useReach();
const tabs = [
  { words: "One command", to: { name: "connect" } },
  { words: "Windows by hand", to: { name: "connect-windows" } },
  { words: "Office by hand", to: { name: "connect-office" } },
  { words: "Found by DNS", to: { name: "connect-dns" } },
  { words: "When it fails", to: { name: "connect-trouble" } },
];
</script>

<template>
  <PageHead title="Connect a machine">
    <template #sub
      >Point Windows and Office at Activate, on <code class="ac-mono">{{ address }}</code></template
    >
  </PageHead>
  <PageTabs label="Ways to connect" :tabs="tabs" />
  <RouterView />
</template>
