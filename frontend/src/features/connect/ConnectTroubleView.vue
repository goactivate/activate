<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { RouterLink } from "vue-router";

import BaseCard from "@/components/BaseCard.vue";
import { useReach } from "@/composables/useReach";

// When it fails: the errors Windows and Office give, what each means, and what to do.
const { address, host, port } = useReach();
</script>

<template>
  <BaseCard flush>
    <table class="table ac-table ac-stack align-middle">
      <thead>
        <tr>
          <th scope="col">Error</th>
          <th scope="col">What it means</th>
          <th scope="col">What to do</th>
        </tr>
      </thead>
      <tbody>
        <tr>
          <td class="ac-cell-wide"><code class="ac-mono text-nowrap">0xC004F074</code></td>
          <td class="ac-cell-wide" data-l="Means">The machine couldn't reach a KMS server.</td>
          <td class="ac-cell-wide" data-l="Do">
            Check that Activate is answering, on the <RouterLink :to="{ name: 'overview' }">Overview</RouterLink>. From
            the machine, <code class="ac-mono">Test-NetConnection {{ host }} -Port {{ port }}</code> must succeed: a
            firewall between them has to let TCP {{ port }} through.
          </td>
        </tr>
        <tr>
          <td class="ac-cell-wide"><code class="ac-mono text-nowrap">0x8007232B</code></td>
          <td class="ac-cell-wide" data-l="Means">No KMS server is set, and DNS has no record of one.</td>
          <td class="ac-cell-wide" data-l="Do">
            Set one with <code class="ac-mono">slmgr /skms {{ address }}</code
            >, or add the <RouterLink :to="{ name: 'connect-dns' }">DNS record</RouterLink>.
          </td>
        </tr>
        <tr>
          <td class="ac-cell-wide"><code class="ac-mono text-nowrap">0xC004F06C</code></td>
          <td class="ac-cell-wide" data-l="Means">
            The machine's clock is more than 4 hours from the KMS server's. Activate answers it anyway; Microsoft's own
            hosts refuse it.
          </td>
          <td class="ac-cell-wide" data-l="Do">
            Set it right with <code class="ac-mono">w32tm /resync</code>, then <code class="ac-mono">slmgr /ato</code>.
            Activate lists these under
            <RouterLink :to="{ name: 'activity', query: { show: 'problems' } }">Activity › Problems</RouterLink>.
          </td>
        </tr>
        <tr>
          <td class="ac-cell-wide">
            <code class="ac-mono text-nowrap">0xC004F050</code><br /><code class="ac-mono text-nowrap">0xC004F069</code>
          </td>
          <td class="ac-cell-wide" data-l="Means">The key doesn't fit the edition.</td>
          <td class="ac-cell-wide" data-l="Do">
            Install the key for its edition, from <RouterLink :to="{ name: 'products' }">Products</RouterLink>.
            <code class="ac-mono">slmgr /dli</code> names the edition.
          </td>
        </tr>
        <tr>
          <td class="ac-cell-wide"><code class="ac-mono text-nowrap">0xC004F038</code></td>
          <td class="ac-cell-wide" data-l="Means">Too few clients were reported.</td>
          <td class="ac-cell-wide" data-l="Do">
            Activate always reports enough, unless <RouterLink :to="{ name: 'settings' }">Settings</RouterLink> fixes
            the number lower.
          </td>
        </tr>
        <tr>
          <td class="ac-cell-wide"><code class="ac-mono text-nowrap">0x80070005</code></td>
          <td class="ac-cell-wide" data-l="Means">Access denied.</td>
          <td class="ac-cell-wide" data-l="Do">Open the command prompt as administrator.</td>
        </tr>
      </tbody>
    </table>
  </BaseCard>
</template>
