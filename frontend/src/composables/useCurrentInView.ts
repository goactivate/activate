// SPDX-License-Identifier: Apache-2.0
import { nextTick, onMounted, watch, type Ref } from "vue";
import { useRoute } from "vue-router";

// A row of links that scrolls sideways, as the bar and the tabs do on a phone, shows the current one. When the page
// loads, the row starts at that link. After that it moves only when the current link is out of sight, so a tap on a link
// already in view does not shift the row under the finger.
export function useCurrentInView(row: Ref<HTMLElement | null>): void {
  const route = useRoute();

  function show(onLoad: boolean): void {
    const el = row.value;
    if (!el || el.scrollWidth <= el.clientWidth) return;
    const current = el.querySelector<HTMLElement>('[aria-current="page"]');
    if (!current) {
      if (onLoad) el.scrollLeft = 0;
      return;
    }
    // Where the link sits along the row, scrolled or not.
    const left = current.getBoundingClientRect().left - el.getBoundingClientRect().left + el.scrollLeft;
    const inView = left >= el.scrollLeft && left + current.offsetWidth <= el.scrollLeft + el.clientWidth;
    // The link starts a little in from the edge, so the one before it shows there is more to that side.
    if (onLoad || !inView) el.scrollLeft = Math.max(0, left - 16);
  }

  onMounted(() => void nextTick(() => show(true)));
  watch(
    () => route.fullPath,
    () => void nextTick(() => show(false)),
  );
}
