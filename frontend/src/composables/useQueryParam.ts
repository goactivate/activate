// SPDX-License-Identifier: Apache-2.0
import { computed, type WritableComputedRef } from "vue";
import { useRoute, useRouter } from "vue-router";

// useQueryParam is a part of the page's address that a list keeps its filter in (?show=office, ?q=sales), so that the
// list can be shared, reloaded and gone back to as it was. Setting it replaces the address rather than adding to the
// history, as a filter is not a place to go back to; a filter changed starts the list at its first page again. The
// fallback is left out of the address.
export function useQueryParam(key: string, fallback = ""): WritableComputedRef<string> {
  const route = useRoute();
  const router = useRouter();
  return computed({
    get: () => {
      const value = route.query[key];
      return typeof value === "string" && value !== "" ? value : fallback;
    },
    set: (value) => {
      const query = { ...route.query };
      if (value === fallback || value === "") {
        delete query[key];
      } else {
        query[key] = value;
      }
      if (key !== "page") {
        delete query.page;
      }
      void router.replace({ query });
    },
  });
}

// useQueryPage is the page of a list the address names (?page=3), counted from 1.
export function useQueryPage(): WritableComputedRef<number> {
  const param = useQueryParam("page", "1");
  return computed({
    get: () => {
      const n = Number.parseInt(param.value, 10);
      return Number.isFinite(n) && n > 0 ? n : 1;
    },
    set: (n) => {
      param.value = String(n);
    },
  });
}
