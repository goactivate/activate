// SPDX-License-Identifier: Apache-2.0
import { mount } from "@vue/test-utils";
import { describe, expect, it } from "vitest";

import CommandBox from "@/components/CommandBox.vue";
import CopyButton from "@/components/CopyButton.vue";

describe("CommandBox", () => {
  it("draws what Activate filled in apart, and copies the commands without the braces that mark it", () => {
    const box = mount(CommandBox, {
      props: { lines: ["slmgr /ipk {W269N-WFGWX-YVC9B-4J6C9-T83GX}", "slmgr /skms {kms.lan}"] },
    });
    expect(box.findAll(".ac-cmd-arg").map((a) => a.text())).toEqual(["W269N-WFGWX-YVC9B-4J6C9-T83GX", "kms.lan"]);
    expect(box.find("pre").text()).toBe("slmgr /ipk W269N-WFGWX-YVC9B-4J6C9-T83GX\nslmgr /skms kms.lan");
    expect(box.findComponent(CopyButton).props()).toMatchObject({
      text: "slmgr /ipk W269N-WFGWX-YVC9B-4J6C9-T83GX\nslmgr /skms kms.lan",
      what: "the commands",
    });
  });

  it("says its label above the command, never inside what is copied", () => {
    const box = mount(CommandBox, { props: { lines: ["slmgr /ato"], label: "Activate it now" } });
    expect(box.find(".ac-cmd-label").text()).toBe("Activate it now");
    expect(box.findComponent(CopyButton).props("text")).toBe("slmgr /ato");
    expect(box.findComponent(CopyButton).props("what")).toBe("the command");
  });
});
