// SPDX-License-Identifier: Apache-2.0
import { describe, expect, it } from "vitest";

import { matches, type CatalogProduct } from "@/features/products/api";

const pro: CatalogProduct = {
  sku_id: "2de67392-b7a7-462a-b1ca-108dd189f588",
  name: "Windows 10/11 Pro",
  family: "windows",
  group: "Windows 10 and 11",
  key: "W269N-WFGWX-YVC9B-4J6C9-T83GX",
  clients_needed: 25,
  reported: 50,
  protocol: "v6",
  current: true,
  machines: 3,
};

describe("matches", () => {
  it.each([
    ["pro", true],
    ["Windows Pro", true],
    ["11 pro", true],
    ["W269N", true],
    ["w269n-wfgwx", true],
    ["windows 10 and 11", true],
    ["enterprise", false],
    ["pro enterprise", false],
    ["", true],
    ["   ", true],
  ])("a search for %j finds it: %s", (search, want) => {
    expect(matches(pro, search)).toBe(want);
  });
});
