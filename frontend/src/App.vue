<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { onErrorCaptured } from "vue";
import { RouterView, useRouter } from "vue-router";

import AppBar from "@/components/AppBar.vue";
import AppBroken from "@/components/AppBroken.vue";
import AppLostTouch from "@/components/AppLostTouch.vue";
import AppToasts from "@/components/AppToasts.vue";
import { useTabTitle } from "@/composables/useTabTitle";
import { useServerStore } from "@/stores/server";
import { useTroubleStore } from "@/stores/trouble";

// The frame round every page: the skip link, the bar across the top, the page, and the notices. A page Activate could
// not show is said in place of all of it, on a page of its own (AppBroken), and leaving it for another address mends it.
const server = useServerStore();
const trouble = useTroubleStore();
const router = useRouter();
useTabTitle();

router.afterEach((to, from) => {
  if (to.fullPath !== from.fullPath) {
    trouble.mend();
  }
});

// A page that fails as it is drawn is broken too, with no request to look for: the browser's console has what went
// wrong, which unexpectedErrors also writes there.
onErrorCaptured((error) => {
  console.error("Activate: a page failed as it was drawn", error);
  trouble.breaks("");
  return false;
});
</script>

<template>
  <AppBroken v-if="trouble.broken" :request-id="trouble.broken.requestId" />
  <template v-else>
    <!-- The first thing a keyboard reaches, so that nothing has to be tabbed through to get to the page. -->
    <a class="visually-hidden-focusable ac-skip" href="#main">Skip to the page</a>
    <div class="ac-app">
      <AppBar />
      <main id="main" class="ac-content" tabindex="-1">
        <AppLostTouch />
        <div :class="{ 'ac-stale': server.lost }">
          <RouterView />
        </div>
      </main>
    </div>
  </template>
  <AppToasts />
</template>
