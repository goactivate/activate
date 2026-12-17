// SPDX-License-Identifier: Apache-2.0
import { expect, test } from "@playwright/test";

import { MACHINES, PRODUCTS } from "./server";

test("every request is listed, newest first, with what came of it", async ({ page }) => {
  await page.goto("/activity");
  const rows = page.getByRole("row");
  await expect(rows.filter({ hasText: MACHINES.plain.name })).toContainText("v4");
  await expect(rows.filter({ hasText: "Not a KMS request" })).toContainText("Not KMS");
  await expect(rows.filter({ hasText: MACHINES.late.name }).first()).toContainText("Clock off");
});

test("Problems shows the clocks off and what was not KMS, and nothing else", async ({ page }) => {
  await page.goto("/activity");
  await page.getByRole("button", { name: /Problems/ }).click();
  await expect(page).toHaveURL(/show=problems/);
  await expect(page.getByRole("row").filter({ hasText: "Not a KMS request" })).toBeVisible();
  await expect(page.getByRole("row").filter({ hasText: MACHINES.late.name })).toBeVisible();
  await expect(page.getByRole("row").filter({ hasText: MACHINES.plain.name })).toHaveCount(0);
});

test("a request opens beside the list, says what was asked and answered, and closes back to it", async ({ page }) => {
  await page.goto("/activity?q=acct");
  await page
    .getByRole("row")
    .filter({ hasText: MACHINES.plain.name })
    .getByRole("link", { name: /Activated/ })
    .click();
  await expect(page).toHaveURL(/\/activity\/\d+\?q=acct/);
  const panel = page.locator(".offcanvas");
  await expect(panel).toContainText(`${MACHINES.plain.name} asked to activate`);
  await expect(panel).toContainText(PRODUCTS.windowsPro.sku);
  await expect(panel).toContainText("50, twice what it needs");
  await expect(panel).toContainText("v4, answered in");
  await panel.getByRole("button", { name: "Close" }).click();
  await expect(page).toHaveURL(/\/activity\?q=acct$/);
});

test("a request's address opens it, even when the list does not have it", async ({ page }) => {
  await page.goto("/activity/999999");
  await expect(page.locator(".offcanvas")).toContainText("No such request");
});
