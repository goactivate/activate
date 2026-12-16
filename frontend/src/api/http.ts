// SPDX-License-Identifier: Apache-2.0
// How the interface calls Activate's API: one request function, and the error it throws when the server refuses.

// ApiError is a request the server refused, with the reason it gave: the words a person can be shown (message), the
// code the interface decides by (the server's apierr codes, which are API contract), what the server added to it
// (details) and the request's ID, which the server's log can be searched for.
export class ApiError extends Error {
  constructor(
    readonly status: number,
    message: string,
    readonly code = "",
    readonly details: Record<string, unknown> = {},
    readonly requestId = "",
  ) {
    super(message);
  }
}

// Refused is what the server sends when it refuses a request (response.Fail on the Go side).
export interface Refused {
  error?: string;
  code?: string;
  details?: Record<string, unknown>;
  request_id?: string;
}

// What a person is told of a call that got no answer at all: the server restarted, or the network dropped.
export const UNREACHABLE = "Activate didn't answer. It may be restarting, or the network may have dropped.";

// What a person is told of a failure of the server's own (code internal_error): the server keeps what went wrong to its
// log, found by the request's ID, and says only "internal error", which tells a person nothing they can act on.
export const INTERNAL = "Something went wrong inside Activate. Its log has the details.";

// errorMessage is what to tell a person of a call that failed: what the server said when it refused, and that it could
// not be reached when there was no answer.
export function errorMessage(e: unknown): string {
  return e instanceof ApiError ? e.message : UNREACHABLE;
}

// isRefusal says whether e is the server refusing with this code, which is how a page tells a refusal it has words of
// its own for from the rest.
export function isRefusal(e: unknown, code: string): e is ApiError {
  return e instanceof ApiError && e.code === code;
}

// refusedField is the field of a form the server named when it refused what was typed in it (a 422's details.field), so
// that the page can say what went wrong under that field. It is empty when the server named none.
export function refusedField(e: unknown): string {
  return e instanceof ApiError && typeof e.details.field === "string" ? e.details.field : "";
}

// sentence makes what the server said into a sentence: Go's errors begin in lower case and end without a stop ("the port
// is a number from 1 to 65535"), as they are meant to be wrapped in others, and a page shows them alone.
export function sentence(said: string): string {
  const s = said.trim();
  if (!s) {
    return s;
  }
  const capital = s.charAt(0).toUpperCase() + s.slice(1);
  return /[.!?]$/.test(capital) ? capital : `${capital}.`;
}

// refusal is the ApiError for a refused request.
export function refusal(status: number, statusText: string, data: Refused): ApiError {
  return new ApiError(
    status,
    data.code === "internal_error" ? INTERNAL : sentence(data.error || `${status} ${statusText}`),
    data.code ?? "",
    data.details ?? {},
    data.request_id ?? "",
  );
}

// apiURL is the address of what the API serves at path (what follows /api/v1, with its query), for the browser to open
// itself rather than through call(): a CSV or a backup, which it saves as a download.
export function apiURL(path: string): string {
  return `/api/v1${path}`;
}

// query writes the parts of a query that have a value, in the order given, as "?a=1&b=2", or "" when none has.
export function query(parts: Record<string, string | number | undefined>): string {
  const q = new URLSearchParams();
  for (const [key, value] of Object.entries(parts)) {
    if (value !== undefined && value !== "") {
      q.set(key, String(value));
    }
  }
  const s = q.toString();
  return s ? `?${s}` : "";
}

// call makes a request to the API under /api/v1 and returns its JSON, or throws an ApiError with the server's words.
// path is what follows /api/v1, with its query.
export async function call<T>(method: string, path: string, body?: unknown, signal?: AbortSignal): Promise<T> {
  const res = await fetch(apiURL(path), {
    method,
    signal,
    headers:
      body === undefined
        ? { Accept: "application/json" }
        : { Accept: "application/json", "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (res.status === 204) {
    return undefined as T;
  }
  const data = (await res.json().catch(() => ({}))) as Refused;
  if (!res.ok) {
    throw refusal(res.status, res.statusText, data);
  }
  return data as T;
}
