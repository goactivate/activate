// SPDX-License-Identifier: Apache-2.0
import { mount } from "@vue/test-utils";
import { describe, expect, it } from "vitest";
import { createMemoryHistory, createRouter } from "vue-router";

import type { Machine } from "@/api/types";
import MachineTable from "@/features/machines/components/MachineTable.vue";

const router = createRouter({
  history: createMemoryHistory(),
  routes: [
    { path: "/", name: "machines", component: { render: () => null } },
    { path: "/machines/:name", name: "machine", component: { render: () => null } },
  ],
});

function machine(id: number, name: string, extra: Partial<Machine> = {}): Machine {
  return {
    id,
    name,
    cmid: `00000000-0000-0000-0000-00000000000${id}`,
    address: `10.0.0.${id}`,
    note: "",
    first_seen: "2026-12-01T15:00:00Z",
    last_seen: "2026-12-17T15:00:00Z",
    good_until: "2027-06-15T15:00:00Z",
    requests: 3,
    state: "active",
    clock_off: false,
    clock_skew: 0,
    products: [],
    ...extra,
  } as Machine;
}

const machines = [
  machine(1, "PC-01", { note: "Front desk. The one by the door." }),
  machine(2, "PC-02", { state: "lapsed" }),
  machine(3, "PC-03", { clock_off: true }),
];

function table(props: { choosing?: boolean; chosen?: number[] } = {}) {
  const changes: number[][] = [];
  const w = mount(MachineTable, {
    props: { machines, ...props, "onUpdate:chosen": (ids: number[]) => changes.push(ids) },
    global: { plugins: [router] },
  });
  return { w, changes };
}

describe("MachineTable", () => {
  it("names each machine with its address and its note's first sentence, and its status in words", () => {
    const { w } = table();
    const rows = w.findAll("tbody tr");
    expect(rows[0]?.find(".ac-row-sub").text()).toBe("10.0.0.1 · Front desk");
    expect(rows.map((r) => r.find(".badge").text())).toEqual(["Active", "Lapsed", "Clock off"]);
    expect(rows[0]?.find("a").attributes("href")).toBe("/machines/PC-01");
  });

  it("has no boxes to choose with until it is choosing", () => {
    expect(table().w.findAll('input[type="checkbox"]')).toHaveLength(0);
    expect(table({ choosing: true }).w.findAll('input[type="checkbox"]')).toHaveLength(4);
  });

  it("chooses one, and every one shown, and leaves those chosen elsewhere chosen", async () => {
    const { w, changes } = table({ choosing: true, chosen: [9] });
    const boxes = w.findAll('input[type="checkbox"]');
    await boxes[2]!.setValue(true);
    await boxes[0]!.setValue(true);
    expect(changes).toEqual([
      [9, 2],
      [9, 1, 2, 3],
    ]);
  });
});
