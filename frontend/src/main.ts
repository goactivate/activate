// SPDX-License-Identifier: Apache-2.0
import { createPinia } from "pinia";
import { createApp } from "vue";

import "@/styles/app.scss";

import App from "@/App.vue";
import { unexpectedErrors } from "@/plugins/unexpectedErrors";
import router from "@/router";
import { useServerStore } from "@/stores/server";
import { useThemeStore } from "@/stores/theme";
import { reloadForANewBuild } from "@/utils/newBuild";

// Pinia is installed before anything uses a store: the colour mode is applied from its store before the page is
// mounted, and the server's state is asked for at once, for the bar every page has. None of Bootstrap's JavaScript is
// loaded yet; each plugin is imported on its own when a page first needs it.
const app = createApp(App).use(createPinia());

useThemeStore().init();
useServerStore().start();
reloadForANewBuild();

app.use(router).use(unexpectedErrors);

// The page is mounted once the router has opened the first address: until then every address is the overview, which
// would be drawn for a moment first. A first address that fails to open is mounted all the same, to say so.
void router
  .isReady()
  .catch(() => undefined)
  .then(() => app.mount("#app"));
