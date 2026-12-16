// SPDX-License-Identifier: Apache-2.0
// The title of the tab has two parts: what the page is, which its route says, and the product's name, which App.vue
// adds. A page that cannot say what it is until it has read something (which machine) gives its own title here, and
// takes it back when it goes.

import { acceptHMRUpdate, defineStore } from "pinia";
import { ref } from "vue";

export const useTitleStore = defineStore("title", () => {
  // own is what the page on show has said of itself, or "" when it has said nothing and its route's title is used.
  const own = ref("");

  function setOwn(title: string): void {
    own.value = title;
  }

  return { own, setOwn };
});

if (import.meta.hot) {
  import.meta.hot.accept(acceptHMRUpdate(useTitleStore, import.meta.hot));
}
