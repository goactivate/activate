// SPDX-License-Identifier: Apache-2.0
import { defineConfig, devices } from "@playwright/test";

import { ADDRESS } from "./e2e/server";

// The pages of the interface, in real browsers, against the real server with the interface built into it, on ports of
// its own (e2e/server.ts). The server is started once for all of them (e2e/global-setup.ts) on a database that is thrown
// away afterwards, and machines ask it for activation over its KMS port before any test runs. `make e2e` builds the
// binary first; `npm run e2e` needs it built.
export default defineConfig({
  testDir: "./e2e",
  globalSetup: "./e2e/global-setup.ts",
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  // GitHub's reporter writes a failure as an annotation on the line that failed.
  reporter: process.env.GITHUB_ACTIONS ? "github" : "list",
  use: {
    baseURL: ADDRESS,
    // Numbers and dates are written in American English whatever the browser's locale; this keeps the browser's own
    // parts (a number field, a date) the same on every machine the tests run on.
    locale: "en-US",
    trace: "retain-on-failure",
  },
  projects: [
    { name: "chromium", use: { ...devices["Desktop Chrome"] } },
    { name: "firefox", use: { ...devices["Desktop Firefox"] } },
  ],
});
