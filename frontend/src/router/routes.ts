// SPDX-License-Identifier: Apache-2.0
import type { RouteRecordRaw } from "vue-router";

// Every page is imported where its route is, as a function, so its code is fetched when it is first visited.
export const routes: RouteRecordRaw[] = [
  {
    path: "/",
    name: "overview",
    component: () => import("@/features/overview/OverviewView.vue"),
    meta: { nav: "overview" },
  },
  {
    path: "/:pathMatch(.*)*",
    name: "not-found",
    component: () => import("@/views/NotFoundView.vue"),
    meta: { title: "Page not found" },
  },
];
