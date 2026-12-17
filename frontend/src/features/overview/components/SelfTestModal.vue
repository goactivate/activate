<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { ref, watch } from "vue";

import BaseModal from "@/components/BaseModal.vue";
import { useAction } from "@/composables/useAction";
import { runSelfTest, type TestResult } from "@/features/overview/api";
import { elapsed } from "@/utils/intervals";
import { num } from "@/utils/numbers";

// The server's test of itself: Activate asks itself to activate a made-up machine, once in each version of the
// protocol, and checks every answer. It runs as the window opens, and again on Run again. Tests come from inside the
// server, so they show that it answers, not that machines can reach it, and none is recorded.
const open = defineModel<boolean>("open", { required: true });

const results = ref<TestResult[]>([]);
const test = useAction(async () => {
  results.value = [];
  results.value = (await runSelfTest()).items;
});

watch(open, (value) => {
  if (value) {
    void test.run();
  }
});

// What a result says under its name: what was checked, the count it was given, and the hardware ID a v6 answer
// carries; or what was wrong.
function said(r: TestResult): string {
  if (!r.passed) {
    return r.problem;
  }
  const parts = [`${r.checked}.`, `Count ${num(r.count)}`];
  if (r.hwid) {
    parts[1] += `, HWID ${r.hwid}`;
  }
  return parts.join(" ");
}
</script>

<template>
  <BaseModal v-model:open="open" title="Test the server">
    <p class="text-body-secondary">
      Activate asked itself to activate a made-up machine, once in each version of the protocol, and checked every
      answer.
    </p>
    <div v-if="test.error.value" class="alert alert-danger mb-0" role="alert">{{ test.error.value }}</div>
    <div v-else-if="test.busy.value" class="d-flex align-items-center gap-2 text-body-secondary py-3" role="status">
      <span class="spinner-border spinner-border-sm" aria-hidden="true"></span>Testing…
    </div>
    <ul v-else class="ac-result">
      <li v-for="r in results" :key="r.protocol">
        <span class="ac-result-ic" :class="{ fail: !r.passed }"
          ><i class="bi" :class="r.passed ? 'bi-check-lg' : 'bi-x-lg'" aria-hidden="true"></i
          ><span class="visually-hidden">{{ r.passed ? "Passed:" : "Failed:" }}</span></span
        >
        <div class="min-w-0">
          <b>{{ r.protocol }} · {{ r.product }}</b>
          <small>{{ said(r) }}</small>
        </div>
        <span class="small text-body-secondary text-nowrap">{{ elapsed(r.elapsed_us) }}</span>
      </li>
    </ul>
    <p class="small text-body-secondary mt-3 mb-0">
      Tests come from inside the server, so they show it answers, not that machines can reach it. Tests aren't recorded.
      A v4 answer waits a second on purpose: Windows Server 2008 R2 mishandles one that comes sooner.
    </p>
    <template #footer>
      <button
        type="button"
        class="btn btn-outline-secondary d-inline-flex align-items-center gap-2"
        :disabled="test.busy.value"
        @click="test.run()"
      >
        <i class="bi bi-arrow-repeat" aria-hidden="true"></i>Run again
      </button>
      <button type="button" class="btn btn-primary" data-bs-dismiss="modal">Close</button>
    </template>
  </BaseModal>
</template>
