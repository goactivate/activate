<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed, ref } from "vue";
import { RouterLink } from "vue-router";

import BaseCard from "@/components/BaseCard.vue";
import CommandBox from "@/components/CommandBox.vue";
import { useLoad } from "@/composables/useLoad";
import { useReach } from "@/composables/useReach";
import EditionPick from "@/features/connect/components/EditionPick.vue";
import GoodToKnow from "@/features/connect/components/GoodToKnow.vue";
import { listProducts } from "@/features/products/api";

// Windows by hand: the commands in order, with the key for the edition chosen and Activate's address filled in. What
// slmgr /dlv lists has the port in it even where the command left it out.
const { address, listed } = useReach();
const products = useLoad(listProducts, { page: true });
void products.load();

const sku = ref("");
const chosen = computed(() => products.data.value?.items.find((p) => p.sku_id === sku.value) ?? null);
</script>

<template>
  <div v-if="products.error.value && !products.data.value" class="alert alert-danger" role="alert">
    {{ products.error.value }}
  </div>
  <div v-if="products.data.value" class="row g-4">
    <div class="col-lg-8">
      <BaseCard>
        <EditionPick
          v-model="sku"
          label="The machine's edition"
          :products="products.data.value.items"
          :families="['windows', 'server']"
          :preferred="(p) => p.name === 'Windows 10/11 Pro'"
        />
        <ol v-if="chosen" class="ac-steps mt-4">
          <li>
            <h3>Install the client key for its edition</h3>
            <p>A volume edition installs with it already; anything else needs it once.</p>
            <CommandBox :lines="[`slmgr /ipk ${chosen.key}`]" />
          </li>
          <li>
            <h3>Point it at Activate</h3>
            <CommandBox :lines="[`slmgr /skms {${address}}`]" />
          </li>
          <li>
            <h3>Activate it now</h3>
            <p>Otherwise it asks on its own within two hours.</p>
            <CommandBox :lines="['slmgr /ato']" />
          </li>
          <li>
            <h3>Check</h3>
            <p>
              The window lists <b>Registered KMS machine name</b> as <code class="ac-mono">{{ listed }}</code>, and
              <b>Volume activation expiration</b> as 180 days.
            </p>
            <CommandBox :lines="['slmgr /dlv']" />
          </li>
        </ol>
      </BaseCard>
    </div>
    <div class="col-lg-4">
      <GoodToKnow>
        <li>Run these in a command prompt or PowerShell opened as administrator.</li>
        <li>Not sure of the edition? <code class="ac-mono">slmgr /dli</code> names it.</li>
        <li>
          The machine shows up on <RouterLink :to="{ name: 'machines' }">Machines</RouterLink> the moment it asks.
        </li>
      </GoodToKnow>
    </div>
  </div>
</template>
