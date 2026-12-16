// SPDX-License-Identifier: Apache-2.0
import { watchEffect } from "vue";
import { useRoute } from "vue-router";

import { app } from "@/content/app";
import { useTitleStore } from "@/stores/title";

// useTabTitle keeps the tab's title in step with the page: what the page says of itself (usePageTitle), or else what
// its route says it is, then the product's name ("Machines · Activate"). The overview is Activate alone.
export function useTabTitle(): void {
  const route = useRoute();
  const titles = useTitleStore();
  watchEffect(() => {
    const page = titles.own || route.meta.title || "";
    document.title = page ? `${page} · ${app.name}` : app.name;
  });
}
