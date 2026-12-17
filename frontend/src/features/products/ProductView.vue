<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed, ref } from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";

import BasePanel from "@/components/BasePanel.vue";
import CommandBox from "@/components/CommandBox.vue";
import KeyBox from "@/components/KeyBox.vue";
import { usePageTitle } from "@/composables/usePageTitle";
import { useReach } from "@/composables/useReach";
import { FAMILIES } from "@/features/products/api";
import { useCatalog } from "@/features/products/catalog";
import { plural } from "@/utils/numbers";

// One product, opened beside the list: its client key, its SKU ID, protocol and client count, the machines here that
// have it, and the commands to activate a machine with it, the key and Activate's address filled in. Office is told
// the port only when it is not 1688, which it asks on anyway.
const route = useRoute();
const router = useRouter();
const catalog = useCatalog();
const { address, host, port, tellPort } = useReach();

const sku = computed(() => String(route.params.sku ?? ""));
const p = computed(() => catalog.value?.find((x) => x.sku_id === sku.value) ?? null);
const missing = computed(() => catalog.value !== null && p.value === null);
usePageTitle(computed(() => p.value?.name ?? ""));

const open = ref(true);
const office = computed(() => p.value?.family === "office");
const kicker = computed(() => FAMILIES.find((f) => f.key === p.value?.family)?.words ?? "");

function closed(): void {
  void router.push({ name: "products", query: route.query });
}
</script>

<template>
  <BasePanel v-model:open="open" :kicker="kicker" @closed="closed">
    <template #title>{{ p ? p.name : missing ? "No such product" : "" }}</template>
    <p v-if="missing" class="text-body-secondary">
      Activate's list has no product with the SKU ID <code class="ac-mono">{{ sku }}</code>. A machine that asks for one
      is still answered, and shows the ID in place of a name.
    </p>
    <template v-else-if="p">
      <p class="mb-2 small fw-semibold">Client key</p>
      <div class="ac-big-key"><KeyBox :value="p.key" what="the key" /></div>
      <p class="form-text mt-2">
        The public key Microsoft publishes for this edition. It turns an installed {{ office ? "Office" : "Windows" }}
        into one that asks a KMS server.
      </p>
      <dl class="ac-rows mt-3">
        <div>
          <dt>Group</dt>
          <dd>{{ p.group }}</dd>
        </div>
        <div>
          <dt>SKU ID</dt>
          <dd>
            <code class="ac-mono">{{ p.sku_id }}</code>
          </dd>
        </div>
        <div>
          <dt>Protocol</dt>
          <dd>{{ p.protocol }}</dd>
        </div>
        <div>
          <dt>Clients needed</dt>
          <dd>{{ p.clients_needed }} on a real KMS host. Activate reports {{ p.reported }}.</dd>
        </div>
        <div>
          <dt>Machines</dt>
          <dd>
            <RouterLink v-if="p.machines" :to="{ name: 'machines', query: { product: p.sku_id } }"
              >{{ plural(p.machines, "has", "have") }} it</RouterLink
            >
            <span v-else class="text-body-secondary">None here yet</span>
          </dd>
        </div>
      </dl>
      <h3 class="h6 mt-4">Activate a machine with it</h3>
      <CommandBox
        v-if="office"
        :lines="[
          `cscript ospp.vbs /inpkey:${p.key}`,
          `cscript ospp.vbs /sethst:{${host}}`,
          ...(tellPort ? [`cscript ospp.vbs /setprt:{${port}}`] : []),
          'cscript ospp.vbs /act',
        ]"
        label="In Office's folder, in a command prompt as administrator"
      />
      <CommandBox
        v-else
        :lines="[`slmgr /ipk ${p.key}`, `slmgr /skms {${address}}`, 'slmgr /ato']"
        label="In a command prompt as administrator"
      />
      <p class="small text-body-secondary mt-2 mb-0">
        Or run the <RouterLink :to="{ name: 'connect' }">one command</RouterLink>, which picks the key itself.
      </p>
    </template>
  </BasePanel>
</template>
