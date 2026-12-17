// SPDX-License-Identifier: Apache-2.0
import { expect, test } from "@playwright/test";

import { ADDRESS, KMS_ADDRESS, PRODUCTS } from "./server";

test("one command fetches the script from this server, and the script is there to read", async ({ page, request }) => {
  await page.goto("/connect");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Connect a machine");
  await expect(page.locator(".ac-head")).toContainText(KMS_ADDRESS);
  await expect(page.locator(".ac-cmd").first()).toHaveText(`irm ${ADDRESS}/activate.ps1 | iex`);

  const script = await request.get("/activate.ps1");
  expect(script.ok()).toBe(true);
  expect(await script.text()).toContain(`127.0.0.1`);
});

test("Windows by hand starts with the edition most used here, and carries its key", async ({ page }) => {
  await page.goto("/connect/windows");
  await expect(page.getByLabel("The machine's edition")).toHaveValue(PRODUCTS.windowsPro.sku);
  await expect(page.locator(".ac-steps")).toContainText("slmgr /ipk W269N-WFGWX-YVC9B-4J6C9-T83GX");
  await expect(page.locator(".ac-steps")).toContainText(`slmgr /skms ${KMS_ADDRESS}`);

  await page.getByLabel("The machine's edition").selectOption(PRODUCTS.windowsEnterprise.sku);
  await expect(page.locator(".ac-steps")).toContainText("slmgr /ipk NPPR9-FWDCX-D2C8J-H872K-2YT43");
});

test("Office by hand points Office at this host and port", async ({ page }) => {
  await page.goto("/connect/office");
  await expect(page.getByLabel("The machine's Office")).toHaveValue(PRODUCTS.officeProPlus2021.sku);
  await expect(page.locator(".ac-steps")).toContainText("cscript ospp.vbs /inpkey:FXYTK-NJJ8C-GB6DW-3DYQT-6F7TH");
  await expect(page.locator(".ac-steps")).toContainText(`cscript ospp.vbs /setprt:${KMS_ADDRESS.split(":")[1]}`);
});

test("Found by DNS asks for the domain before it can look", async ({ page }) => {
  await page.goto("/connect/dns");
  await expect(page.getByRole("status")).toContainText("No domain is set.");
  await expect(page.locator(".ac-cmd").first()).toContainText("_vlmcs._tcp.example.lan.");
});

test("When it fails says what each error means", async ({ page }) => {
  await page.goto("/connect/trouble");
  await expect(page.getByRole("row").filter({ hasText: "0xC004F074" })).toContainText(
    `Test-NetConnection 127.0.0.1 -Port ${KMS_ADDRESS.split(":")[1]}`,
  );
  await expect(page.getByRole("row").filter({ hasText: "0xC004F06C" })).toContainText("Activate answers it anyway");
});

test("the tabs are links, and the one shown is marked", async ({ page }) => {
  await page.goto("/connect");
  await page.getByRole("link", { name: "Office by hand" }).click();
  await expect(page).toHaveURL(/\/connect\/office$/);
  await expect(page.getByRole("link", { name: "Office by hand" })).toHaveAttribute("aria-current", "page");
});
