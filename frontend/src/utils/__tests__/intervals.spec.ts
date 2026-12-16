// SPDX-License-Identifier: Apache-2.0
import { describe, expect, it } from "vitest";

import { clientCount, elapsed, minutes } from "@/utils/intervals";

describe("minutes", () => {
  it.each([
    [10080, "7 days"],
    [1440, "1 day"],
    [120, "2 hours"],
    [60, "1 hour"],
    [90, "90 minutes"],
    [0, "0 minutes"],
  ])("says %d minutes as %s", (n, want) => {
    expect(minutes(n)).toBe(want);
  });
});

describe("elapsed", () => {
  it.each([
    [0, "under 1 ms"],
    [999, "under 1 ms"],
    [1000, "1 ms"],
    [2400, "2 ms"],
    [1_250_000, "1,250 ms"],
  ])("says %d µs as %s", (us, want) => {
    expect(elapsed(us)).toBe(want);
  });
});

describe("clientCount", () => {
  it.each([
    [50, 25, "50, twice what it needs"],
    [26, 25, "26, one more than it needs"],
    [10, 25, "10, fewer than the 25 it needs"],
    [40, 25, "40"],
    [7, 0, "7"],
  ])("says %d reported against %d needed", (count, needed, want) => {
    expect(clientCount(count, needed)).toBe(want);
  });
});
