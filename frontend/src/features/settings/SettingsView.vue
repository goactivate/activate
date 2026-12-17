<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { RouterView } from "vue-router";

import PageHead from "@/components/PageHead.vue";
import PageTabs from "@/components/PageTabs.vue";

// How Activate answers (Server), and what it keeps (Data). Everything here applies to the next request, with no
// restart. Only where Activate listens and where it keeps its file come from its environment.
const tabs = [
  { words: "Server", to: { name: "settings" } },
  { words: "Data", to: { name: "settings-data" } },
];
</script>

<template>
  <PageHead title="Settings" />
  <PageTabs label="Settings" :tabs="tabs" />
  <RouterView />
</template>
