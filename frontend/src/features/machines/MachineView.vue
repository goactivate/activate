<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";

import { isRefusal } from "@/api/http";
import BaseCard from "@/components/BaseCard.vue";
import KeyBox from "@/components/KeyBox.vue";
import PageHead from "@/components/PageHead.vue";
import StatusBadge from "@/components/StatusBadge.vue";
import { useLive } from "@/composables/useLive";
import { useLoad } from "@/composables/useLoad";
import { usePageTitle } from "@/composables/usePageTitle";
import { useTime } from "@/composables/useTime";
import { getMachine } from "@/features/machines/api";
import ForgetOneModal from "@/features/machines/components/ForgetOneModal.vue";
import MachineHistory from "@/features/machines/components/MachineHistory.vue";
import MachineMissing from "@/features/machines/components/MachineMissing.vue";
import MachineProducts from "@/features/machines/components/MachineProducts.vue";
import NoteModal from "@/features/machines/components/NoteModal.vue";
import { useServerStore } from "@/stores/server";
import { num } from "@/utils/numbers";
import { skew } from "@/utils/time";

// Everything known about one machine: its products, how long each stays activated, and every request it made in the
// last 30 days. A note of your own on it, and forgetting it, are its two actions.
const route = useRoute();
const router = useRouter();
const server = useServerStore();
const { ago, date, dateTime } = useTime();

const name = computed(() => String(route.params.name ?? ""));
const machine = useLoad(() => getMachine(name.value), { page: true });
void machine.load();
watch(name, () => void machine.load());
useLive(machine.load);
usePageTitle(name);

const missing = computed(() => isRefusal(machine.failure.value, "not_found"));
const m = computed(() => (missing.value ? null : machine.data.value));
const noting = ref(false);
const forgetting = ref(false);

function forgotten(): void {
  void router.push({ name: "machines" });
}
</script>

<template>
  <MachineMissing v-if="missing" :key="name" :name="name" />
  <div v-else-if="machine.error.value && !server.lost" class="alert alert-danger" role="alert">
    {{ machine.error.value }}
  </div>
  <template v-if="m">
    <PageHead :title="m.name" :crumbs="[{ words: 'Machines', to: { name: 'machines' } }]">
      <template #title
        >{{ m.name }} <span class="align-middle fs-6"><StatusBadge :status="m.clock_off ? 'clock' : m.state" /></span
      ></template>
      <template #sub>
        <template v-if="m.note">{{ m.note }}</template>
        <span v-else class="fst-italic">No note</span>
      </template>
      <template #actions>
        <button
          type="button"
          class="btn btn-outline-secondary d-inline-flex align-items-center gap-2"
          @click="noting = true"
        >
          <i class="bi bi-pencil" aria-hidden="true"></i>{{ m.note ? "Edit note" : "Add a note" }}
        </button>
        <button
          type="button"
          class="btn btn-outline-danger d-inline-flex align-items-center gap-2"
          @click="forgetting = true"
        >
          <i class="bi bi-trash3" aria-hidden="true"></i>Forget
        </button>
      </template>
    </PageHead>

    <div v-if="m.clock_off" class="alert alert-warning d-flex gap-3 align-items-start" role="alert">
      <i class="bi bi-clock flex-none mt-1" aria-hidden="true"></i>
      <div>
        <b>This machine's clock is {{ skew(m.clock_skew) }} the server's.</b> Activate answered it anyway, but
        Microsoft's own KMS hosts refuse a machine whose clock is more than 4 hours off (error <code>0xC004F06C</code>),
        and a clock that far out usually means it isn't keeping time at all. Set its clock right (<code
          >w32tm /resync</code
        >), and its next request shows it in step.
      </div>
    </div>

    <div class="row g-3">
      <div class="col-lg-4">
        <BaseCard head="This machine" class="h-100">
          <dl class="ac-facts one">
            <div>
              <dt>Machine ID</dt>
              <dd><KeyBox :value="m.cmid" what="the machine ID" wrap /></dd>
            </div>
            <div>
              <dt>Address</dt>
              <dd>
                <code class="ac-mono">{{ m.address }}</code>
              </dd>
            </div>
            <div>
              <dt>First seen</dt>
              <dd>{{ date(m.first_seen) }}</dd>
            </div>
            <div>
              <dt>Last seen</dt>
              <dd>
                {{ dateTime(m.last_seen) }} <span class="text-body-secondary">({{ ago(m.last_seen) }})</span>
              </dd>
            </div>
            <div>
              <dt>Requests</dt>
              <dd>{{ num(m.requests) }}</dd>
            </div>
          </dl>
        </BaseCard>
      </div>
      <div class="col-lg-8">
        <BaseCard head="Products" class="h-100">
          <MachineProducts :products="m.products" />
        </BaseCard>
      </div>
    </div>
    <div class="mt-3">
      <BaseCard head="Requests">
        <template #tools>
          <span class="small text-body-secondary">the last 30 days</span>
          <RouterLink :to="{ name: 'activity', query: { q: m.name } }">All activity</RouterLink>
        </template>
        <MachineHistory v-if="m.history.length" :requests="m.history" />
        <p v-else class="text-body-secondary mb-0">None in the last 30 days.</p>
      </BaseCard>
    </div>

    <NoteModal v-model:open="noting" :name="m.name" :note="m.note" @saved="machine.load()" />
    <ForgetOneModal v-model:open="forgetting" :name="m.name" :requests="m.requests" @forgotten="forgotten" />
  </template>
</template>
