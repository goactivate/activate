// SPDX-License-Identifier: Apache-2.0
import { mount } from "@vue/test-utils";
import { describe, expect, it } from "vitest";

import BasePager from "@/components/BasePager.vue";

// The pages a pager was asked to go to, in order.
let asked: number[] = [];

const pager = (page: number, total: number, limit = 15) =>
  mount(BasePager, { props: { page, total, limit, "onUpdate:page": (p: number) => asked.push(p) } });

const numbers = (w: ReturnType<typeof pager>): string[] =>
  w
    .findAll(".page-link")
    .map((b) => b.text())
    .filter((t) => /^\d+$|^…$/.test(t));

describe("BasePager", () => {
  it("says how many a list on one page has, and numbers no pages", () => {
    const w = pager(1, 12);
    expect(w.text()).toContain("Showing 12 of 12");
    expect(w.find("nav").exists()).toBe(false);
  });

  it("says which rows are shown, of how many", () => {
    expect(pager(2, 214).text()).toContain("Showing 16–30 of 214");
    expect(pager(15, 214).text()).toContain("Showing 211–214 of 214");
  });

  it("numbers five pages around the one open, then the last after a gap", () => {
    expect(numbers(pager(1, 214))).toEqual(["1", "2", "3", "4", "5", "…", "15"]);
    expect(numbers(pager(8, 214))).toEqual(["6", "7", "8", "9", "10", "…", "15"]);
    expect(numbers(pager(15, 214))).toEqual(["11", "12", "13", "14", "15"]);
  });

  it("goes to the page pressed, and no further than there are", async () => {
    asked = [];
    const w = pager(1, 40);
    await w
      .findAll(".page-link")
      .find((b) => b.text() === "3")!
      .trigger("click");
    await w.find('[aria-label="Next"]').trigger("click");
    expect(asked).toEqual([3, 2]);
    expect(w.find('[aria-label="Previous"]').attributes("disabled")).toBeDefined();
  });
});
