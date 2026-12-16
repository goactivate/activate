// SPDX-License-Identifier: Apache-2.0
import { computed } from "vue";

import { useServerStore } from "@/stores/server";

// The port Windows and Office ask a KMS server on unless they are told another.
const USUAL_PORT = 1688;

// useReach is how machines reach Activate, as every command on the pages writes it: the address set on Settings ›
// Server, or else the one this page was opened on, and the KMS port as machines see it. The script's address is this
// interface's, on the same host, as the one-command line fetches it.
export function useReach() {
  const server = useServerStore();
  const host = computed(() => server.status?.reach.address || window.location.hostname);
  const port = computed(() => server.status?.reach.port || server.status?.port || USUAL_PORT);
  // tellPort says whether a machine is told the port at all: on 1688 it asks there anyway, so a command leaves it out,
  // as people write it.
  const tellPort = computed(() => port.value !== USUAL_PORT);
  const ipv6 = computed(() => host.value.includes(":"));
  // An IPv6 address is written in brackets wherever a port follows it.
  const bracketed = computed(() => (ipv6.value ? `[${host.value}]` : host.value));
  // listed is the host with its port, whatever the port, as Windows lists the KMS server it was told (slmgr /dlv).
  const listed = computed(() => `${bracketed.value}:${port.value}`);
  // address is what a machine is told: the host, and the port only when it has to be. An IPv6 address keeps it, as
  // slmgr takes one only as [address]:port.
  const address = computed(() => (tellPort.value || ipv6.value ? listed.value : host.value));
  const domain = computed(() => server.status?.reach.domain ?? "");
  const web = computed(
    () => `${window.location.protocol}//${bracketed.value}${window.location.port ? `:${window.location.port}` : ""}`,
  );
  const script = computed(() => `${web.value}/activate.ps1`);
  return { host, port, tellPort, address, listed, domain, web, script };
}
