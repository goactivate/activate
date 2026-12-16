// SPDX-License-Identifier: Apache-2.0
import type { App, Plugin } from "vue";

import { ApiError, errorMessage } from "@/api/http";
import { useToastsStore } from "@/stores/toasts";

// What nothing caught, in a component, in a script or in a promise nobody waited for, is said on the page as well as in
// the console, where somebody looking at the page would never see it. A refusal by the server that nothing handled says
// what the server said; the rest are not the server's to explain, and say that something went wrong.
//
// The same error twice in quick succession is said once, and a fetch stopped because the page moved on is no error.
const REPEAT = 5000;

export const unexpectedErrors: Plugin = {
  install(app: App): void {
    let last = "";
    let lastAt = 0;

    function say(error: unknown, where: string): void {
      if (error instanceof DOMException && error.name === "AbortError") {
        return;
      }
      console.error(`Activate: something went wrong (${where})`, error);
      const same = error instanceof Error ? error.message : String(error);
      const now = Date.now();
      if (same === last && now - lastAt < REPEAT) {
        return;
      }
      [last, lastAt] = [same, now];
      if (error instanceof ApiError) {
        useToastsStore().error(errorMessage(error));
      } else {
        useToastsStore().error("Something went wrong on this page.", "Reloading it may help.");
      }
    }

    app.config.errorHandler = (error, _instance, info) => say(error, info);
    window.addEventListener("unhandledrejection", (event) => say(event.reason, "a promise nobody waited for"));
    window.addEventListener("error", (event) => {
      // A browser reports a resize observer that could not finish before the next frame as an error of the page, and
      // it is nobody's.
      if (!event.message.startsWith("ResizeObserver loop")) {
        say(event.error ?? event.message, "a script");
      }
    });
  },
};
