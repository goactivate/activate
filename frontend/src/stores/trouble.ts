// SPDX-License-Identifier: Apache-2.0
// A page that could not be shown because Activate failed on its side (a 500), which the whole window then says, in
// place of the page: "Something went wrong", that machines are still answered, and the ID of the request to look for in
// the server's log. A page reports it through useLoad({ page: true }); App.vue draws it.

import { acceptHMRUpdate, defineStore } from "pinia";
import { ref } from "vue";

export const useTroubleStore = defineStore("trouble", () => {
  // broken is set while a page is broken, with the ID of the request that failed ("" when there is none to give).
  const broken = ref<{ requestId: string } | null>(null);

  function breaks(requestId: string): void {
    broken.value = { requestId };
  }

  function mend(): void {
    broken.value = null;
  }

  return { broken, breaks, mend };
});

if (import.meta.hot) {
  import.meta.hot.accept(acceptHMRUpdate(useTroubleStore, import.meta.hot));
}
