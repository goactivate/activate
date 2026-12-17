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

// Office by hand: in Office's own folder, its script ospp.vbs, with the key for the product chosen and Activate's
// address filled in. Office is told the port only when it is not 1688, which it asks on anyway.
const { host, port, tellPort } = useReach();
const products = useLoad(listProducts, { page: true });
void products.load();

// Office 2016 and later are installed in the folder Office16, whatever their year.
const TO_OFFICE = 'cd /d "%ProgramFiles%\\Microsoft Office\\Office16"';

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
          label="The machine's Office"
          :products="products.data.value.items"
          :families="['office']"
          :preferred="(p) => /Professional Plus/.test(p.name)"
        />
        <ol v-if="chosen" class="ac-steps mt-4">
          <li>
            <h3>Go to Office's folder</h3>
            <p>
              Office 2016 and later live in Office16. For 32-bit Office on 64-bit Windows, use
              <code class="ac-mono">%ProgramFiles(x86)%</code>.
            </p>
            <CommandBox :lines="[TO_OFFICE]" />
          </li>
          <li>
            <h3>Install the client key</h3>
            <CommandBox :lines="[`cscript ospp.vbs /inpkey:${chosen.key}`]" />
          </li>
          <li>
            <h3>Point it at Activate</h3>
            <CommandBox
              :lines="[
                `cscript ospp.vbs /sethst:{${host}}`,
                ...(tellPort ? [`cscript ospp.vbs /setprt:{${port}}`] : []),
              ]"
            />
          </li>
          <li>
            <h3>Activate it now</h3>
            <CommandBox :lines="['cscript ospp.vbs /act']" />
          </li>
          <li>
            <h3>Check</h3>
            <p>Each product lists <b>LICENSE STATUS: ---LICENSED---</b>.</p>
            <CommandBox :lines="['cscript ospp.vbs /dstatus']" />
          </li>
        </ol>
      </BaseCard>
    </div>
    <div class="col-lg-4">
      <GoodToKnow>
        <li>
          Only volume Office activates by KMS: LTSC 2021 and 2024, and the volume editions of 2019, 2016 and earlier.
        </li>
        <li>Microsoft 365 and Office bought in a shop activate with Microsoft, never with a KMS server.</li>
        <li>
          Visio and Project each take their own key, from
          <RouterLink :to="{ name: 'products', query: { family: 'office' } }">Products</RouterLink>.
        </li>
      </GoodToKnow>
    </div>
  </div>
</template>
