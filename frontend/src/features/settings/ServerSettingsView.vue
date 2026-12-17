<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { computed, ref, watch } from "vue";

import { ApiError, errorMessage, refusedField } from "@/api/http";
import KeyBox from "@/components/KeyBox.vue";
import { useLive } from "@/composables/useLive";
import { useLoad } from "@/composables/useLoad";
import { getSettings, saveServer, type ServerSettings, type Settings } from "@/features/settings/api";
import IdentityModal from "@/features/settings/components/IdentityModal.vue";
import SettingsSection from "@/features/settings/components/SettingsSection.vue";
import { useServerStore } from "@/stores/server";
import { useToastsStore } from "@/stores/toasts";
import { plural } from "@/utils/numbers";

// How machines reach Activate, what it tells them it is, and what it tells them to do: a form, saved as one with the
// bar at its foot, which counts what has changed and can undo it. What is saved applies to the next request. What
// comes from the environment is shown, and not changed here.
const server = useServerStore();
const toasts = useToastsStore();

const settings = useLoad(getSettings, { page: true });
void settings.load();
useLive(settings.load, { changes: true });

// The form is a copy of what is saved. While nothing in it has changed it follows what is saved, which another browser
// may change; once something has, it is left as the person has it.
const saved = computed(() => settings.data.value?.server ?? null);
const draft = ref<ServerSettings | null>(null);
const same = (a: ServerSettings, b: ServerSettings): boolean =>
  (Object.keys(a) as (keyof ServerSettings)[]).every((k) => a[k] === b[k]);
watch(saved, (now, before) => {
  if (now && (!draft.value || !before || same(draft.value, before))) {
    draft.value = { ...now };
  }
});

const LABELS: Record<keyof ServerSettings, string> = {
  address: "Address",
  port: "Port",
  domain: "Domain",
  lcid: "Language",
  renewal_days: "Renew every",
  retry_hours: "Retry every",
  client_count: "Clients reported",
};
const changed = computed(() =>
  draft.value && saved.value
    ? (Object.keys(LABELS) as (keyof ServerSettings)[]).filter((k) => draft.value![k] !== saved.value![k])
    : [],
);
const isChanged = (k: keyof ServerSettings): boolean => changed.value.includes(k);

// What a field had before it was changed, as its help says it.
function was(k: keyof ServerSettings): string {
  const v = saved.value?.[k];
  if (k === "client_count") {
    return v === 0 ? "always enough" : String(v);
  }
  if (k === "lcid") {
    return settings.data.value?.choices.languages.find((l) => l.lcid === v)?.name ?? String(v);
  }
  return v === "" ? "nothing" : String(v);
}

// Clients reported is a choice of two, and a number for the second: 0 is always enough. The number last typed is kept
// while always enough is chosen, so that choosing a fixed number again brings it back.
const fixedCount = ref(50);
watch(
  saved,
  (s) => {
    if (s && s.client_count > 0) {
      fixedCount.value = s.client_count;
    }
  },
  { immediate: true },
);
const countMode = computed({
  get: () => (draft.value?.client_count === 0 ? "auto" : "fixed"),
  set: (mode: string) => {
    if (draft.value) {
      draft.value.client_count = mode === "auto" ? 0 : fixedCount.value;
    }
  },
});
function setCount(raw: string): void {
  const n = Math.trunc(Number(raw)) || 0;
  fixedCount.value = n;
  if (draft.value) {
    draft.value.client_count = n;
  }
}

// A number field that is emptied is sent as 0, which the server refuses with words under that field, rather than as
// nothing, which it could only refuse as a malformed request.
function setNumber(k: "port" | "renewal_days" | "retry_hours", raw: string): void {
  if (draft.value) {
    draft.value[k] = Math.trunc(Number(raw)) || 0;
  }
}

const refused = ref<{ field: string; words: string } | null>(null);
const failed = ref("");
const busy = ref(false);
watch(draft, () => (refused.value = null), { deep: true });

async function save(): Promise<void> {
  if (!draft.value || busy.value) {
    return;
  }
  busy.value = true;
  failed.value = "";
  try {
    const s = await saveServer({
      ...draft.value,
      address: draft.value.address.trim(),
      domain: draft.value.domain.trim(),
    });
    settings.data.value = s;
    draft.value = { ...s.server };
    toasts.success("Saved. The next request gets it.");
    // How machines reach Activate is in its status, which every command on the pages is written from.
    void server.load();
  } catch (e) {
    const field = refusedField(e);
    if (field && e instanceof ApiError) {
      refused.value = { field, words: e.message };
    } else {
      failed.value = errorMessage(e);
    }
  } finally {
    busy.value = false;
  }
}

function undo(): void {
  if (saved.value) {
    draft.value = { ...saved.value };
  }
  refused.value = null;
  failed.value = "";
}

const invalid = (field: string): boolean => refused.value?.field === field;
const making = ref(false);
function made(s: Settings): void {
  settings.data.value = s;
}

const DESCRIBE: Record<string, string> = {
  KMS_ADDR: "Where machines are answered",
  ADDR: "Where this interface is served",
  DB_NAME: "The one file Activate keeps",
  LOG_LEVEL: "How much it logs",
  TZ: "The time zone times are shown in",
};
</script>

<template>
  <div v-if="settings.error.value && !server.lost && !settings.data.value" class="alert alert-danger" role="alert">
    {{ settings.error.value }}
  </div>
  <form v-if="draft && settings.data.value" novalidate @submit.prevent="save">
    <div class="card">
      <div class="card-body p-4">
        <SettingsSection title="How machines reach it">
          <template #help>
            The address put into the commands on Connect, the script and the DNS record. It doesn't change where
            Activate listens.
          </template>
          <div class="row g-3">
            <div class="col-sm-8 mb-3">
              <label class="form-label" for="s-address">Address</label>
              <input
                id="s-address"
                v-model="draft.address"
                type="text"
                class="form-control font-monospace"
                :class="{ 'is-changed': isChanged('address'), 'is-invalid': invalid('address') }"
                autocomplete="off"
                spellcheck="false"
                :placeholder="server.status?.reach.address ? '' : 'kms.example.lan'"
              />
              <div v-if="invalid('address')" class="invalid-feedback">{{ refused?.words }}</div>
              <div class="form-text">
                <span v-if="isChanged('address')" class="text-warning-emphasis"
                  >Changed from {{ was("address") }}.</span
                >
                A name or IP address every machine can reach.
              </div>
            </div>
            <div class="col-sm-4 mb-3">
              <label class="form-label" for="s-port">Port</label>
              <input
                id="s-port"
                :value="draft.port"
                type="number"
                min="1"
                max="65535"
                class="form-control font-monospace"
                :class="{ 'is-changed': isChanged('port'), 'is-invalid': invalid('port') }"
                @input="setNumber('port', ($event.target as HTMLInputElement).value)"
              />
              <div v-if="invalid('port')" class="invalid-feedback">{{ refused?.words }}</div>
              <div class="form-text">
                <span v-if="isChanged('port')" class="text-warning-emphasis">Changed from {{ was("port") }}.</span>
                As machines see it.
              </div>
            </div>
          </div>
          <div class="mb-3">
            <label class="form-label" for="s-domain">Domain</label>
            <input
              id="s-domain"
              v-model="draft.domain"
              type="text"
              class="form-control font-monospace"
              :class="{ 'is-changed': isChanged('domain'), 'is-invalid': invalid('domain') }"
              style="max-width: 20rem"
              autocomplete="off"
              spellcheck="false"
            />
            <div v-if="invalid('domain')" class="invalid-feedback">{{ refused?.words }}</div>
            <div class="form-text">
              <span v-if="isChanged('domain')" class="text-warning-emphasis">Changed from {{ was("domain") }}.</span>
              The DNS domain machines are in, for the record on Connect › Found by DNS.
            </div>
          </div>
        </SettingsSection>

        <SettingsSection title="Identity">
          <template #help>
            What Activate tells machines it is: an ePID for each group of products, and a hardware ID. Made on its first
            start and kept, as a real KMS host keeps its own. Machines record it; nothing checks it.
          </template>
          <dl class="ac-rows ac-ids">
            <div>
              <dt>Windows</dt>
              <dd><KeyBox :value="settings.data.value.identity.epid_windows" what="the Windows ePID" wrap /></dd>
            </div>
            <div>
              <dt>Office 2013 and later</dt>
              <dd><KeyBox :value="settings.data.value.identity.epid_office" what="the Office ePID" wrap /></dd>
            </div>
            <div>
              <dt>Office 2010</dt>
              <dd><KeyBox :value="settings.data.value.identity.epid_office2010" what="the Office 2010 ePID" wrap /></dd>
            </div>
            <div>
              <dt>Hardware ID</dt>
              <dd><KeyBox :value="settings.data.value.identity.hwid" what="the hardware ID" wrap /></dd>
            </div>
          </dl>
          <div class="row g-3 mt-1 align-items-end">
            <div class="col-sm-7 mb-3">
              <label class="form-label" for="s-lcid">Language in the ePIDs</label>
              <select
                id="s-lcid"
                v-model.number="draft.lcid"
                class="form-select"
                :class="{ 'is-changed': isChanged('lcid'), 'is-invalid': invalid('lcid') }"
              >
                <option v-for="l in settings.data.value.choices.languages" :key="l.lcid" :value="l.lcid">
                  {{ l.name }} · {{ l.lcid }}
                </option>
              </select>
              <div v-if="invalid('lcid')" class="invalid-feedback">{{ refused?.words }}</div>
              <div v-if="isChanged('lcid')" class="form-text">
                <span class="text-warning-emphasis">Changed from {{ was("lcid") }}.</span> New ePIDs carry it; the ones
                there now keep theirs until a new identity is made.
              </div>
            </div>
            <div class="col-sm-5 mb-3">
              <button
                type="button"
                class="btn btn-outline-secondary d-inline-flex align-items-center gap-2"
                @click="making = true"
              >
                <i class="bi bi-arrow-repeat" aria-hidden="true"></i>Make a new identity
              </button>
            </div>
          </div>
        </SettingsSection>

        <SettingsSection title="What machines are told">
          <template #help>Windows' own defaults. Most networks never change them.</template>
          <div class="row g-3">
            <div class="col-sm-6 mb-3">
              <label class="form-label" for="s-renew">Renew every</label>
              <div class="input-group has-validation" style="max-width: 12rem">
                <input
                  id="s-renew"
                  :value="draft.renewal_days"
                  type="number"
                  min="1"
                  max="30"
                  class="form-control"
                  :class="{ 'is-changed': isChanged('renewal_days'), 'is-invalid': invalid('renewal_days') }"
                  @input="setNumber('renewal_days', ($event.target as HTMLInputElement).value)"
                />
                <span class="input-group-text">days</span>
                <div v-if="invalid('renewal_days')" class="invalid-feedback">{{ refused?.words }}</div>
              </div>
              <div class="form-text">
                <span v-if="isChanged('renewal_days')" class="text-warning-emphasis"
                  >Changed from {{ was("renewal_days") }}.</span
                >
                An active machine asks again after this long, and its 180 days start over.
              </div>
            </div>
            <div class="col-sm-6 mb-3">
              <label class="form-label" for="s-retry">Retry every</label>
              <div class="input-group has-validation" style="max-width: 12rem">
                <input
                  id="s-retry"
                  :value="draft.retry_hours"
                  type="number"
                  min="1"
                  max="720"
                  class="form-control"
                  :class="{ 'is-changed': isChanged('retry_hours'), 'is-invalid': invalid('retry_hours') }"
                  @input="setNumber('retry_hours', ($event.target as HTMLInputElement).value)"
                />
                <span class="input-group-text">hours</span>
                <div v-if="invalid('retry_hours')" class="invalid-feedback">{{ refused?.words }}</div>
              </div>
              <div class="form-text">
                <span v-if="isChanged('retry_hours')" class="text-warning-emphasis"
                  >Changed from {{ was("retry_hours") }}.</span
                >
                A machine that couldn't activate tries again after this long.
              </div>
            </div>
          </div>
          <p id="s-count" class="form-label mb-2">Clients reported</p>
          <div class="ac-choice" role="radiogroup" aria-labelledby="s-count">
            <div class="form-check" :class="{ on: countMode === 'auto' }">
              <input id="c-auto" v-model="countMode" class="form-check-input" type="radio" value="auto" />
              <label class="form-check-label" for="c-auto">Always enough</label>
              <div class="form-text">
                Twice what each product needs: 50 for Windows, 10 for Office and Windows Server. A real host activates
                nothing until it has counted enough machines.
              </div>
            </div>
            <div class="form-check" :class="{ on: countMode === 'fixed' }">
              <input id="c-fixed" v-model="countMode" class="form-check-input" type="radio" value="fixed" />
              <label class="form-check-label" for="c-fixed">A fixed number</label>
              <div class="form-text">Report the same count, whatever is asked.</div>
              <div v-if="countMode === 'fixed'" class="mt-2" style="max-width: 9rem">
                <label class="visually-hidden" for="s-clients">The count reported</label>
                <input
                  id="s-clients"
                  :value="draft.client_count"
                  type="number"
                  min="1"
                  max="10000"
                  class="form-control form-control-sm"
                  :class="{ 'is-changed': isChanged('client_count'), 'is-invalid': invalid('client_count') }"
                  @input="setCount(($event.target as HTMLInputElement).value)"
                />
                <div v-if="invalid('client_count')" class="invalid-feedback">{{ refused?.words }}</div>
              </div>
            </div>
          </div>
          <div v-if="isChanged('client_count')" class="form-text">
            <span class="text-warning-emphasis">Changed from {{ was("client_count") }}.</span>
          </div>
        </SettingsSection>

        <SettingsSection title="From the environment">
          <template #help>
            Set where Activate is started, as in its Docker Compose file. Change one and restart Activate.
          </template>
          <div class="table-responsive">
            <table class="table table-sm ac-table ac-env-table mb-0">
              <tbody>
                <tr v-for="e in settings.data.value.environment" :key="e.name">
                  <th scope="row">
                    <code class="ac-mono">{{ e.name }}</code>
                  </th>
                  <td>
                    <code v-if="e.value" class="ac-mono">{{ e.value }}</code><span v-else class="text-body-secondary"
                      >not set</span
                    >
                  </td>
                  <td class="text-body-secondary">{{ DESCRIBE[e.name] ?? "" }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </SettingsSection>
      </div>
    </div>

    <div v-if="changed.length || failed" class="ac-savebar" role="region" aria-label="Unsaved changes">
      <p>
        <template v-if="failed"
          ><i class="bi bi-exclamation-triangle text-danger" aria-hidden="true"></i> {{ failed }}</template
        >
        <template v-else
          ><i class="bi bi-pencil" aria-hidden="true"></i> {{ plural(changed.length, "change") }}, not saved</template
        >
      </p>
      <button type="button" class="btn btn-outline-secondary" @click="undo">Undo</button>
      <button type="submit" class="btn btn-primary" :disabled="busy || !changed.length">Save</button>
    </div>
  </form>

  <IdentityModal
    v-if="settings.data.value"
    v-model:open="making"
    :renewal-days="settings.data.value.server.renewal_days"
    @made="made"
  />
</template>
