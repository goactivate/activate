<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { num } from "@/utils/numbers";

// A row of choices of which one is on, such as which machines a list shows: All, With Office, Need a look. Each may
// carry its count. The choice is the model's (v-model), and is the key of the choice that is on.
const model = defineModel<string>({ required: true });
defineProps<{ label: string; choices: { key: string; words: string; count?: number }[] }>();
</script>

<template>
  <div class="ac-seg" role="group" :aria-label="label">
    <button
      v-for="choice in choices"
      :key="choice.key"
      type="button"
      :aria-pressed="model === choice.key"
      @click="model = choice.key"
    >
      {{ choice.words }}<span v-if="choice.count !== undefined" class="n">{{ num(choice.count) }}</span>
    </button>
  </div>
</template>
