<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed } from "vue";

import type { Machine } from "@/api/types";
import BaseModal from "@/components/BaseModal.vue";
import { useAction } from "@/composables/useAction";
import { forgetMachines } from "@/features/machines/api";
import { useToastsStore } from "@/stores/toasts";
import { num, plural } from "@/utils/numbers";

// Forgetting the machines chosen on the list, to tidy it: their records go, with the history of their requests. A
// machine forgotten keeps its activation, and if it asks again it is answered as usual and comes back as new.
const open = defineModel<boolean>("open", { required: true });
const props = defineProps<{ machines: Machine[] }>();
const emit = defineEmits<{ forgotten: [] }>();
const toasts = useToastsStore();

const n = computed(() => props.machines.length);
const names = computed(() => {
  const all = props.machines.map((m) => m.name);
  if (all.length <= 3) {
    return all.length === 1 ? (all[0] ?? "") : `${all.slice(0, -1).join(", ")} and ${all.at(-1)}`;
  }
  return `${all.slice(0, 2).join(", ")} and ${num(all.length - 2)} others`;
});
const lapsed = computed(() => props.machines.every((m) => m.state === "lapsed"));
const title = computed(
  () => `Forget ${n.value === 1 ? (props.machines[0]?.name ?? "it") : plural(n.value, "machine")}?`,
);

const forget = useAction(async () => {
  const { forgotten } = await forgetMachines(props.machines.map((m) => m.id));
  open.value = false;
  toasts.success(`Forgot ${plural(forgotten, "machine")}.`);
  emit("forgotten");
});
</script>

<template>
  <BaseModal v-model:open="open" :title="title" @submit="forget.run()">
    <template v-if="n === 1">
      <p>
        {{ names }} goes, with the history of its requests.
        <template v-if="lapsed">It hasn't asked for 180 days, so its activation has already run out.</template>
        <template v-else>It keeps its activation.</template>
      </p>
      <p class="mb-0 text-body-secondary">
        If it asks again, Activate answers it as usual, and it shows up here as new.
      </p>
    </template>
    <template v-else>
      <p>
        {{ names }} go, with the history of their requests.
        <template v-if="lapsed">None has asked for 180 days, so their activation has already run out.</template>
        <template v-else>They keep their activation.</template>
      </p>
      <p class="mb-0 text-body-secondary">
        If {{ n === 2 ? "either" : "any" }} asks again, Activate answers it as usual, and it shows up here as new.
      </p>
    </template>
    <div v-if="forget.error.value" class="alert alert-danger mt-3 mb-0" role="alert">{{ forget.error.value }}</div>
    <template #footer>
      <button type="button" class="btn btn-outline-secondary" data-bs-dismiss="modal">Cancel</button>
      <button type="submit" class="btn btn-danger" :disabled="forget.busy.value">
        Forget {{ n === 1 ? "it" : plural(n, "machine") }}
      </button>
    </template>
  </BaseModal>
</template>
