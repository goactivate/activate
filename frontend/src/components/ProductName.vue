<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import type { Family } from "@/api/types";

// A product's name with its family's mark beside it: Windows blue, Office orange. The name says which it is; the mark
// only helps the eye find the Office ones in a long list.
defineProps<{ name: string; family: Family }>();
</script>

<template>
  <span class="ac-fam" :class="{ office: family === 'office' }">{{ name }}</span>
</template>
