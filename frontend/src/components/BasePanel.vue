<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import Offcanvas from "bootstrap/js/dist/offcanvas";
import { onBeforeUnmount, onMounted, useId, useTemplateRef, watch } from "vue";

// A record opened beside its list, such as a request over the activity: Bootstrap's offcanvas, from the right, opened
// and closed through open (v-model:open). Closed by its own close button, Escape or a click beside it, it says so
// through open, and emits closed once it has gone. Over its title is a line that says when or what (kicker), and its
// title is the title slot's, where a status can stand beside the words.
const open = defineModel<boolean>("open", { required: true });
withDefaults(defineProps<{ kicker?: string }>(), { kicker: "" });
const emit = defineEmits<{ closed: [] }>();

const el = useTemplateRef<HTMLElement>("el");
const titleId = useId();
let panel: Offcanvas | null = null;

function hidden(): void {
  open.value = false;
  emit("closed");
}

onMounted(() => {
  const node = el.value!;
  panel = new Offcanvas(node);
  node.addEventListener("hidden.bs.offcanvas", hidden);
  if (open.value) {
    panel.show();
  }
});

watch(open, (value) => (value ? panel?.show() : panel?.hide()));

// A page left while its panel is open takes the panel with it. Bootstrap tidies up after a panel it closes, not one
// taken away, so what it put on the page for an open one goes here: the backdrop, and the hold on the page's scrolling.
//
// Opening and closing finish on a timer of Bootstrap's own, which finds a panel disposed before then emptied out, and
// fails on it. A panel taken away part of the way is disposed once Bootstrap is done with it: the page it held is let
// go if it had finished opening, while closing lets the page go by itself.
onBeforeUnmount(() => {
  const node = el.value;
  const gone = panel;
  panel = null;
  if (!node || !gone) {
    return;
  }
  node.removeEventListener("hidden.bs.offcanvas", hidden);
  if (node.classList.contains("showing")) {
    node.addEventListener(
      "shown.bs.offcanvas",
      () => {
        gone.dispose();
        release();
      },
      { once: true },
    );
  } else if (node.classList.contains("hiding")) {
    node.addEventListener("hidden.bs.offcanvas", () => gone.dispose(), { once: true });
  } else {
    gone.dispose();
    if (node.classList.contains("show")) {
      release();
    }
  }
});

function release(): void {
  document.querySelectorAll(".offcanvas-backdrop").forEach((backdrop) => backdrop.remove());
  document.body.style.removeProperty("overflow");
  document.body.style.removeProperty("padding-right");
}
</script>

<template>
  <Teleport to="body">
    <div ref="el" class="offcanvas offcanvas-end ac-panel" tabindex="-1" :aria-labelledby="titleId">
      <div class="ac-panel-head">
        <div class="min-w-0">
          <p v-if="kicker" class="mb-1 small text-body-secondary">{{ kicker }}</p>
          <h2 :id="titleId"><slot name="title" /></h2>
        </div>
        <button type="button" class="btn-close" data-bs-dismiss="offcanvas" aria-label="Close"></button>
      </div>
      <div class="ac-panel-body"><slot /></div>
    </div>
  </Teleport>
</template>
