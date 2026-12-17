// SPDX-License-Identifier: Apache-2.0
import { ref, type Ref } from "vue";

import { ApiError, errorMessage } from "@/api/http";
import { useTroubleStore } from "@/stores/trouble";

export interface Load<T> {
  // data is what was last read, and is null until something has been.
  data: Ref<T | null>;
  // error is what to tell the person of the last read that failed, in the server's words. It is empty before the first
  // read and after one that went well.
  error: Ref<string>;
  // failure is what the last read that failed threw, for a page that tells one refusal from another (a machine that
  // is not there); null after one that went well.
  failure: Ref<unknown>;
  // load reads, again if it has been read before. It does not throw: what went wrong is in error.
  load: () => Promise<void>;
}

// useLoad is the frame of a read: what is read is kept, and what went wrong is said. A read that fails leaves what the
// last one read where it is, so that a list that could not be brought up to date is still there to be read.
//
// A page's own read, without which it has nothing to show, is marked page: when Activate fails on its side, the window
// says so in place of the page (stores/trouble.ts), with the ID to look for in its log.
//
// The answer that counts is the one to the last read asked for. A filter that is changed twice quickly asks twice, and
// the answer to the first can come after the answer to the second: it is not kept, and if it failed it is not said.
export function useLoad<T>(read: () => Promise<T>, options: { page?: boolean } = {}): Load<T> {
  const trouble = options.page ? useTroubleStore() : null;
  const data = ref<T | null>(null) as Ref<T | null>;
  const error = ref("");
  const failure = ref<unknown>(null);
  let asked = 0;

  async function load(): Promise<void> {
    const mine = ++asked;
    try {
      const got = await read();
      if (mine === asked) {
        data.value = got;
        error.value = "";
        failure.value = null;
      }
    } catch (e) {
      if (mine === asked) {
        error.value = errorMessage(e);
        failure.value = e;
        if (trouble && e instanceof ApiError && e.status >= 500) {
          trouble.breaks(e.requestId);
        }
      }
    }
  }

  return { data, error, failure, load };
}
