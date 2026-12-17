<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed } from "vue";

import BaseCard from "@/components/BaseCard.vue";
import CommandBox from "@/components/CommandBox.vue";
import { useLoad } from "@/composables/useLoad";
import { useReach } from "@/composables/useReach";
import { SCRIPT_PATH } from "@/features/connect/api";
import { getSettings } from "@/features/settings/api";

// One command, run on the machine as administrator: a PowerShell script Activate serves, filled in with its address and
// every product's key, which finds what the machine runs, installs the right keys, points it here and activates it.
const { address, script } = useReach();
const run = computed(() => `irm ${script.value} | iex`);
const fromPrompt = computed(() => `powershell -ep bypass -c "irm ${script.value} | iex"`);

// What the script prints ends with how often each product renews, as Settings › Server has it.
const settings = useLoad(getSettings);
void settings.load();
const renewal = computed(() => settings.data.value?.server.renewal_days ?? 7);
</script>

<template>
  <div class="row g-4">
    <div class="col-lg-7">
      <BaseCard>
        <ol class="ac-steps">
          <li>
            <h3>Open PowerShell as administrator</h3>
            <p>On the machine to activate.</p>
          </li>
          <li>
            <h3>Run this</h3>
            <CommandBox :lines="[run]" />
          </li>
          <li>
            <h3>Read what it did</h3>
            <pre class="ac-out" aria-label="What the script prints">
Activate at {{ address }}
Windows 10/11 Pro                   activated
Office LTSC Professional Plus 2021  activated
Done. Each renews every {{ renewal }} days.</pre>
          </li>
        </ol>
      </BaseCard>
    </div>
    <div class="col-lg-5">
      <BaseCard>
        <h2 class="h6 fw-semibold">What it does</h2>
        <ul class="small text-body-secondary ps-3 ac-know">
          <li>Finds the Windows edition, and any volume Office, Visio and Project.</li>
          <li>Installs each one's client key, from Activate's own list.</li>
          <li>
            Points each at <code class="ac-mono">{{ address }}</code> and activates it.
          </li>
          <li>Changes nothing else, and is safe to run again.</li>
        </ul>
        <div class="d-flex flex-wrap gap-2">
          <a
            class="btn btn-sm btn-outline-secondary d-inline-flex align-items-center gap-2"
            :href="SCRIPT_PATH"
            target="_blank"
            rel="noopener"
            ><i class="bi bi-file-earmark-code" aria-hidden="true"></i>Read the script</a
          >
          <a
            class="btn btn-sm btn-outline-secondary d-inline-flex align-items-center gap-2"
            :href="SCRIPT_PATH"
            download="activate.ps1"
            ><i class="bi bi-download" aria-hidden="true"></i>Download it</a
          >
        </div>
      </BaseCard>
      <div class="mt-3">
        <BaseCard>
          <h2 class="h6 fw-semibold">From a command prompt</h2>
          <CommandBox :lines="[fromPrompt]" />
        </BaseCard>
      </div>
    </div>
  </div>
</template>
