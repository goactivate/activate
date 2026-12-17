<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed, ref, useTemplateRef, watch } from "vue";

import BaseModal from "@/components/BaseModal.vue";
import { useAction } from "@/composables/useAction";
import { startOver } from "@/features/settings/api";
import { useToastsStore } from "@/stores/toasts";
import { plural } from "@/utils/numbers";

// Deleting every machine and every request, after typing "start over": the server asks for the words too, so that
// nothing but a person who meant it can. The settings and the identity stay.
const open = defineModel<boolean>("open", { required: true });
const props = defineProps<{ machines: number; requests: number }>();
const emit = defineEmits<{ done: [] }>();
const toasts = useToastsStore();

const WORDS = "start over";
const typed = ref("");
const field = useTemplateRef<HTMLInputElement>("field");
const meant = computed(() => typed.value.trim().toLowerCase() === WORDS);
watch(open, (value) => {
  if (value) {
    typed.value = "";
    go.error.value = "";
  }
});

const go = useAction(async () => {
  await startOver(typed.value);
  open.value = false;
  toasts.success("Started over. Machines come back as they renew.");
  emit("done");
});
const what = computed(() =>
  props.machines || props.requests
    ? `All ${plural(props.machines, "machine")} and ${plural(props.requests, "request")} are deleted.`
    : "Every machine and every request is deleted.",
);
</script>

<template>
  <BaseModal v-model:open="open" title="Start over?" @submit="meant && go.run()" @shown="field?.focus()">
    <p>{{ what }} The settings and the identity stay.</p>
    <p class="text-body-secondary">
      Machines keep their activation, and come back one by one as they renew. Back up the database first if you might
      want them.
    </p>
    <label class="form-label" for="so-confirm">Type <b>start over</b> to confirm</label>
    <input id="so-confirm" ref="field" v-model="typed" type="text" class="form-control" autocomplete="off" />
    <div v-if="go.error.value" class="alert alert-danger mt-3 mb-0" role="alert">{{ go.error.value }}</div>
    <template #footer>
      <button type="button" class="btn btn-outline-secondary" data-bs-dismiss="modal">Cancel</button>
      <button type="submit" class="btn btn-danger" :disabled="!meant || go.busy.value">Start over</button>
    </template>
  </BaseModal>
</template>
