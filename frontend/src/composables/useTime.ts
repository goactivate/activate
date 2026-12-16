// SPDX-License-Identifier: Apache-2.0
import { computed } from "vue";

import { useServerStore } from "@/stores/server";
import * as times from "@/utils/time";

// useTime gives a page the ways to say a time (utils/time.ts), in the server's zone and against a now that moves on, so
// that "12 min ago" stays true on a page left open.
export function useTime() {
  const server = useServerStore();
  return {
    date: (t: Date | string) => times.date(t, server.zone),
    shortDate: (t: Date | string) => times.shortDate(t, server.clock),
    time: (t: Date | string) => times.time(t, server.zone),
    dateTime: (t: Date | string) => times.dateTime(t, server.clock),
    ago: (t: Date | string) => times.ago(t, server.clock),
    day: (t: Date | string) => times.day(t, server.zone),
    // today is the server's date, YYYY-MM-DD.
    today: computed(() => times.day(server.now, server.zone)),
    longDay: computed(() => times.longDay(server.clock)),
  };
}
