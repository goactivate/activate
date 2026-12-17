// SPDX-License-Identifier: Apache-2.0
// What a route says of its page. The compiler applies this declaration to every file once this file is in the program,
// so the parts that read a page's meta (the tab's title, the bar) never import it, which suits them: they sit below the
// router and must not import it. tsconfig.app.json reaches this file through its glob over src/; tsconfig.vitest.json
// names it, because a test program holds only the files its tests import.

declare module "vue-router" {
  interface RouteMeta {
    // What the page is, for the title of the tab ("Machines · Activate"). A page that has to read something to say it,
    // such as which machine, says it itself (usePageTitle), and this is what the tab says until it does.
    title?: string;
    // Which of the bar's places the page is under, which the bar marks as where you are.
    nav?: "overview" | "machines" | "activity" | "products" | "connect" | "settings";
  }
}

export {};
