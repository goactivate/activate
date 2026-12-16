// SPDX-License-Identifier: Apache-2.0
// What the API sends that more than one part of the interface reads: a product, a machine, a request, and the counts
// the bar and the pages share. They follow the server's api/v1/views, whose JSON names they keep. Times are RFC 3339
// strings, as the server writes them.

// Family is what a product is: Windows, Windows Server or Office.
export type Family = "windows" | "server" | "office";

// Product names a product: what a machine activated, or asked to. A product the server's list does not have is still
// answered, named by its SKU ID, and is not known.
export interface Product {
  sku_id: string;
  name: string;
  family: Family;
  known: boolean;
}

// State is how long since a machine last asked: active (14 days or less), quiet (until 180 days), or lapsed.
export type State = "active" | "quiet" | "lapsed";

// Result is what came of a request: activated (a machine's first), renewed, answered with its clock too far off, or a
// connection that was not a KMS request at all.
export type Result = "activated" | "renewed" | "clock" | "notkms";

export interface MachineProduct extends Product {
  protocol: string;
  licence: string;
  epid: string;
  requests: number;
  first_seen: string;
  last_seen: string;
  good_until: string;
}

export interface Machine {
  id: number;
  name: string;
  address: string;
  cmid: string;
  note: string;
  state: State;
  // clock_off is true when its latest request came with a clock more than four hours from the server's, and clock_skew
  // says how far, in seconds: negative when the machine's clock is behind.
  clock_off: boolean;
  clock_skew: number;
  requests: number;
  first_seen: string;
  last_seen: string;
  good_until: string;
  products: MachineProduct[];
}

export interface Request {
  id: number;
  at: string;
  address: string;
  // machine_name is empty for a connection that was not a KMS request, and has_machine says whether its machine is kept,
  // so that its name can lead to the machine's page.
  machine_name: string;
  has_machine: boolean;
  // product is null for a connection that was not a KMS request.
  product: Product | null;
  protocol: string;
  result: Result;
  // client_time is the time the machine's clock said when it asked, shown beside a clock that was off; null for a
  // connection that was not a KMS request.
  client_time: string | null;
}

// Counts are how many machines there are, by state. look is those that need a look (quiet, lapsed, or a clock off),
// which is the number beside Machines in the bar.
export interface Counts {
  machines: number;
  active: number;
  quiet: number;
  lapsed: number;
  clock_off: number;
  look: number;
  office: number;
  products: number;
  new_week: number;
}

export interface RequestCounts {
  all: number;
  windows: number;
  office: number;
  problems: number;
  today: number;
  today_windows: number;
  today_office: number;
}

// Page is one page of a list too long to send whole.
export interface Page<T> {
  items: T[];
  total: number;
  limit: number;
  offset: number;
}

// Items is a list sent whole.
export interface Items<T> {
  items: T[];
}
