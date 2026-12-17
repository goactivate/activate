<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed, ref } from "vue";
import { RouterLink, useRoute } from "vue-router";

import AppMark from "@/components/AppMark.vue";
import ThemeMenu from "@/components/ThemeMenu.vue";
import { useCurrentInView } from "@/composables/useCurrentInView";
import { useReach } from "@/composables/useReach";
import { useServerStore } from "@/stores/server";
import { num } from "@/utils/numbers";

// The bar across the top of every page: the mark, the five places, and at its right whether Activate is answering
// machines and on what address, the colour mode and Settings. Below a laptop's width the places move to a row of their
// own under it, which scrolls sideways if it must.
const route = useRoute();
const server = useServerStore();

const look = computed(() => server.status?.counts.look ?? 0);
const links = computed(() => [
  { nav: "overview", label: "Overview", to: { name: "overview" } },
  { nav: "machines", label: "Machines", to: { name: "machines" }, count: look.value, why: "need a look" },
  { nav: "activity", label: "Activity", to: { name: "activity" } },
  { nav: "products", label: "Products", to: { name: "products" } },
  { nav: "connect", label: "Connect", to: { name: "connect" } },
]);

const nav = ref<HTMLElement | null>(null);
useCurrentInView(nav);

// The address machines reach Activate by, as the commands on Connect write it.
const { address } = useReach();
const down = computed(() => server.status !== null && !server.status.answering);
</script>

<template>
  <header class="ac-bar">
    <RouterLink class="ac-brand" :to="{ name: 'overview' }" aria-label="Activate, overview">
      <AppMark />
      <span>Activate</span>
    </RouterLink>
    <nav ref="nav" class="ac-bar-nav" aria-label="Main">
      <RouterLink v-for="link in links" :key="link.nav" v-slot="{ href, navigate }" :to="link.to" custom>
        <a
          :href="href"
          class="ac-bar-link"
          :aria-current="route.meta.nav === link.nav ? 'page' : undefined"
          @click="navigate"
        >
          {{ link.label }}
          <span v-if="link.count" class="ac-count warn" :title="`${num(link.count)} ${link.why}`">
            {{ num(link.count) }}<span class="visually-hidden">{{ " " }}{{ link.why }}</span>
          </span>
        </a>
      </RouterLink>
    </nav>
    <div class="ac-bar-end">
      <span v-if="down" class="ac-pill">
        <span class="ac-dot danger" aria-hidden="true"></span><b class="text-danger-emphasis">Not answering</b>
      </span>
      <span v-else-if="server.status" class="ac-pill" :title="`Answering machines on ${address}`">
        <span class="ac-dot ok" aria-hidden="true"></span><span class="visually-hidden">Answering on </span>
        <code class="ac-pill-addr">{{ address }}</code>
      </span>
      <ThemeMenu />
      <RouterLink v-slot="{ href, navigate }" :to="{ name: 'settings' }" custom>
        <a
          :href="href"
          class="ac-bar-ic"
          aria-label="Settings"
          title="Settings"
          :aria-current="route.meta.nav === 'settings' ? 'page' : undefined"
          @click="navigate"
        >
          <i class="bi bi-gear" aria-hidden="true"></i>
        </a>
      </RouterLink>
    </div>
  </header>
</template>
