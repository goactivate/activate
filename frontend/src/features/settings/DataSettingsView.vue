<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed, ref } from "vue";

import { errorMessage } from "@/api/http";
import { useLive } from "@/composables/useLive";
import { useLoad } from "@/composables/useLoad";
import { useTime } from "@/composables/useTime";
import {
  backupURL,
  getKept,
  getSettings,
  machinesCSVURL,
  requestsCSVURL,
  saveData,
  type DataSettings,
} from "@/features/settings/api";
import SettingsSection from "@/features/settings/components/SettingsSection.vue";
import StartOverModal from "@/features/settings/components/StartOverModal.vue";
import { useServerStore } from "@/stores/server";
import { useToastsStore } from "@/stores/toasts";
import { bytes, plural } from "@/utils/numbers";
import { daysBetween } from "@/utils/time";

// What Activate keeps and for how long, taking a copy of it, and starting over. A choice here is saved as it is made:
// there are two, and nothing to weigh them against.
const server = useServerStore();
const toasts = useToastsStore();
const { day, today } = useTime();

const settings = useLoad(getSettings, { page: true });
const kept = useLoad(getKept);
void settings.load();
void kept.load();
useLive(() => Promise.all([settings.load(), kept.load()]));

// How much there is, and how far back the requests go: "21 requests from the last 3 days, and 17 machines: 76 KB in all".
const holds = computed(() => {
  const k = kept.data.value;
  if (!k) return "";
  const machines = plural(k.machines, "machine");
  const size = `${bytes(k.bytes)} in all.`;
  if (!k.oldest) return `${plural(k.requests, "request")} and ${machines}: ${size}`;
  const days = Math.max(1, daysBetween(day(k.oldest), today.value) + 1);
  const since = days === 1 ? "from today" : `from the last ${days} days`;
  return `${plural(k.requests, "request")} ${since}, and ${machines}: ${size}`;
});

const KEEP: Record<number, string> = { 30: "30 days", 90: "90 days", 180: "180 days", 365: "A year" };
const FORGET: Record<string, string> = {
  never: "Never",
  lapsed: "When they lapse, 180 days after their last word",
  year: "A year after their last word",
};

const failed = ref("");
async function choose(change: Partial<DataSettings>): Promise<void> {
  const now = settings.data.value?.data;
  if (!now) {
    return;
  }
  failed.value = "";
  try {
    settings.data.value = await saveData({ ...now, ...change });
    toasts.success("Saved.");
    void kept.load();
  } catch (e) {
    failed.value = errorMessage(e);
    // The select shows what was chosen; what is saved is what it was.
    void settings.load();
  }
}

const backupName = computed(() => `activate-${today.value}.db`);
const starting = ref(false);
function startedOver(): void {
  void kept.load();
  void server.load();
}
</script>

<template>
  <div v-if="settings.error.value && !server.lost && !settings.data.value" class="alert alert-danger" role="alert">
    {{ settings.error.value }}
  </div>
  <div v-if="settings.data.value" class="card">
    <div class="card-body p-4">
      <SettingsSection title="What it keeps">
        <template #help> Requests come and go; machines stay. {{ holds }} </template>
        <div v-if="failed" class="alert alert-danger" role="alert">{{ failed }}</div>
        <div class="mb-3">
          <label class="form-label" for="d-keep">Keep requests for</label>
          <select
            id="d-keep"
            class="form-select"
            style="max-width: 16rem"
            :value="settings.data.value.data.keep_requests_days"
            @change="choose({ keep_requests_days: Number(($event.target as HTMLSelectElement).value) })"
          >
            <option v-for="d in settings.data.value.choices.keep_requests" :key="d" :value="d">
              {{ KEEP[d] ?? plural(d, "day") }}
            </option>
          </select>
          <div class="form-text">
            Older requests are deleted every hour. Machines keep their last request whatever this says.
          </div>
        </div>
        <div class="mb-3">
          <label class="form-label" for="d-forget">Forget machines</label>
          <select
            id="d-forget"
            class="form-select"
            style="max-width: 24rem"
            :value="settings.data.value.data.forget_machines"
            @change="choose({ forget_machines: ($event.target as HTMLSelectElement).value })"
          >
            <option v-for="f in settings.data.value.choices.forget" :key="f" :value="f">{{ FORGET[f] ?? f }}</option>
          </select>
          <div class="form-text">A forgotten machine that asks again is answered as usual, and comes back as new.</div>
        </div>
      </SettingsSection>

      <SettingsSection title="Take a copy">
        <template #help>For a spreadsheet, or to keep somewhere safe.</template>
        <div class="d-flex flex-wrap gap-2 mb-3">
          <a class="btn btn-outline-secondary d-inline-flex align-items-center gap-2" :href="machinesCSVURL" download
            ><i class="bi bi-filetype-csv" aria-hidden="true"></i>Machines as CSV</a
          >
          <a class="btn btn-outline-secondary d-inline-flex align-items-center gap-2" :href="requestsCSVURL" download
            ><i class="bi bi-filetype-csv" aria-hidden="true"></i>Requests as CSV</a
          >
        </div>
        <a class="btn btn-outline-secondary d-inline-flex align-items-center gap-2" :href="backupURL" download
          ><i class="bi bi-download" aria-hidden="true"></i>Back up the database</a
        >
        <div class="form-text">
          A whole copy, taken while Activate runs: <code class="ac-mono">{{ backupName }}</code><template
            v-if="kept.data.value"
            >, {{ bytes(kept.data.value.bytes) }}. To restore it, stop Activate and put it in place of
            <code class="ac-mono">{{ kept.data.value.file }}</code>.</template
          ><template v-else>.</template>
        </div>
      </SettingsSection>

      <SettingsSection title="Start over">
        <template #help>Every machine and every request is deleted. The settings and the identity stay.</template>
        <button
          type="button"
          class="btn btn-outline-danger d-inline-flex align-items-center gap-2"
          @click="starting = true"
        >
          <i class="bi bi-trash3" aria-hidden="true"></i>Start over
        </button>
        <div v-if="kept.data.value && !kept.data.value.machines && !kept.data.value.requests" class="form-text">
          There is nothing to delete yet.
        </div>
      </SettingsSection>
    </div>
  </div>

  <StartOverModal
    v-model:open="starting"
    :machines="kept.data.value?.machines ?? 0"
    :requests="kept.data.value?.requests ?? 0"
    @done="startedOver"
  />
</template>
