<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed } from "vue";

import { useAction } from "@/composables/useAction";
import { useReach } from "@/composables/useReach";
import { useTime } from "@/composables/useTime";
import { retryPort } from "@/features/overview/api";
import { useServerStore } from "@/stores/server";
import { useToastsStore } from "@/stores/toasts";
import { span } from "@/utils/time";

// The server's state, at the head of the overview: answering, and on what address; how long it has been up, which
// version it is, and its last request. Its button runs the server's test of itself, or, while it is not answering, tries
// the port again at once rather than at the next try. first is the first start, before any machine has asked.
defineProps<{ first?: boolean }>();
const emit = defineEmits<{ test: [] }>();

const server = useServerStore();
const toasts = useToastsStore();
const { address } = useReach();
const { ago, time } = useTime();

const status = computed(() => server.status);
const down = computed(() => status.value !== null && !status.value.answering);
const up = computed(() => (status.value ? span(server.now.getTime() - Date.parse(status.value.started)) : ""));

const retry = useAction(async () => {
  const after = await retryPort();
  await server.load();
  if (after.answering) {
    toasts.success("Answering machines again.");
  } else {
    toasts.error("Still not answering.", after.problem);
  }
});
</script>

<template>
  <div v-if="status" class="ac-server">
    <div v-if="down" class="ac-server-state">
      <span class="ac-dot danger" aria-hidden="true"></span><span>Not answering machines</span>
    </div>
    <div v-else class="ac-server-state">
      <span class="ac-dot ok" aria-hidden="true"></span
      ><span
        >Answering on <code>{{ address }}</code></span
      >
    </div>
    <div class="ac-server-facts">
      <span v-if="first">Started {{ up }} ago</span>
      <span v-else>Up {{ up }}</span>
      <span>Activate {{ status.version }}</span>
      <span v-if="down">Not answering since {{ time(status.since) }}</span>
      <span v-else-if="status.last_request">Last request {{ ago(status.last_request) }}</span>
      <span v-else>No requests yet</span>
    </div>
    <button
      v-if="down"
      type="button"
      class="btn btn-sm btn-outline-secondary d-inline-flex align-items-center gap-2"
      :disabled="retry.busy.value"
      @click="retry.run()"
    >
      <i class="bi bi-arrow-repeat" aria-hidden="true"></i>Try again now
    </button>
    <button
      v-else
      type="button"
      class="btn btn-sm btn-outline-secondary d-inline-flex align-items-center gap-2"
      @click="emit('test')"
    >
      <i class="bi bi-lightning-charge" aria-hidden="true"></i>Test the server
    </button>
  </div>
</template>
