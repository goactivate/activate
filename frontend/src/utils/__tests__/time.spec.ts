// SPDX-License-Identifier: Apache-2.0
import { describe, expect, it } from "vitest";

import { ago, date, dateTime, day, dayDate, daysBetween, longDay, shortDate, skew, span, time } from "@/utils/time";

// The server's clock in these tests: Thursday, December 17, 2026, at 1:52 PM in Chicago (19:52 UTC).
const clock = { now: new Date("2026-12-17T19:52:00Z"), zone: "America/Chicago" };

describe("day", () => {
  it("is the date in the server's zone, not the browser's or UTC's", () => {
    // 3 AM UTC on the 18th is still the 17th in Chicago.
    expect(day("2026-12-18T03:00:00Z", "America/Chicago")).toBe("2026-12-17");
    expect(day("2026-12-18T03:00:00Z", "UTC")).toBe("2026-12-18");
  });
});

describe("daysBetween", () => {
  it("counts calendar days", () => {
    expect([daysBetween("2026-12-16", "2026-12-17"), daysBetween("2026-12-17", "2026-12-17")]).toEqual([1, 0]);
    expect(daysBetween("2026-02-28", "2026-03-01")).toBe(1);
    expect(daysBetween("2026-12-01", "2027-01-01")).toBe(31);
  });
});

describe("dates and times", () => {
  it("says a date, a short date and a time", () => {
    expect(date("2026-12-17T19:52:00Z", clock.zone)).toBe("Dec 17, 2026");
    expect(dayDate("2026-12-17")).toBe("Dec 17, 2026");
    expect(shortDate("2026-06-14T15:00:00Z", clock)).toBe("Jun 14");
    expect(shortDate("2025-06-14T15:00:00Z", clock)).toBe("Jun 14, 2025");
    expect(time("2026-12-17T19:52:00Z", clock.zone)).toBe("1:52 PM");
  });

  it.each([
    ["2026-12-17T15:05:00Z", "Today, 9:05 AM"],
    ["2026-12-16T22:12:00Z", "Yesterday, 4:12 PM"],
    ["2026-12-12T15:30:00Z", "Dec 12, 9:30 AM"],
  ])("says %s as %s", (t, want) => {
    expect(dateTime(t, clock)).toBe(want);
  });

  it("heads the overview with today", () => {
    expect(longDay(clock)).toBe("Thursday, December 17");
  });
});

describe("ago", () => {
  it.each([
    ["2026-12-17T19:51:50Z", "just now"],
    ["2026-12-17T19:55:00Z", "just now"],
    ["2026-12-17T19:40:00Z", "12 min ago"],
    ["2026-12-17T16:52:00Z", "3 h ago"],
    ["2026-12-16T19:52:00Z", "yesterday"],
    ["2026-12-12T19:52:00Z", "5 days ago"],
    ["2026-11-26T19:52:00Z", "3 weeks ago"],
    ["2026-06-20T19:52:00Z", "6 months ago"],
    ["2023-12-17T19:52:00Z", "3 years ago"],
  ])("says %s as %s", (t, want) => {
    expect(ago(t, clock)).toBe(want);
  });
});

describe("span", () => {
  it.each([
    [30_000, "30 seconds"],
    [60_000, "1 minute"],
    [3 * 3_600_000 + 5 * 60_000, "3 hours"],
    [-12 * 86_400_000, "12 days"],
  ])("says %d ms as %s", (ms, want) => {
    expect(span(ms)).toBe(want);
  });
});

describe("skew", () => {
  it.each([
    [-5 * 3600, "5 hours behind"],
    [4 * 3600 + 20 * 60, "4 hours 20 minutes ahead"],
    [3600, "1 hour ahead"],
    [-90, "2 minutes behind"],
    [-3 * 86400, "3 days behind"],
    [0, "0 minutes ahead"],
  ])("says %d seconds as %s", (seconds, want) => {
    expect(skew(seconds)).toBe(want);
  });
});
