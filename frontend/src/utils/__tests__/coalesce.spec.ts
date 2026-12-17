// SPDX-License-Identifier: Apache-2.0
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { coalesce } from "@/utils/coalesce";

beforeEach(() => vi.useFakeTimers());
afterEach(() => vi.useRealTimers());

describe("coalesce", () => {
  it("runs at once, then the calls during the wait as one at its end", () => {
    const fn = vi.fn();
    const c = coalesce(fn, 1000);
    c();
    expect(fn).toHaveBeenCalledTimes(1);
    c();
    c();
    c();
    expect(fn).toHaveBeenCalledTimes(1);
    vi.advanceTimersByTime(1000);
    expect(fn).toHaveBeenCalledTimes(2);
    vi.advanceTimersByTime(5000);
    expect(fn).toHaveBeenCalledTimes(2);
  });

  it("runs at once again once a wait has passed with nothing owed", () => {
    const fn = vi.fn();
    const c = coalesce(fn, 1000);
    c();
    vi.advanceTimersByTime(1000);
    c();
    expect(fn).toHaveBeenCalledTimes(2);
  });

  it("forgets what it owes when cancelled", () => {
    const fn = vi.fn();
    const c = coalesce(fn, 1000);
    c();
    c();
    c.cancel();
    vi.advanceTimersByTime(5000);
    expect(fn).toHaveBeenCalledTimes(1);
  });
});
