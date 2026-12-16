// SPDX-License-Identifier: Apache-2.0
import { mount } from "@vue/test-utils";
import { describe, expect, it } from "vitest";

import StatusBadge from "@/components/StatusBadge.vue";

describe("StatusBadge", () => {
  it.each([
    ["active", "Active", "success"],
    ["quiet", "Quiet", "warning"],
    ["lapsed", "Lapsed", "secondary"],
    ["activated", "Activated", "success"],
    ["renewed", "Renewed", "success"],
    ["clock", "Clock off", "warning"],
    ["notkms", "Not KMS", "danger"],
    ["something new", "something new", "secondary"],
  ])("says %s in words, %s, with the tone %s agreeing", (status, words, tone) => {
    const badge = mount(StatusBadge, { props: { status } });
    expect(badge.text()).toBe(words);
    expect(badge.classes()).toContain(`bg-${tone}-subtle`);
  });
});
