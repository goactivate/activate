// SPDX-License-Identifier: Apache-2.0
import type { RouteRecordRaw } from "vue-router";

// Every page is imported where its route is, as a function, so its code is fetched when it is first visited.
//
// What opens over a list (a request over the activity, a product over the products) is a route of its own under the
// list's, so that it has an address to share and Back closes it. The list's page draws it in its own RouterView.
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
    path: "/activity",
    component: () => import("@/features/activity/ActivityView.vue"),
    meta: { title: "Activity", nav: "activity" },
    children: [
      { path: "", name: "activity", component: { render: () => null } },
      {
        path: ":id(\\d+)",
        name: "request",
        component: () => import("@/features/activity/RequestView.vue"),
        meta: { title: "Request" },
      },
    ],
  },
  {
    path: "/products",
    component: () => import("@/features/products/ProductsView.vue"),
    meta: { title: "Products", nav: "products" },
    children: [
      { path: "", name: "products", component: { render: () => null } },
      {
        path: ":sku",
        name: "product",
        component: () => import("@/features/products/ProductView.vue"),
        meta: { title: "Product" },
      },
    ],
  },
  {
    path: "/connect",
    component: () => import("@/features/connect/ConnectView.vue"),
    meta: { title: "Connect a machine", nav: "connect" },
    children: [
      { path: "", name: "connect", component: () => import("@/features/connect/ConnectScriptView.vue") },
      {
        path: "windows",
        name: "connect-windows",
        component: () => import("@/features/connect/ConnectWindowsView.vue"),
      },
      { path: "office", name: "connect-office", component: () => import("@/features/connect/ConnectOfficeView.vue") },
      { path: "dns", name: "connect-dns", component: () => import("@/features/connect/ConnectDnsView.vue") },
      {
        path: "trouble",
        name: "connect-trouble",
        component: () => import("@/features/connect/ConnectTroubleView.vue"),
      },
    ],
  },
  {
    path: "/settings",
    component: () => import("@/features/settings/SettingsView.vue"),
    meta: { title: "Settings", nav: "settings" },
    children: [
      { path: "", name: "settings", component: () => import("@/features/settings/ServerSettingsView.vue") },
      { path: "data", name: "settings-data", component: () => import("@/features/settings/DataSettingsView.vue") },
    ],
  },
  {
    path: "/:pathMatch(.*)*",
    name: "not-found",
    component: () => import("@/views/NotFoundView.vue"),
    meta: { title: "Page not found" },
  },
];
