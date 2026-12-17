// SPDX-License-Identifier: Apache-2.0
// Connect's call: a look at the DNS record that lets machines find Activate on their own.
import { call } from "@/api/http";

export interface DnsRecord {
  target: string;
  port: number;
  priority: number;
  weight: number;
  // activate is true when the target is Activate, at the address and port machines are told.
  activate: boolean;
}

// DnsCheck is what the look found. domain is empty when none is set on Settings › Server, and nothing was looked up.
// found says the record exists, and leads that one of its targets is Activate. problem says why the lookup could not
// say either way.
export interface DnsCheck {
  domain: string;
  name: string;
  found: boolean;
  leads: boolean;
  records: DnsRecord[];
  problem: string;
  checked_at: string;
}

export function checkDns(): Promise<DnsCheck> {
  return call<DnsCheck>("GET", "/connect/dns");
}

// The script every machine runs, on this interface's own address, as it is fetched from a machine.
export const SCRIPT_PATH = "/activate.ps1";
