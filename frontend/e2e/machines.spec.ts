// SPDX-License-Identifier: Apache-2.0
import { randomUUID } from "node:crypto";

import { expect, test, type TestInfo } from "@playwright/test";

import { KMS_ADDRESS, MACHINES, PRODUCTS } from "./server";
import { ask } from "./start";

// A machine of this test's own, which asks the shared server once: a test that changes a machine changes its own, so
// that the others, in either browser, read the machines they expect.
async function ownMachine(info: TestInfo, what: string): Promise<string> {
  const name = `${what}-${info.project.name}-${info.parallelIndex}`.toUpperCase();
  await ask(KMS_ADDRESS, { name, id: randomUUID(), product: PRODUCTS.windowsPro.sku });
  return name;
}

test("the list names each machine with what it runs and how it stands", async ({ page }) => {
  await page.goto("/machines");
  const desk = page.getByRole("row").filter({ hasText: MACHINES.desk.name });
  await expect(desk).toContainText(PRODUCTS.windowsPro.name);
  await expect(desk).toContainText(PRODUCTS.officeProPlus2021.name);
  await expect(desk).toContainText("Active");
  await expect(page.getByRole("row").filter({ hasText: MACHINES.late.name })).toContainText("Clock off");
});

test("a search narrows the list, and is kept in the address", async ({ page }) => {
  await page.goto("/machines");
  await page.getByRole("searchbox").fill("acct");
  await expect(page).toHaveURL(/q=acct/);
  await expect(page.getByRole("row").filter({ hasText: MACHINES.plain.name })).toBeVisible();
  await expect(page.getByRole("row").filter({ hasText: MACHINES.desk.name })).toHaveCount(0);
  await page.reload();
  await expect(page.getByRole("searchbox")).toHaveValue("acct");
});

test("a search that finds nothing says so, and leads back to every machine", async ({ page }) => {
  await page.goto("/machines?q=nothing-like-this");
  await expect(page.getByText("No machine matches “nothing-like-this”")).toBeVisible();
  await page.getByRole("button", { name: "Show all machines" }).click();
  await expect(page.getByRole("row").filter({ hasText: MACHINES.desk.name })).toBeVisible();
});

test("the machines that need a look are those with a clock off", async ({ page }) => {
  await page.goto("/machines");
  await page.getByRole("button", { name: /Need a look/ }).click();
  await expect(page).toHaveURL(/show=look/);
  await expect(page.getByRole("row").filter({ hasText: MACHINES.late.name })).toBeVisible();
  await expect(page.getByRole("row").filter({ hasText: MACHINES.desk.name })).toHaveCount(0);
});

test("a machine's page has its products, its requests, and what its clock was", async ({ page }) => {
  await page.goto("/machines");
  await page.getByRole("link", { name: MACHINES.late.name }).click();
  await expect(page.getByRole("heading", { level: 1 })).toContainText(MACHINES.late.name);
  await expect(page.getByRole("alert")).toContainText("5 hours behind");
  await expect(page.getByRole("alert")).toContainText("Activate answered it anyway");
  await expect(page.getByText(PRODUCTS.windowsEnterprise.name).first()).toBeVisible();
  await expect(page.getByText(MACHINES.late.id)).toBeVisible();
});

test("a machine that is not there says so, and offers a search", async ({ page }) => {
  await page.goto("/machines/NO-SUCH-PC");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("No machine called NO-SUCH-PC");
  await page.getByRole("searchbox").fill("desk");
  await expect(page).toHaveURL(/\/machines\?q=desk/);
});

test("a note is added, shown under the machine's name, and changed", async ({ page }, info) => {
  const name = await ownMachine(info, "note");
  await page.goto(`/machines/${name}`);
  await expect(page.getByText("No note")).toBeVisible();
  await page.getByRole("button", { name: "Add a note" }).click();
  await page.getByLabel("Note", { exact: true }).fill("Reception. Replaced in March.");
  await page.getByRole("button", { name: "Save note" }).click();
  await expect(page.getByText("Note saved.")).toBeVisible();
  await expect(page.locator(".ac-head")).toContainText("Reception. Replaced in March.");

  await page.goto(`/machines?q=${name}`);
  await expect(page.getByRole("row").filter({ hasText: name })).toContainText("· Reception");
});

test("a machine is forgotten from its page, and its link then says so", async ({ page }, info) => {
  const name = await ownMachine(info, "gone");
  await page.goto(`/machines/${name}`);
  await page.getByRole("button", { name: "Forget" }).click();
  await expect(page.getByRole("dialog")).toContainText("It keeps its activation");
  await page.getByRole("button", { name: "Forget it" }).click();
  await expect(page).toHaveURL(/\/machines$/);
  await expect(page.getByText(`Forgot ${name}.`)).toBeVisible();
  await page.goto(`/machines/${name}`);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(`No machine called ${name}`);
});
