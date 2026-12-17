<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import BaseModal from "@/components/BaseModal.vue";
import { useAction } from "@/composables/useAction";
import { newIdentity, type Settings } from "@/features/settings/api";
import { useToastsStore } from "@/stores/toasts";

// Making Activate a new identity: three new ePIDs, in the language the current ones carry, and a new hardware ID, given
// from the next request. Machines keep their activation and pick it up as they renew.
const open = defineModel<boolean>("open", { required: true });
const props = defineProps<{ renewalDays: number }>();
const emit = defineEmits<{ made: [Settings] }>();
const toasts = useToastsStore();

const make = useAction(async () => {
  const s = await newIdentity();
  open.value = false;
  toasts.success("Made a new identity. The next request gets it.");
  emit("made", s);
});
const week = props.renewalDays === 7 ? "for a week" : `for ${props.renewalDays} days`;
</script>

<template>
  <BaseModal v-model:open="open" title="Make a new identity?" @submit="make.run()">
    <p>Activate makes three new ePIDs and a new hardware ID, and gives them from the next request.</p>
    <p class="mb-0 text-body-secondary">
      Machines keep their activation. Each records the new identity when it next renews, so {{ week }} some show the old
      ePID and some the new.
    </p>
    <div v-if="make.error.value" class="alert alert-danger mt-3 mb-0" role="alert">{{ make.error.value }}</div>
    <template #footer>
      <button type="button" class="btn btn-outline-secondary" data-bs-dismiss="modal">Cancel</button>
      <button type="submit" class="btn btn-primary" :disabled="make.busy.value">Make a new identity</button>
    </template>
  </BaseModal>
</template>
