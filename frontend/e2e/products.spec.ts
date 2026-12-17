// SPDX-License-Identifier: Apache-2.0
import { expect, test } from "@playwright/test";

import { KMS_ADDRESS, PRODUCTS } from "./server";

test("Windows is listed by version, with each key whole and the machines that have it", async ({ page }) => {
  await page.goto("/products");
  const pro = page.getByRole("row").filter({ hasText: PRODUCTS.windowsPro.name }).first();
  await expect(pro).toContainText("W269N-WFGWX-YVC9B-4J6C9-T83GX");
  await expect(
    page.getByRole("rowheader", { name: "Windows 10 and 11" }).or(page.getByText("Windows 10 and 11").first()),
  ).toBeVisible();
});

test("older versions fold away until asked for", async ({ page }) => {
  await page.goto("/products");
  await expect(page.getByText("Windows 7 Professional", { exact: false })).toHaveCount(0);
  await page.getByRole("button", { name: /Older versions/ }).click();
  await expect(page.getByText("Windows 7 Professional").first()).toBeVisible();
});

test("a search finds a product by its key, across families", async ({ page }) => {
  await page.goto("/products");
  await page.getByRole("searchbox").fill("FXYTK");
  await expect(page.getByRole("row").filter({ hasText: PRODUCTS.officeProPlus2021.name })).toBeVisible();
  await expect(page.getByText("1 product named “FXYTK”")).toBeVisible();
});

test("In use here shows only the products machines here have", async ({ page }) => {
  await page.goto("/products");
  await page.getByLabel("In use here").check();
  await expect(page.getByRole("row").filter({ hasText: PRODUCTS.windowsPro.name })).toBeVisible();
  await expect(page.getByRole("row").filter({ hasText: "Windows 10/11 Education" })).toHaveCount(0);
});

test("a product opens with its commands, the key and Activate's address filled in", async ({ page }) => {
  await page.goto("/products");
  await page.getByRole("link", { name: `Open ${PRODUCTS.windowsPro.name}`, exact: true }).click();
  await expect(page).toHaveURL(new RegExp(`/products/${PRODUCTS.windowsPro.sku}`));
  const panel = page.locator(".offcanvas");
  await expect(panel).toContainText("slmgr /ipk W269N-WFGWX-YVC9B-4J6C9-T83GX");
  await expect(panel).toContainText(`slmgr /skms 127.0.0.1:${KMS_ADDRESS.split(":")[1]}`);
  await expect(panel).toContainText("25 on a real KMS host. Activate reports 50.");
});
