// SPDX-License-Identifier: Apache-2.0
import { plural } from "@/utils/numbers";

// minutes says an interval a machine was told, which the protocol counts in minutes, in the largest unit it is a whole
// number of: 10080 is "7 days", 120 is "2 hours".
export function minutes(n: number): string {
  if (n > 0 && n % 1440 === 0) {
    return plural(n / 1440, "day");
  }
  if (n > 0 && n % 60 === 0) {
    return plural(n / 60, "hour");
  }
  return plural(n, "minute");
}

// elapsed says how long an answer took, from microseconds: "under 1 ms", "3 ms".
export function elapsed(us: number): string {
  return us < 1000 ? "under 1 ms" : `${Math.round(us / 1000).toLocaleString("en-US")} ms`;
}

// clientCount says the count of clients a machine was told, against the count its product needs: twice what it needs
// is what Activate reports unless told otherwise.
export function clientCount(count: number, needed: number): string {
  if (needed > 0 && count === needed * 2) {
    return `${count}, twice what it needs`;
  }
  if (needed > 0 && count === needed + 1) {
    return `${count}, one more than it needs`;
  }
  if (needed > 0 && count < needed) {
    return `${count}, fewer than the ${needed} it needs`;
  }
  return String(count);
}
