<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { useToastsStore } from "@/stores/toasts";

// The short notices of the whole page, at its foot on the right, as the drawings place them: what was done ("Saved"),
// or what went wrong. A notice with more to say leads with what happened, in bold ("Saved. The next request gets it.").
// Each has a mark as well as its colour, so that colour is never the only way to tell them apart, and each is read out
// as it comes.
const toasts = useToastsStore();

const icons = {
  success: "bi-check-circle-fill",
  danger: "bi-exclamation-triangle-fill",
} as const;
</script>

<template>
  <div class="ac-toasts" aria-live="polite">
    <div v-for="toast in toasts.items" :key="toast.id" class="toast show" role="status">
      <div class="d-flex align-items-start gap-2 p-3">
        <i class="bi flex-none mt-1" :class="[icons[toast.kind], `text-${toast.kind}`]" aria-hidden="true"></i>
        <div class="flex-grow-1">
          <template v-if="toast.detail"
            ><b>{{ toast.message }}</b> {{ toast.detail }}</template
          >
          <template v-else>{{ toast.message }}</template>
        </div>
        <button type="button" class="btn-close" aria-label="Close" @click="toasts.dismiss(toast.id)"></button>
      </div>
    </div>
  </div>
</template>
