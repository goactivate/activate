// SPDX-License-Identifier: Apache-2.0
import { randomUUID } from "node:crypto";

import { expect, test } from "@playwright/test";

import { PRODUCTS } from "./server";
import { ask, ownServer, type Started } from "./start";

// Every test here changes what the server tells machines, or deletes what it keeps, so each has a server to itself.
let server: Started;

test.beforeEach(async ({}, info) => {
  server = await ownServer(info);
});

test.afterEach(async () => {
  await server.stop();
});

test("a change is counted, can be undone, and once saved applies", async ({ page }) => {
  await page.goto(`${server.address}/settings`);
  const renew = page.getByLabel("Renew every");
  await expect(renew).toHaveValue("7");
  await renew.fill("3");
  await expect(page.getByRole("region", { name: "Unsaved changes" })).toContainText("1 change, not saved");
  await expect(page.getByText("Changed from 7.")).toBeVisible();

  await page.getByRole("button", { name: "Undo" }).click();
  await expect(renew).toHaveValue("7");
  await expect(page.getByRole("region", { name: "Unsaved changes" })).toHaveCount(0);

  await renew.fill("3");
  await page.getByLabel("Address").fill("kms.example.lan");
  await expect(page.getByRole("region", { name: "Unsaved changes" })).toContainText("2 changes, not saved");
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Saved. The next request gets it.")).toBeVisible();
  await expect(page.getByRole("region", { name: "Unsaved changes" })).toHaveCount(0);

  // The next machine is told it, and every command carries the address. Machines are told port 1688 here, which they
  // ask on anyway, so no command names it.
  const said = await ask(server.kms, { name: "PC-01", id: randomUUID(), product: PRODUCTS.windowsPro.sku });
  expect(said).toContain("Renew every    4320 minutes");
  await page.goto(`${server.address}/connect/windows`);
  await expect(page.locator(".ac-cmd").filter({ hasText: "/skms" })).toHaveText("slmgr /skms kms.example.lan");
  await page.goto(`${server.address}/connect/office`);
  await expect(page.locator(".ac-cmd").filter({ hasText: "/sethst" })).toHaveText(
    "cscript ospp.vbs /sethst:kms.example.lan",
  );
});

test("what the server refuses is said under the field it is about", async ({ page }) => {
  await page.goto(`${server.address}/settings`);
  await page.getByLabel("Port", { exact: true }).fill("70000");
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("The port is a number from 1 to 65535.")).toBeVisible();
  await expect(page.getByLabel("Port", { exact: true })).toHaveClass(/is-invalid/);
});

test("a fixed number of clients is reported once chosen", async ({ page }) => {
  await page.goto(`${server.address}/settings`);
  await page.getByLabel("A fixed number").check();
  await page.getByLabel("The count reported").fill("30");
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Saved. The next request gets it.")).toBeVisible();
  const said = await ask(server.kms, { name: "PC-02", id: randomUUID(), product: PRODUCTS.windowsPro.sku });
  expect(said).toContain("Client count   30, and it needs 25");
});

test("a new identity is made, and the next machine is given it", async ({ page }) => {
  await page.goto(`${server.address}/settings`);
  const before = await page.locator(".ac-ids code").first().textContent();
  await page.getByRole("button", { name: "Make a new identity" }).click();
  await page.getByRole("dialog").getByRole("button", { name: "Make a new identity" }).click();
  await expect(page.getByText("Made a new identity.")).toBeVisible();
  await expect(page.locator(".ac-ids code").first()).not.toHaveText(before ?? "");
  const after = await page.locator(".ac-ids code").first().textContent();
  const said = await ask(server.kms, { name: "PC-03", id: randomUUID(), product: PRODUCTS.windowsPro.sku });
  expect(said).toContain(`Host ePID      ${after}`);
});

test("how long requests are kept is saved as it is chosen", async ({ page }) => {
  await page.goto(`${server.address}/settings/data`);
  await page.getByLabel("Keep requests for").selectOption("30");
  await expect(page.getByText("Saved.", { exact: true })).toBeVisible();
  await page.reload();
  await expect(page.getByLabel("Keep requests for")).toHaveValue("30");
});

test("starting over deletes every machine, once the words are typed", async ({ page }) => {
  await ask(server.kms, { name: "PC-04", id: randomUUID(), product: PRODUCTS.windowsPro.sku });
  await page.goto(`${server.address}/settings/data`);
  await page.getByRole("button", { name: "Start over" }).click();
  const dialog = page.getByRole("dialog");
  await expect(dialog).toContainText("All 1 machine and 1 request are deleted.");
  await expect(dialog.getByRole("button", { name: "Start over" })).toBeDisabled();
  await dialog.getByLabel("Type start over to confirm").fill("start over");
  await dialog.getByRole("button", { name: "Start over" }).click();
  await expect(page.getByText("Started over.")).toBeVisible();
  await page.goto(`${server.address}/machines`);
  await expect(page.getByText("No machine has asked yet")).toBeVisible();
});

test("the backup and the lists download", async ({ page }) => {
  await page.goto(`${server.address}/settings/data`);
  const download = page.waitForEvent("download");
  await page.getByRole("link", { name: "Back up the database" }).click();
  expect((await download).suggestedFilename()).toMatch(/^activate-\d{4}-\d{2}-\d{2}\.db$/);
});
