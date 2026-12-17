// SPDX-License-Identifier: Apache-2.0
// The settings' calls, and the data's: what Activate keeps, a copy of it, and starting over. Everything saved here
// applies to the next request, with no restart.
import { apiURL, call } from "@/api/http";

// ServerSettings is Settings › Server's form, and what saving it sends. client_count is 0 for always enough, and
// otherwise the count reported, whatever is asked.
export interface ServerSettings {
  address: string;
  port: number;
  domain: string;
  lcid: number;
  renewal_days: number;
  retry_hours: number;
  client_count: number;
}

export interface Identity {
  epid_windows: string;
  epid_office: string;
  epid_office2010: string;
  hwid: string;
}

// DataSettings is Settings › Data's form. forget_machines is never, lapsed or year.
export interface DataSettings {
  keep_requests_days: number;
  forget_machines: string;
}

export interface Settings {
  server: ServerSettings;
  identity: Identity;
  data: DataSettings;
  choices: {
    languages: { lcid: number; name: string }[];
    keep_requests: number[];
    forget: string[];
  };
  // environment is what Activate was started with, shown and not changed here.
  environment: { name: string; value: string }[];
}

export function getSettings(): Promise<Settings> {
  return call<Settings>("GET", "/settings");
}

export function saveServer(s: ServerSettings): Promise<Settings> {
  return call<Settings>("PUT", "/settings/server", s);
}

export function saveData(d: DataSettings): Promise<Settings> {
  return call<Settings>("PUT", "/settings/data", d);
}

export function newIdentity(): Promise<Settings> {
  return call<Settings>("POST", "/settings/identity");
}

// Kept is how much Activate keeps, and the file it keeps it in.
export interface Kept {
  machines: number;
  requests: number;
  // oldest is when the oldest request kept came; null when there are none.
  oldest: string | null;
  bytes: number;
  file: string;
}

export function getKept(): Promise<Kept> {
  return call<Kept>("GET", "/data");
}

export function startOver(confirm: string): Promise<void> {
  return call<void>("POST", "/data/start-over", { confirm });
}

export const backupURL = apiURL("/data/backup");
export const machinesCSVURL = apiURL("/machines.csv");
export const requestsCSVURL = apiURL("/requests.csv");
