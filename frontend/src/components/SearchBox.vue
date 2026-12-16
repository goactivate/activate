<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { onBeforeUnmount, ref, useId, watch } from "vue";

// A search field at the head of a list. What is typed is given out (v-model) a moment after the typing stops, so a list
// is not read again for every letter; Enter gives it out at once. placeholder says what it searches.
const model = defineModel<string>({ required: true });
defineProps<{ placeholder: string }>();

const id = useId();
const typed = ref(model.value);
let timer: ReturnType<typeof setTimeout> | undefined;

watch(model, (value) => {
  if (value !== typed.value) {
    typed.value = value;
  }
});

function typing(): void {
  clearTimeout(timer);
  timer = setTimeout(give, 250);
}
function give(): void {
  clearTimeout(timer);
  if (typed.value !== model.value) {
    model.value = typed.value;
  }
}
onBeforeUnmount(() => clearTimeout(timer));
</script>

<template>
  <div class="ac-search" role="search">
    <i class="bi bi-search" aria-hidden="true"></i>
    <label class="visually-hidden" :for="id">{{ placeholder }}</label>
    <input
      :id="id"
      v-model="typed"
      type="search"
      class="form-control"
      :placeholder="placeholder"
      autocomplete="off"
      @input="typing"
      @keydown.enter.prevent="give"
    />
  </div>
</template>
