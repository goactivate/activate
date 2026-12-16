<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import CopyButton from "@/components/CopyButton.vue";

// A product key, an ID or an address that a person copies: in mono, whole, with its copy button. wrap lets a long one
// break over lines where a column is narrow.
withDefaults(defineProps<{ value: string; what?: string; wrap?: boolean }>(), { what: "it", wrap: false });
</script>

<template>
  <span class="ac-key" :class="{ wrap }"
    ><code>{{ value }}</code
    ><CopyButton :text="value" :what="what"
  /></span>
</template>
