// SPDX-License-Identifier: Apache-2.0
// The overview's calls: what it shows, the server's test of itself, and taking the KMS port again.
import { call } from "@/api/http";
import type { Counts, Items, Product, Request, RequestCounts } from "@/api/types";
import type { ServerStatus } from "@/stores/server";

export interface Overview {
  counts: Counts;
  requests: RequestCounts;
  // newest is the machine seen first most lately, for the figure of new machines; null before any.
  newest: { name: string; first_seen: string } | null;
  // days are the last 30 days, the oldest first and today last, counted in the server's zone.
  days: { date: string; windows: number; office: number }[];
  // clock_off are the machines whose clock is too far off, at most five.
  clock_off: { name: string; clock_skew: number; last_seen: string }[];
  // knocks are the addresses that reached the KMS port in the last 7 days without speaking KMS.
  knocks: { address: string; times: number; first: string; last: string }[];
  // latest are the newest KMS requests.
  latest: Request[];
  // in_use are the products most machines have, most first.
  in_use: (Product & { machines: number })[];
}

export function getOverview(): Promise<Overview> {
  return call<Overview>("GET", "/overview");
}

// TestResult is one exchange of the server's test of itself.
export interface TestResult {
  protocol: string;
  product: string;
  passed: boolean;
  // checked says what was checked of the answer ("Signature checked"), and problem what was wrong with it.
  checked: string;
  problem: string;
  count: number;
  epid: string;
  hwid: string;
  elapsed_us: number;
}

export function runSelfTest(): Promise<Items<TestResult>> {
  return call<Items<TestResult>>("POST", "/server/self-test");
}

// retryPort tries to take the KMS port at once, and returns how the server stands after.
export function retryPort(): Promise<ServerStatus> {
  return call<ServerStatus>("POST", "/server/retry");
}
