<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { ref, useId, useTemplateRef, watch } from "vue";

import BaseModal from "@/components/BaseModal.vue";
import { useAction } from "@/composables/useAction";
import { setNote } from "@/features/machines/api";
import { useToastsStore } from "@/stores/toasts";

// A note of your own on a machine: where it is, whose it is. It shows under its name everywhere. An empty note takes it
// away.
const open = defineModel<boolean>("open", { required: true });
const props = defineProps<{ name: string; note: string }>();
const emit = defineEmits<{ saved: [] }>();
const toasts = useToastsStore();

const id = useId();
const text = ref(props.note);
const field = useTemplateRef<HTMLTextAreaElement>("field");
watch(open, (value) => {
  if (value) {
    text.value = props.note;
    save.error.value = "";
  }
});

const save = useAction(async () => {
  await setNote(props.name, text.value.trim());
  open.value = false;
  toasts.success(text.value.trim() ? "Note saved." : "Note taken away.");
  emit("saved");
});
</script>

<template>
  <BaseModal v-model:open="open" :title="`Note for ${name}`" @submit="save.run()" @shown="field?.focus()">
    <label class="form-label" :for="id">Note</label>
    <textarea :id="id" ref="field" v-model="text" class="form-control" rows="3" maxlength="500"></textarea>
    <div class="form-text">Where it is, whose it is, anything worth knowing. It shows under its name everywhere.</div>
    <div v-if="save.error.value" class="alert alert-danger mt-3 mb-0" role="alert">{{ save.error.value }}</div>
    <template #footer>
      <button type="button" class="btn btn-outline-secondary" data-bs-dismiss="modal">Cancel</button>
      <button type="submit" class="btn btn-primary" :disabled="save.busy.value">Save note</button>
    </template>
  </BaseModal>
</template>
