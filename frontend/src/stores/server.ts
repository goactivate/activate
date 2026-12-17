// SPDX-License-Identifier: Apache-2.0
// How Activate stands, as every page shows it: whether it is answering machines and on what address, its counts for the
// bar, and the zone it keeps its calendar in. It is read when the interface starts, every 15 seconds after that while
// the tab is in sight, and whenever the server says something happened.
//
// The server says so on an event stream (GET /api/v1/events): a request on the KMS port, or a change made from another
// browser. The store counts each kind as it comes, and a page that shows that kind of thing watches its count and reads
// again (useLive). The browser opens the stream again on its own when it drops, five seconds later as the server asks;
// until it is back, Activate is lost, which every page says, and once it is back everything is read again.

import { acceptHMRUpdate, defineStore } from "pinia";
import { computed, ref } from "vue";

import { ApiError, apiURL, call } from "@/api/http";
import type { Counts } from "@/api/types";
import type { Clock } from "@/utils/time";

// ServerStatus is GET /api/v1/server.
export interface ServerStatus {
  answering: boolean;
  // listen is where the KMS port is (KMS_ADDR), and port that port alone.
  listen: string;
  port: number;
  // since is when it last started answering, or stopped.
  since: string;
  // problem says, in words, why it is not answering, and port_taken whether that is another program on the port.
  problem: string;
  port_taken: boolean;
  version: string;
  started: string;
  // time_zone is the zone the server counts its days in, or "" for the browser's.
  time_zone: string;
  last_request: string | null;
  // reach is the address machines reach Activate by, as Settings › Server sets it.
  reach: { address: string; port: number; domain: string };
  counts: Counts;
}

// How often the status is read while the tab is in sight, and how often the time the pages count from moves on.
const EVERY = 15_000;

export const useServerStore = defineStore("server", () => {
  const status = ref<ServerStatus | null>(null);
  // lost is true while Activate cannot be reached, and heardAt is when it last answered.
  const lost = ref(false);
  const heardAt = ref<Date | null>(null);
  // now is the time the pages count from ("12 min ago"), moved on every 15 seconds.
  const now = ref(new Date());
  // How many requests and changes the stream has told of, and how many times Activate has come back after being lost.
  const requests = ref(0);
  const changes = ref(0);
  const returns = ref(0);

  const zone = computed(() => status.value?.time_zone ?? "");
  const clock = computed<Clock>(() => ({ now: now.value, zone: zone.value }));

  let stream: EventSource | null = null;
  let reading: Promise<void> | null = null;
  let again = false;

  function heard(): void {
    heardAt.value = new Date();
    if (lost.value) {
      lost.value = false;
      returns.value++;
    }
  }

  // load reads the status. A read asked for while one is under way is made once that one is done, so a burst of
  // events reads twice at most.
  function load(): Promise<void> {
    if (reading) {
      again = true;
      return reading;
    }
    reading = (async () => {
      try {
        status.value = await call<ServerStatus>("GET", "/server");
        heard();
      } catch (e) {
        // A refusal is an answer: Activate is there. Only no answer at all is being lost.
        if (e instanceof ApiError) {
          heard();
        } else {
          lost.value = true;
        }
      } finally {
        reading = null;
        if (again) {
          again = false;
          void load();
        }
      }
    })();
    return reading;
  }

  function listen(): void {
    stream?.close();
    stream = new EventSource(apiURL("/events"));
    stream.addEventListener("open", () => {
      heard();
      void load();
    });
    stream.addEventListener("request", () => {
      requests.value++;
      void load();
    });
    stream.addEventListener("changed", () => {
      changes.value++;
      void load();
    });
    // The stream dropped: the browser opens it again on its own. Whether Activate is really gone is for a read to say,
    // because a stream also drops when a proxy between them times it out.
    stream.addEventListener("error", () => void load());
  }

  // start reads the status and listens for what happens, for as long as the page is open.
  function start(): void {
    void load();
    listen();
    window.setInterval(() => {
      now.value = new Date();
      if (!document.hidden) {
        void load();
      }
    }, EVERY);
  }

  // tryNow asks again at once, rather than when the browser next would: the "Try now" of being lost.
  function tryNow(): void {
    listen();
    void load();
  }

  return { status, lost, heardAt, now, zone, clock, requests, changes, returns, load, start, tryNow };
});

if (import.meta.hot) {
  import.meta.hot.accept(acceptHMRUpdate(useServerStore, import.meta.hot));
}
