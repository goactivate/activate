// SPDX-License-Identifier: Apache-2.0
import { expect, test } from "@playwright/test";

import { KMS_ADDRESS } from "./server";

// Every page, opened from its address: it draws its heading and nothing goes wrong in the browser on the way.
const PAGES: [string, string][] = [
  ["/", "Overview"],
  ["/machines", "Machines"],
  ["/machines/FRONT-DESK", "FRONT-DESK"],
  ["/activity", "Activity"],
  ["/products", "Products"],
  ["/connect", "Connect a machine"],
  ["/connect/windows", "Connect a machine"],
  ["/connect/office", "Connect a machine"],
  ["/connect/dns", "Connect a machine"],
  ["/connect/trouble", "Connect a machine"],
  ["/settings", "Settings"],
  ["/settings/data", "Settings"],
  ["/no/such/page", "No such page"],
];

for (const [path, heading] of PAGES) {
  test(`${path} draws its page`, async ({ page }) => {
    const errors: string[] = [];
    page.on("pageerror", (e) => errors.push(e.message));
    page.on("console", (m) => {
      if (m.type() === "error") {
        errors.push(m.text());
      }
    });
    await page.goto(path);
    await expect(page.getByRole("heading", { level: 1 })).toContainText(heading);
    await expect(page.getByRole("navigation", { name: "Main" })).toBeVisible();
    expect(errors).toEqual([]);
  });
}

test("the bar says Activate is answering, and where", async ({ page }) => {
  await page.goto("/");
  await expect(page.locator(".ac-bar .ac-pill")).toContainText(KMS_ADDRESS.split(":")[1]!);
  await expect(page.locator(".ac-bar")).not.toContainText("Not answering");
});

test("the tab's title names the page, and a machine's names the machine", async ({ page }) => {
  await page.goto("/machines");
  await expect(page).toHaveTitle("Machines · Activate");
  await page.goto("/machines/LAB-PC-07");
  await expect(page).toHaveTitle("LAB-PC-07 · Activate");
});

test("the colour mode is remembered", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("button", { name: /colour|theme/i }).click();
  await page.getByRole("button", { name: "Dark" }).click();
  await expect(page.locator("html")).toHaveAttribute("data-bs-theme", "dark");
  await page.reload();
  await expect(page.locator("html")).toHaveAttribute("data-bs-theme", "dark");
});
