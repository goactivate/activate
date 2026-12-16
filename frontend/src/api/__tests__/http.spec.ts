// SPDX-License-Identifier: Apache-2.0
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import {
  ApiError,
  INTERNAL,
  UNREACHABLE,
  apiURL,
  call,
  errorMessage,
  isRefusal,
  query,
  refusedField,
  sentence,
} from "@/api/http";

const fetchMock = vi.fn<typeof fetch>();
const json = (body: unknown, status = 200): Response => new Response(JSON.stringify(body), { status });

beforeEach(() => vi.stubGlobal("fetch", fetchMock));
afterEach(() => {
  fetchMock.mockReset();
  vi.unstubAllGlobals();
});

describe("apiURL", () => {
  it("is the address under /api/v1 of what the browser opens itself, with its query", () => {
    expect(apiURL("/machines.csv?show=look")).toBe("/api/v1/machines.csv?show=look");
  });
});

describe("query", () => {
  it.each([
    [
      "writes the parts that have a value, in order",
      { show: "look", q: "sales", page: 2 },
      "?show=look&q=sales&page=2",
    ],
    ["leaves out the empty and the missing", { show: "", q: undefined, limit: 15 }, "?limit=15"],
    ["is nothing when no part has a value", { show: "", q: "" }, ""],
    ["escapes what needs it", { q: "a&b c" }, "?q=a%26b+c"],
  ])("%s", (_, parts, want) => {
    expect(query(parts)).toBe(want);
  });
});

describe("sentence", () => {
  it.each([
    ["the port is a number from 1 to 65535", "The port is a number from 1 to 65535."],
    ['"x y" is not a DNS domain', '"x y" is not a DNS domain.'],
    ["Requests from other sites are not accepted.", "Requests from other sites are not accepted."],
    ["  no machine called PC-01  ", "No machine called PC-01."],
    ["", ""],
  ])("makes %j a sentence", (said, want) => {
    expect(sentence(said)).toBe(want);
  });
});

describe("call", () => {
  it("asks under /api/v1, with the body as JSON, and answers what the server said", async () => {
    fetchMock.mockResolvedValue(json({ forgotten: 2 }));
    const answer = await call<{ forgotten: number }>("POST", "/machines/forget", { ids: [1, 2] });
    expect(answer.forgotten).toBe(2);
    const [url, init] = fetchMock.mock.calls[0] ?? [];
    expect(url).toBe("/api/v1/machines/forget");
    expect(init?.method).toBe("POST");
    expect(init?.body).toBe('{"ids":[1,2]}');
    expect((init?.headers as Record<string, string>)["Content-Type"]).toBe("application/json");
  });

  it("sends no body and no content type when there is nothing to send", async () => {
    fetchMock.mockResolvedValue(json({ items: [] }));
    await call("GET", "/products");
    const init = fetchMock.mock.calls[0]?.[1];
    expect(init?.body).toBeUndefined();
    expect(init?.headers).toEqual({ Accept: "application/json" });
  });

  it("answers nothing to a 204", async () => {
    fetchMock.mockResolvedValue(new Response(null, { status: 204 }));
    await expect(call("DELETE", "/machines/PC-01")).resolves.toBeUndefined();
  });

  it("throws the server's refusal as a sentence, with its code, its details and the request's ID", async () => {
    fetchMock.mockResolvedValue(
      json(
        {
          error: "the port is a number from 1 to 65535",
          code: "validation_failed",
          details: { field: "port" },
          request_id: "req-9",
        },
        422,
      ),
    );
    const refused = await call("PUT", "/settings/server", {}).catch((e: unknown) => e);
    expect(refused).toBeInstanceOf(ApiError);
    const e = refused as ApiError;
    expect([e.status, e.message, e.code, e.requestId]).toEqual([
      422,
      "The port is a number from 1 to 65535.",
      "validation_failed",
      "req-9",
    ]);
    expect(refusedField(e)).toBe("port");
    expect(isRefusal(e, "validation_failed")).toBe(true);
    expect(isRefusal(e, "not_found")).toBe(false);
  });

  it("says a failure of the server's own in words a person can act on, keeping the request's ID", async () => {
    fetchMock.mockResolvedValue(json({ error: "internal error", code: "internal_error", request_id: "req-3" }, 500));
    const e = (await call("GET", "/server").catch((x: unknown) => x)) as ApiError;
    expect([e.message, e.requestId]).toEqual([INTERNAL, "req-3"]);
  });

  it("says the status when the server sent no words", async () => {
    fetchMock.mockResolvedValue(new Response("<html>", { status: 502, statusText: "Bad Gateway" }));
    const e = (await call("GET", "/server").catch((x: unknown) => x)) as ApiError;
    expect(e.message).toBe("502 Bad Gateway.");
  });
});

describe("errorMessage", () => {
  it("is the server's words for a refusal, and that it could not be reached for anything else", () => {
    expect(errorMessage(new ApiError(404, "No machine called PC-01."))).toBe("No machine called PC-01.");
    expect(errorMessage(new TypeError("Failed to fetch"))).toBe(UNREACHABLE);
  });
});

describe("refusedField", () => {
  it("is empty when the server named no field, or it is not a refusal", () => {
    expect(refusedField(new ApiError(422, "No."))).toBe("");
    expect(refusedField(new Error("no"))).toBe("");
  });
});
