// SPDX-License-Identifier: Apache-2.0
import { onBeforeUnmount, toValue, watchEffect, type MaybeRefOrGetter } from "vue";

import { useTitleStore } from "@/stores/title";

// usePageTitle gives the tab the title a page works out for itself, and follows it as it changes. It is taken away when
// the page goes, so that the next page, which may say only what its route says, is not left with it.
export function usePageTitle(title: MaybeRefOrGetter<string>): void {
  const titles = useTitleStore();
  watchEffect(() => titles.setOwn(toValue(title)));
  onBeforeUnmount(() => titles.setOwn(""));
}
