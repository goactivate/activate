<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed, ref } from "vue";
import { RouterLink } from "vue-router";

import BaseCard from "@/components/BaseCard.vue";
import CommandBox from "@/components/CommandBox.vue";
import { useLoad } from "@/composables/useLoad";
import { useReach } from "@/composables/useReach";
import { useTime } from "@/composables/useTime";
import { checkDns } from "@/features/connect/api";
import GoodToKnow from "@/features/connect/components/GoodToKnow.vue";

// Found by DNS: the one record that lets every machine in a domain find Activate on its own, written for the DNS
// servers networks use, and looked up by Activate itself to say whether it is there and leads here.
const { host, port, domain } = useReach();
const { ago } = useTime();

const check = useLoad(checkDns);
void check.load();
const checking = ref(false);
async function again(): Promise<void> {
  checking.value = true;
  await check.load();
  checking.value = false;
}

const c = computed(() => check.data.value);
// The record is written for the domain set, or for a stand-in until one is.
const zone = computed(() => domain.value || "example.lan");
const name = computed(() => `_vlmcs._tcp.${zone.value}`);
// The record, as each kind of DNS server takes it.
const zoneFile = computed(() => `${name.value}.  3600  IN  SRV  0 0 ${port.value} ${host.value}.`);
const windowsDns = computed(
  () =>
    `Add-DnsServerResourceRecord -Srv -ZoneName "${zone.value}" -Name "_vlmcs._tcp" -DomainName "${host.value}" -Priority 0 -Weight 0 -Port ${port.value}`,
);
const dnsmasq = computed(() => `srv-host=${name.value},${host.value},${port.value},0,0`);
// A service record names a host by its name: an address will not do.
const isAddress = computed(() => /^[\d.]+$/.test(host.value) || host.value.includes(":"));
const elsewhere = computed(() =>
  (c.value?.records ?? [])
    .filter((r) => !r.activate)
    .map((r) => `${r.target}:${r.port}`)
    .join(", "),
);
</script>

<template>
  <div v-if="c && !c.domain" class="alert alert-info d-flex flex-wrap gap-3 align-items-start" role="status">
    <i class="bi bi-info-circle-fill flex-none mt-1" aria-hidden="true"></i>
    <div class="ac-alert-text">
      <b>No domain is set.</b> Set the DNS domain machines are in on
      <RouterLink :to="{ name: 'settings' }">Settings</RouterLink>, and the records here are written for it, and
      checked.
    </div>
  </div>
  <div
    v-else-if="c"
    class="alert d-flex flex-wrap gap-3 align-items-start"
    :class="c.problem ? 'alert-secondary' : c.leads ? 'alert-success' : 'alert-warning'"
    role="status"
  >
    <i
      class="bi flex-none mt-1"
      :class="c.problem ? 'bi-question-circle-fill' : c.leads ? 'bi-check-circle-fill' : 'bi-exclamation-triangle-fill'"
      aria-hidden="true"
    ></i>
    <div class="ac-alert-text">
      <template v-if="c.problem"
        ><b>Activate couldn't look.</b> {{ c.problem }}. It may be that this server can't reach the network's
        DNS.</template
      >
      <template v-else-if="c.leads"
        ><b>The record is there, and leads here.</b> Activate looked up <code class="ac-mono">{{ c.name }}</code>
        {{ ago(c.checked_at) }}.<template v-if="elsewhere">
          It also names {{ elsewhere }}: machines pick between them, so take that out.</template
        ></template
      >
      <template v-else-if="c.found"
        ><b>The record is there, but doesn't lead here.</b> <code class="ac-mono">{{ c.name }}</code> names
        {{ elsewhere }}. Change it to the record below.</template
      >
      <template v-else
        ><b>No record yet.</b> Activate looked up <code class="ac-mono">{{ c.name }}</code> {{ ago(c.checked_at) }} and
        found nothing.</template
      >
    </div>
    <button
      type="button"
      class="btn btn-sm btn-outline-secondary d-inline-flex align-items-center gap-2"
      :disabled="checking"
      @click="again"
    >
      <i class="bi bi-arrow-repeat" aria-hidden="true"></i>Check again
    </button>
  </div>
  <div v-else-if="check.error.value" class="alert alert-danger" role="alert">{{ check.error.value }}</div>

  <div class="row g-4">
    <div class="col-lg-8">
      <BaseCard>
        <p>
          With one DNS record, every machine in <code class="ac-mono">{{ zone }}</code> finds Activate on its own: no
          <code class="ac-mono">/skms</code> on each. Windows looks for a service record named
          <code class="ac-mono">_vlmcs._tcp</code> in its domain. Add it in whichever DNS server the network uses.
        </p>
        <div v-if="isAddress" class="alert alert-warning small" role="note">
          A service record names a host by its DNS name, and Activate's address is set as
          <code class="ac-mono">{{ host }}</code>. Give it a name on
          <RouterLink :to="{ name: 'settings' }">Settings</RouterLink> first.
        </div>
        <div class="mb-3">
          <CommandBox label="In a zone file (BIND, and most DNS servers)" :lines="[zoneFile]" />
        </div>
        <div class="mb-3">
          <CommandBox label="On a Windows DNS server, in PowerShell" :lines="[windowsDns]" />
        </div>
        <div class="mb-3">
          <CommandBox label="In dnsmasq, or Pi-hole" :lines="[dnsmasq]" />
        </div>
        <h3 class="h6 mt-4">Then, on a machine</h3>
        <div class="mb-3">
          <CommandBox label="See the record" :lines="[`nslookup -type=srv ${name}`]" />
        </div>
        <CommandBox label="Let a machine given an address with /skms use DNS again" :lines="['slmgr /ckms']" />
      </BaseCard>
    </div>
    <div class="col-lg-4">
      <GoodToKnow>
        <li>
          The domain is the one machines are in<template v-if="domain"
            >: <code class="ac-mono">{{ domain }}</code></template
          >, from <RouterLink :to="{ name: 'settings' }">Settings</RouterLink>.
        </li>
        <li>Office finds the same record.</li>
        <li>If another KMS server is in the record already, machines pick between them. Take it out.</li>
      </GoodToKnow>
    </div>
  </div>
</template>
