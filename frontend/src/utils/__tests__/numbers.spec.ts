// SPDX-License-Identifier: Apache-2.0
import { describe, expect, it } from "vitest";

import { bytes, num, plural } from "@/utils/numbers";

describe("num", () => {
  it("separates thousands", () => {
    expect([num(0), num(999), num(1204), num(1_234_567)]).toEqual(["0", "999", "1,204", "1,234,567"]);
  });
});

describe("plural", () => {
  it.each([
    [1, "machine", undefined, "1 machine"],
    [0, "machine", undefined, "0 machines"],
    [2, "machine", undefined, "2 machines"],
    [1, "machine needs", "machines need", "1 machine needs"],
    [3, "machine needs", "machines need", "3 machines need"],
    [1204, "request", undefined, "1,204 requests"],
  ])("writes %d %s", (n, one, many, want) => {
    expect(plural(n, one, many)).toBe(want);
  });
});

describe("bytes", () => {
  it.each([
    [1, "1 byte"],
    [812, "812 bytes"],
    [1024, "1 KB"],
    [41 * 1024, "41 KB"],
    [2.34 * 1024 * 1024, "2.3 MB"],
    [12.6 * 1024 * 1024, "13 MB"],
    [3 * 1024 ** 4, "3 TB"],
  ])("writes %d as %s", (n, want) => {
    expect(bytes(n)).toBe(want.replace(" ", "\u00a0"));
  });
});
