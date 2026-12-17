// SPDX-License-Identifier: Apache-2.0
import { onBeforeUnmount, watch } from "vue";

import { useServerStore } from "@/stores/server";
import { coalesce } from "@/utils/coalesce";

// What a page shows, and so which events make it read again: requests on the KMS port, changes made from another
// browser, or both.
export interface Shows {
  requests?: boolean;
  changes?: boolean;
}

// useLive reads again whenever the server says something the page shows has happened, and when Activate comes back
// after being lost, so that a page left open is never stale. A burst of events is read once a second at most.
export function useLive(read: () => unknown, shows: Shows = { requests: true, changes: true }): void {
  const server = useServerStore();
  const again = coalesce(() => void read(), 1000);
  watch(
    () => [shows.requests ? server.requests : 0, shows.changes ? server.changes : 0, server.returns],
    () => again(),
  );
  onBeforeUnmount(() => again.cancel());
}
