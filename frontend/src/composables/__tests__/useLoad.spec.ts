// SPDX-License-Identifier: Apache-2.0
import { describe, expect, it } from "vitest";

import { ApiError, UNREACHABLE } from "@/api/http";
import { useLoad } from "@/composables/useLoad";
import { useTroubleStore } from "@/stores/trouble";

// A read that is answered when the test says so.
function pending<T>(): { promise: Promise<T>; resolve: (value: T) => void } {
  let resolve!: (value: T) => void;
  const promise = new Promise<T>((res) => {
    resolve = res;
  });
  return { promise, resolve };
}

describe("a read", () => {
  it("has read nothing, and has nothing to say, until it is asked", () => {
    const { data, error, failure } = useLoad(async () => ["PC-01"]);
    expect([data.value, error.value, failure.value]).toEqual([null, "", null]);
  });

  it("keeps what it read", async () => {
    const { data, error, load } = useLoad(async () => ["PC-01", "PC-02"]);
    await load();
    expect([data.value, error.value]).toEqual([["PC-01", "PC-02"], ""]);
  });

  it("says what the server said when it refused, and keeps the refusal to tell one from another", async () => {
    const refused = new ApiError(404, "No machine called PC-09.", "not_found");
    const { data, error, failure, load } = useLoad(async (): Promise<string[]> => {
      throw refused;
    });
    await load();
    expect([data.value, error.value, failure.value]).toEqual([null, "No machine called PC-09.", refused]);
  });

  it("says that the server could not be reached when it was not what refused", async () => {
    const { error, load } = useLoad(async (): Promise<string[]> => {
      throw new TypeError("Failed to fetch");
    });
    await load();
    expect(error.value).toBe(UNREACHABLE);
  });

  it("keeps what it had when a later read fails, and says nothing once one goes well again", async () => {
    let fail = false;
    const { data, error, failure, load } = useLoad(async () => {
      if (fail) {
        throw new TypeError("Failed to fetch");
      }
      return ["PC-01"];
    });
    await load();
    fail = true;
    await load();
    expect([data.value, error.value]).toEqual([["PC-01"], UNREACHABLE]);
    fail = false;
    await load();
    expect([data.value, error.value, failure.value]).toEqual([["PC-01"], "", null]);
  });

  it("keeps only the answer to the last read asked for", async () => {
    const first = pending<string>();
    const second = pending<string>();
    const answers = [first.promise, second.promise];
    const { data, load } = useLoad(() => answers.shift()!);
    const a = load();
    const b = load();
    second.resolve("second");
    await b;
    first.resolve("first");
    await a;
    expect(data.value).toBe("second");
  });

  it("breaks the window when a page's own read fails on the server's side, with the request's ID", async () => {
    const trouble = useTroubleStore();
    const { load } = useLoad(
      async () => {
        throw new ApiError(500, "Something went wrong.", "internal_error", {}, "req-7");
      },
      { page: true },
    );
    await load();
    expect(trouble.broken).toEqual({ requestId: "req-7" });
  });

  it("leaves the window alone when a page's read is refused, or a read that is not the page's fails", async () => {
    const trouble = useTroubleStore();
    await useLoad(
      async () => {
        throw new ApiError(404, "No machine called PC-09.", "not_found");
      },
      { page: true },
    ).load();
    await useLoad(async () => {
      throw new ApiError(500, "Something went wrong.", "internal_error");
    }).load();
    expect(trouble.broken).toBeNull();
  });
});
