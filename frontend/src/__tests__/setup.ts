// SPDX-License-Identifier: Apache-2.0
import { createPinia, setActivePinia } from "pinia";
import { afterAll, beforeEach } from "vitest";

// Every test has stores of its own, as every visit to the page does: a store is made when it is first used, in the
// Pinia that is active, and a new Pinia has none of what an earlier test left in the old one.
beforeEach(() => {
  setActivePinia(createPinia());
});

// Bootstrap ends a window's or a toast's transition with a timer of its own, a few milliseconds after it starts, as
// jsdom has no transitions to wait for, and its end may start another. A test file that ends with one waiting leaves
// it to go off in the next file's page, whose Event is another page's, and jsdom refuses it: an error no test made. So
// each file waits for them before it ends, a few times over for those that start another.
afterAll(async () => {
  for (let i = 0; i < 5; i++) {
    await new Promise((resolve) => setTimeout(resolve, 10));
  }
});

// jsdom is a page without a screen: it cannot say whether the system prefers a dark colour scheme, which the colour
// mode asks, so here the system prefers a light one and says nothing when that changes.
if (typeof window.matchMedia !== "function") {
  window.matchMedia = (query: string): MediaQueryList =>
    ({
      matches: false,
      media: query,
      onchange: null,
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
      addListener: () => undefined,
      removeListener: () => undefined,
      dispatchEvent: () => false,
    }) as MediaQueryList;
}

// jsdom draws nothing, so nothing in it has a size, and it has no ResizeObserver to say when a size changes. Here one
// watches and never calls.
if (typeof window.ResizeObserver !== "function") {
  window.ResizeObserver = class {
    observe(): void {}
    unobserve(): void {}
    disconnect(): void {}
  };
}
