<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import BaseCard from "@/components/BaseCard.vue";

// The few things worth knowing beside a way to connect, as a short list.
defineProps<{ title?: string }>();
</script>

<template>
  <BaseCard>
    <h2 class="h6 fw-semibold">{{ title ?? "Good to know" }}</h2>
    <ul class="small text-body-secondary ps-3 mb-0 ac-know">
      <slot />
    </ul>
  </BaseCard>
</template>
