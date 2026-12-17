// SPDX-License-Identifier: Apache-2.0
import { KMS_PORT, MACHINES, PORT, PRODUCTS } from "./server";
import { ask, knock, start } from "./start";

// Starts the server the tests share (e2e/start.ts), and returns what stops it. Before any test runs, the machines in
// MACHINES have asked it for activation over its KMS port, as Windows and Office do, and something that was not KMS
// has knocked on it: every page then has something to show.
export default async function startServer(): Promise<() => Promise<void>> {
  const server = await start(PORT, KMS_PORT);
  try {
    await tellMachinesThePort(server.address, KMS_PORT);
    const { desk, late, plain } = MACHINES;
    await ask(server.kms, { ...desk, product: PRODUCTS.windowsPro.sku });
    await ask(server.kms, { ...desk, product: PRODUCTS.officeProPlus2021.sku, protocol: 5 });
    await ask(server.kms, { ...desk, product: PRODUCTS.windowsPro.sku });
    await ask(server.kms, { ...late, product: PRODUCTS.windowsEnterprise.sku, clock: "-5h" });
    await ask(server.kms, { ...plain, product: PRODUCTS.windowsPro.sku, protocol: 4 });
    await knock(server.kms);
  } catch (error) {
    await server.stop();
    throw error;
  }
  // Set here, it is in the environment of every test: the workers that run them start after this.
  process.env.E2E_SERVER_LOG = server.log;
  return server.stop;
}

// tellMachinesThePort sets the port machines are told on Settings › Server, as a person does whose server listens on
// another than 1688: every command on the pages then carries it.
export async function tellMachinesThePort(address: string, port: number): Promise<void> {
  const got = await fetch(`${address}/api/v1/settings`);
  const settings = (await got.json()) as { server: Record<string, unknown> };
  const put = await fetch(`${address}/api/v1/settings/server`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ ...settings.server, port }),
  });
  if (!put.ok) {
    throw new Error(`setting the port machines are told: ${put.status} ${await put.text()}`);
  }
}
