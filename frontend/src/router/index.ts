// SPDX-License-Identifier: Apache-2.0
import { createRouter, createWebHistory } from "vue-router";

import { focusTheContent, scrollBehavior } from "@/router/behaviour";
import { routes } from "@/router/routes";

// History mode rather than hash mode: the Go server answers every path that is not its own with index.html
// (api/ui/ui.go), so an address opened directly, or reloaded, still finds its page.
const router = createRouter({ history: createWebHistory("/"), routes, scrollBehavior });

focusTheContent(router);

export default router;
