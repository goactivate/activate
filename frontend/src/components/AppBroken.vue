<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { RouterLink } from "vue-router";

import AppMark from "@/components/AppMark.vue";

// What the window says in place of a page Activate could not show: that it is still answering machines, which is the
// thing a person most needs to know, and the ID of the request to look for in its log. Try again loads the page anew.
defineProps<{ requestId: string }>();

function again(): void {
  window.location.reload();
}
</script>

<template>
  <div class="ac-bare">
    <main id="main" class="ac-bare-card" tabindex="-1">
      <RouterLink class="ac-brand" :to="{ name: 'overview' }" aria-label="Activate, overview">
        <AppMark />
        <span>Activate</span>
      </RouterLink>
      <h1 class="h4 mt-4">Something went wrong</h1>
      <p class="text-body-secondary">Activate couldn't show this page. It is still answering machines.</p>
      <p v-if="requestId" class="small text-body-secondary">
        The log has the details, under <code class="ac-mono">req {{ requestId }}</code
        >.
      </p>
      <p v-else class="small text-body-secondary">The browser's console has the details.</p>
      <div class="d-flex flex-wrap justify-content-center gap-2 mt-3">
        <button type="button" class="btn btn-primary d-inline-flex align-items-center gap-2" @click="again">
          <i class="bi bi-arrow-repeat" aria-hidden="true"></i>Try again
        </button>
        <RouterLink class="btn btn-outline-secondary" :to="{ name: 'overview' }">Overview</RouterLink>
      </div>
    </main>
  </div>
</template>
