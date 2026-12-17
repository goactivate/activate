<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import "bootstrap/js/dist/dropdown";
import { computed } from "vue";

import { modes, useThemeStore, type Mode } from "@/stores/theme";

// The colour mode as one small button in the bar: its icon is the mode in use, and it opens the choices, Light, Dark
// and System, the one in use marked. Every page keeps the mode within reach.
const theme = useThemeStore();

const icons: Record<Mode, string> = { light: "bi-sun", dark: "bi-moon-stars", auto: "bi-circle-half" };
const words: Record<Mode, string> = { light: "Light", dark: "Dark", auto: "System" };
const label = computed(() => `Colour: ${words[theme.mode]}`);
</script>

<template>
  <div class="dropdown">
    <button
      type="button"
      class="ac-bar-ic"
      data-bs-toggle="dropdown"
      aria-expanded="false"
      :aria-label="label"
      :title="label"
    >
      <i class="bi" :class="icons[theme.mode]" aria-hidden="true"></i>
    </button>
    <ul class="dropdown-menu dropdown-menu-end">
      <li>
        <h6 class="dropdown-header">Colour</h6>
      </li>
      <li v-for="m in modes" :key="m">
        <button
          type="button"
          class="dropdown-item d-flex align-items-center gap-2"
          :class="{ active: theme.mode === m }"
          :aria-current="theme.mode === m ? 'true' : undefined"
          @click="theme.setMode(m)"
        >
          <i class="bi" :class="icons[m]" aria-hidden="true"></i><span>{{ words[m] }}</span>
        </button>
      </li>
    </ul>
  </div>
</template>
