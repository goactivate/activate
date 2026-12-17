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
    path: "/machines",
    name: "machines",
    component: () => import("@/features/machines/MachinesView.vue"),
    meta: { title: "Machines", nav: "machines" },
  },
  {
    path: "/machines/:name",
    name: "machine",
    component: () => import("@/features/machines/MachineView.vue"),
    meta: { title: "Machine", nav: "machines" },
  },
  {
    path: "/:pathMatch(.*)*",
    name: "not-found",
    component: () => import("@/views/NotFoundView.vue"),
    meta: { title: "Page not found" },
  },
];
