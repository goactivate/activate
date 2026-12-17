// SPDX-License-Identifier: Apache-2.0
import { nextTick } from "vue";
import { START_LOCATION, type RouteLocationNormalized, type Router, type RouterScrollBehavior } from "vue-router";

// What the router does whenever the page changes: where the page is scrolled to, and where the focus goes.

// samePage says whether two addresses are one page: the same route, or a list and what opens over it (a request over
// the activity), which share their first route record.
function samePage(to: RouteLocationNormalized, from: RouteLocationNormalized): boolean {
  return to.path === from.path || (to.matched[0] !== undefined && to.matched[0] === from.matched[0]);
}

// A page that is arrived at begins at its top, and a page that is gone back to is as it was left. A change of the query
// alone (a filter, a page of a list), and opening or closing what opens over a list, stay where they are.
export const scrollBehavior: RouterScrollBehavior = (to, from, saved) => {
  if (saved) {
    return saved;
  }
  return samePage(to, from) ? false : { top: 0, behavior: "instant" };
};

// focusTheContent leaves the keyboard, and a screen reader, on the page a link leads to rather than on the link, once
// the page has been drawn. The main region takes the focus (it is made able to, because the skip link goes to it),
// unless the page has already put it somewhere inside, as a form does with its first field, or the person is typing in
// a search box, where they stay to search again. The first page of a visit is left alone, and so is a change within
// one page: a panel that opens takes the focus itself.
export function focusTheContent(router: Router): void {
  router.afterEach(async (to, from, failure) => {
    if (failure || from === START_LOCATION || samePage(to, from)) {
      return;
    }
    await nextTick();
    const main = document.getElementById("main");
    const typing = document.activeElement?.closest('[role="search"]');
    if (main && !main.contains(document.activeElement) && !typing) {
      main.focus({ preventScroll: true });
    }
  });
}
