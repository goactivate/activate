<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import BaseModal from "@/components/BaseModal.vue";
import { useAction } from "@/composables/useAction";
import { forgetMachine } from "@/features/machines/api";
import { useToastsStore } from "@/stores/toasts";
import { plural } from "@/utils/numbers";

// Forgetting one machine, from its page: its record goes, with the history of its requests and its note. It keeps its
// activation, and if it asks again it is answered as usual and comes back as new.
const open = defineModel<boolean>("open", { required: true });
const props = defineProps<{ name: string; requests: number }>();
const emit = defineEmits<{ forgotten: [] }>();
const toasts = useToastsStore();

const forget = useAction(async () => {
  await forgetMachine(props.name);
  open.value = false;
  toasts.success(`Forgot ${props.name}.`);
  emit("forgotten");
});
</script>

<template>
  <BaseModal v-model:open="open" :title="`Forget ${name}?`" @submit="forget.run()">
    <p>Its record and the history of its {{ plural(requests, "request") }} go. Its note goes too.</p>
    <p class="mb-0 text-body-secondary">
      It keeps its activation. If it asks again, Activate answers it as usual, and it shows up as new.
    </p>
    <div v-if="forget.error.value" class="alert alert-danger mt-3 mb-0" role="alert">{{ forget.error.value }}</div>
    <template #footer>
      <button type="button" class="btn btn-outline-secondary" data-bs-dismiss="modal">Cancel</button>
      <button type="submit" class="btn btn-danger" :disabled="forget.busy.value">Forget it</button>
    </template>
  </BaseModal>
</template>
