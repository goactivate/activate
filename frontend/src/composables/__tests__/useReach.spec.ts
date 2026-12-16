// SPDX-License-Identifier: Apache-2.0
import { describe, expect, it } from "vitest";

import { useReach } from "@/composables/useReach";
import { type ServerStatus, useServerStore } from "@/stores/server";

// told is Settings › Server telling machines an address and a port, as the server's status says it.
function told(address: string, port: number): void {
  useServerStore().status = { port: 1688, reach: { address, port, domain: "" } } as ServerStatus;
}

describe("how machines reach Activate", () => {
  it("leaves the port out on 1688, which a machine told none asks on", () => {
    told("kms.lan", 1688);
    const { address, listed, tellPort } = useReach();
    expect([address.value, listed.value, tellPort.value]).toEqual(["kms.lan", "kms.lan:1688", false]);
  });

  it("writes any other port", () => {
    told("10.0.0.5", 1689);
    const { address, listed, tellPort } = useReach();
    expect([address.value, listed.value, tellPort.value]).toEqual(["10.0.0.5:1689", "10.0.0.5:1689", true]);
  });

  it("keeps an IPv6 address's port, in brackets, as slmgr takes one only so", () => {
    told("fd00::5", 1688);
    const { address, tellPort } = useReach();
    expect([address.value, tellPort.value]).toEqual(["[fd00::5]:1688", false]);
  });

  it("is the name this page was opened on until an address is set", () => {
    told("", 1688);
    expect(useReach().address.value).toBe(window.location.hostname);
  });
});
