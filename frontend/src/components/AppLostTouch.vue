<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed } from "vue";

import { useServerStore } from "@/stores/server";
import { time } from "@/utils/time";

// What every page says while the browser cannot reach Activate (it restarted, or the network dropped): that it is
// trying again, which the browser does every five seconds as the server asks, and when the page last heard from it.
// The page under it keeps what it knew, dimmed (.ac-stale), and reads again on its own once Activate is back.
const server = useServerStore();

const knew = computed(() => (server.heardAt ? time(server.heardAt, server.zone) : ""));
</script>

<template>
  <div v-if="server.lost" class="alert alert-warning d-flex flex-wrap gap-3 align-items-center" role="status">
    <i class="bi bi-wifi-off flex-none" aria-hidden="true"></i>
    <div class="flex-grow-1 min-w-0">
      <b>Lost touch with Activate.</b> Trying again in 5 seconds.
      <template v-if="knew">This page shows what it knew at {{ knew }}.</template>
    </div>
    <button
      type="button"
      class="btn btn-sm btn-outline-secondary d-inline-flex align-items-center gap-2"
      @click="server.tryNow()"
    >
      <i class="bi bi-arrow-repeat" aria-hidden="true"></i>Try now
    </button>
  </div>
</template>
