// SPDX-License-Identifier: Apache-2.0
// The activity's calls: the requests, their counts, and one request opened.
import { apiURL, call, query } from "@/api/http";
import type { Page, Request, RequestCounts } from "@/api/types";

// Which requests a list shows (show: "" for all, windows, office, problems), and what it searches for.
export interface RequestFilter {
  show: string;
  q: string;
}

export function listRequests(f: RequestFilter, limit: number, offset: number): Promise<Page<Request>> {
  return call<Page<Request>>("GET", `/requests${query({ show: f.show, q: f.q, limit, offset })}`);
}

// requestsCSV is the address of the list as a CSV file, filtered as the page is, for the browser to save.
export function requestsCSV(f: RequestFilter): string {
  return apiURL(`/requests.csv${query({ show: f.show, q: f.q })}`);
}

// ActivityCounts are the requests kept, by kind, when the oldest of them came, and how long they are kept.
export interface ActivityCounts extends RequestCounts {
  oldest: string | null;
  keep_days: number;
}

export function getRequestCounts(): Promise<ActivityCounts> {
  return call<ActivityCounts>("GET", "/requests/counts");
}

// RequestDetail is one request, opened: what the machine asked, and what Activate answered. A connection that was not a
// KMS request asked nothing and was answered nothing, so all but its time and address are empty.
export interface RequestDetail extends Request {
  cmid: string;
  application: string;
  licence: string;
  clients_needed: number;
  // clock_skew is how far the machine's clock (client_time) was from the server's, in seconds.
  clock_skew: number;
  epid: string;
  client_count: number;
  // The intervals the machine was told, in minutes.
  renewal_interval: number;
  activation_interval: number;
  hwid: string;
  elapsed_us: number;
}

export function getRequest(id: number): Promise<RequestDetail> {
  return call<RequestDetail>("GET", `/requests/${id}`);
}
