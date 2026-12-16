<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import Modal from "bootstrap/js/dist/modal";
import { onBeforeUnmount, onMounted, useId, useTemplateRef, watch } from "vue";

// A window over the page: Bootstrap's modal, opened and closed through open (v-model:open). Its content is a form, so
// that Enter in a field sends it (submit), and its buttons go in the footer slot. Closed by its own close button,
// Escape or a click beside it, it says so through open, and emits closed once it has gone, for whatever waits on it.
// shown is emitted once it is open, for a field to take the focus.
const open = defineModel<boolean>("open", { required: true });
withDefaults(defineProps<{ title: string; size?: "" | "sm" | "lg" }>(), { size: "" });
const emit = defineEmits<{ submit: []; shown: []; closed: [] }>();

const el = useTemplateRef<HTMLElement>("el");
const titleId = useId();
let modal: Modal | null = null;
// Whether Bootstrap is opening or closing the window, which it finishes on the window's element once the transition is
// over.
let moving = false;

function moves(): void {
  moving = true;
}
function shown(): void {
  moving = false;
  emit("shown");
}
function hidden(): void {
  moving = false;
  open.value = false;
  emit("closed");
}

onMounted(() => {
  const node = el.value!;
  modal = new Modal(node);
  node.addEventListener("show.bs.modal", moves);
  node.addEventListener("shown.bs.modal", shown);
  node.addEventListener("hide.bs.modal", moves);
  node.addEventListener("hidden.bs.modal", hidden);
  if (open.value) {
    modal.show();
  }
});

watch(open, (value) => (value ? modal?.show() : modal?.hide()));

// release takes away what Bootstrap put on the page for an open window: the backdrop, and the hold on the page's
// scrolling.
function release(): void {
  document.querySelectorAll(".modal-backdrop").forEach((backdrop) => backdrop.remove());
  document.body.classList.remove("modal-open");
  document.body.style.removeProperty("overflow");
  document.body.style.removeProperty("padding-right");
}

// A page left while its window is open takes the window with it. Bootstrap tidies up after a window it closes, not one
// taken away, so what it put on the page for an open one goes (release). A window taken away while Bootstrap is still
// opening or closing it is let go once Bootstrap has finished, which it does on the window's element: let go before
// then, it would have no element to finish on. One closing tidies up after itself as it finishes; one opening is put
// back on the page to be opened, and once it is, is taken away again with what Bootstrap put there for it.
onBeforeUnmount(() => {
  const node = el.value;
  const m = modal;
  modal = null;
  if (!node || !m) {
    return;
  }
  node.removeEventListener("show.bs.modal", moves);
  node.removeEventListener("shown.bs.modal", shown);
  node.removeEventListener("hide.bs.modal", moves);
  node.removeEventListener("hidden.bs.modal", hidden);
  if (moving) {
    node.addEventListener("hidden.bs.modal", () => m.dispose(), { once: true });
    node.addEventListener(
      "shown.bs.modal",
      () => {
        m.dispose();
        node.remove();
        release();
      },
      { once: true },
    );
    return;
  }
  m.dispose();
  if (node.classList.contains("show")) {
    release();
  }
});
</script>

<template>
  <Teleport to="body">
    <div ref="el" class="modal fade" tabindex="-1" :aria-labelledby="titleId" aria-hidden="true">
      <div class="modal-dialog" :class="size ? `modal-${size}` : ''">
        <form class="modal-content" novalidate @submit.prevent="emit('submit')">
          <div class="modal-header">
            <h2 :id="titleId" class="modal-title h5">{{ title }}</h2>
            <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Close"></button>
          </div>
          <div class="modal-body"><slot /></div>
          <div v-if="$slots.footer" class="modal-footer"><slot name="footer" /></div>
        </form>
      </div>
    </div>
  </Teleport>
</template>
