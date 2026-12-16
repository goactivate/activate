// SPDX-License-Identifier: Apache-2.0
// The colour mode of the running application: Light, Dark, or System, which follows the system and is what a person has
// until they choose. System is kept in the browser as "auto".
//
// index.html applies the same logic inline before the first paint, so a dark page never flashes white; this store keeps
// the page in step afterwards, when the system preference changes and when the person changes the mode. Keep them in
// sync.

import { acceptHMRUpdate, defineStore } from "pinia";
import { ref } from "vue";

import { app } from "@/content/app";

export type Mode = "light" | "dark" | "auto";

// The modes in the order they are offered: the two that are chosen, and then the one that is not a choice.
export const modes: readonly Mode[] = ["light", "dark", "auto"];

function stored(): Mode {
  try {
    const value = localStorage.getItem(app.themeKey);
    return value === "light" || value === "dark" ? value : "auto";
  } catch {
    // Private browsing throws on localStorage. Following the system is the fallback.
    return "auto";
  }
}

function prefersDark(): boolean {
  return window.matchMedia("(prefers-color-scheme: dark)").matches;
}

// apply draws the page in mode.
function apply(mode: Mode): void {
  const dark = mode === "dark" || (mode === "auto" && prefersDark());
  document.documentElement.setAttribute("data-bs-theme", dark ? "dark" : "light");
  // The browser's own bar on a phone takes the page's colour, which differs by mode. The page's tag carries both, so
  // the colour chosen here is the one its script chose.
  const meta = document.querySelector('meta[name="theme-color"]');
  const bar = meta?.getAttribute(dark ? "data-dark" : "data-light");
  if (bar) {
    meta?.setAttribute("content", bar);
  }
}

export const useThemeStore = defineStore("theme", () => {
  // mode is the choice the person has made.
  const mode = ref<Mode>(stored());

  // setMode makes m the mode, and remembers it in this browser for next time.
  function setMode(m: Mode): void {
    mode.value = m;
    try {
      localStorage.setItem(app.themeKey, m);
    } catch {
      // Not remembered; it still applies to this page.
    }
    apply(m);
  }

  // init applies the stored mode, and follows the system while the mode is System.
  function init(): void {
    apply(mode.value);
    window.matchMedia("(prefers-color-scheme: dark)").addEventListener("change", () => {
      // Only while the mode is System: somebody who chose Dark does not want it undone when their laptop changes at
      // sunset.
      if (mode.value === "auto") {
        apply(mode.value);
      }
    });
  }

  return { mode, setMode, init };
});

if (import.meta.hot) {
  import.meta.hot.accept(acceptHMRUpdate(useThemeStore, import.meta.hot));
}
