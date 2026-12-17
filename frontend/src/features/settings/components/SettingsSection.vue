<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
// A section of a settings page: what it is and what it does at the left, its fields at the right; on a narrow screen
// one above the other.
defineProps<{ title: string }>();
</script>

<template>
  <section class="ac-set">
    <div>
      <h2>{{ title }}</h2>
      <p><slot name="help" /></p>
    </div>
    <div class="min-w-0"><slot /></div>
  </section>
</template>
