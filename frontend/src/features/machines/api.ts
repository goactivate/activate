// SPDX-License-Identifier: Apache-2.0
// The machines' calls: the list, one machine, its note, and forgetting.
import { apiURL, call, query } from "@/api/http";
import type { Machine, Page, Request } from "@/api/types";

// Which machines a list shows (show: "" for all, office, look), what it searches for, in what order (sort: "" for the
// last seen first, oldest, name, address), and the product they have, by SKU ID, if only those.
export interface MachineFilter {
  show: string;
  q: string;
  sort: string;
  product?: string;
}

export function listMachines(f: MachineFilter, limit: number, offset: number): Promise<Page<Machine>> {
  return call<Page<Machine>>(
    "GET",
    `/machines${query({ show: f.show, q: f.q, sort: f.sort, product: f.product, limit, offset })}`,
  );
}

// machinesCSV is the address of the list as a CSV file, filtered as the page is, for the browser to save.
export function machinesCSV(f: MachineFilter): string {
  return apiURL(`/machines.csv${query({ show: f.show, q: f.q, sort: f.sort, product: f.product })}`);
}

// MachineDetail is a machine, with its requests of the last 30 days, the newest first.
export interface MachineDetail extends Machine {
  history: Request[];
}

const path = (name: string): string => `/machines/${encodeURIComponent(name)}`;

export function getMachine(name: string): Promise<MachineDetail> {
  return call<MachineDetail>("GET", path(name));
}

export function setNote(name: string, note: string): Promise<void> {
  return call<void>("PUT", `${path(name)}/note`, { note });
}

export function forgetMachine(name: string): Promise<void> {
  return call<void>("DELETE", path(name));
}

export function forgetMachines(ids: number[]): Promise<{ forgotten: number }> {
  return call<{ forgotten: number }>("POST", "/machines/forget", { ids });
}
