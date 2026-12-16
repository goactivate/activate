<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
// A card on a page: a head that names it, with what it leads to at the right (the tools slot), and its body. A card
// whose body is a table runs it to its edges (flush), and may end in a foot, such as a list's pages.
withDefaults(defineProps<{ head?: string; flush?: boolean }>(), { head: "", flush: false });
</script>

<template>
  <section class="card">
    <div v-if="head" class="card-header d-flex flex-wrap align-items-center gap-2">
      <h2 class="h6 m-0 fw-semibold">{{ head }}</h2>
      <div v-if="$slots.tools" class="ms-auto d-flex gap-2 align-items-center"><slot name="tools" /></div>
    </div>
    <slot v-if="flush" />
    <div v-else class="card-body"><slot /></div>
    <slot name="foot" />
  </section>
</template>
