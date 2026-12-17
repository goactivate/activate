// SPDX-License-Identifier: Apache-2.0
// The products' call: every product Activate answers for, in the order the page lists them (by family, each version
// newest first, the everyday edition before its special ones), with how many machines here have each.
import { call } from "@/api/http";
import type { Family, Items } from "@/api/types";

export interface CatalogProduct {
  sku_id: string;
  name: string;
  family: Family;
  // group is the activation group, as people say it ("Windows 10 and 11").
  group: string;
  // key is the public KMS client key (GVLK) Microsoft publishes for it.
  key: string;
  // clients_needed is how many machines a real KMS host must have counted before it activates the product, and
  // reported how many Activate says there are, as Settings › Server has it now.
  clients_needed: number;
  reported: number;
  protocol: string;
  // current is false for a version old enough to fold away.
  current: boolean;
  machines: number;
}

export function listProducts(): Promise<Items<CatalogProduct>> {
  return call<Items<CatalogProduct>>("GET", "/products");
}

// matches says whether a product is one a search names: every word of it is in the product's name, group or key, as
// the server's own search has it (products.Catalog.Search).
export function matches(p: CatalogProduct, search: string): boolean {
  const text = `${p.name} ${p.group} ${p.key}`.toLowerCase();
  return search
    .toLowerCase()
    .split(/\s+/)
    .filter(Boolean)
    .every((word) => text.includes(word));
}

export const FAMILIES: { key: Family; words: string }[] = [
  { key: "windows", words: "Windows" },
  { key: "server", words: "Windows Server" },
  { key: "office", words: "Office" },
];
