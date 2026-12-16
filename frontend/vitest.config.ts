// SPDX-License-Identifier: Apache-2.0
import { fileURLToPath } from "node:url";

import { configDefaults, defineConfig, mergeConfig } from "vitest/config";

import viteConfig from "./vite.config.ts";

// The tests run on the build's own configuration, so the @ alias and the Vue plugin are the ones the interface is built
// with.
export default defineConfig((env) =>
  mergeConfig(viteConfig(env), {
    test: {
      environment: "jsdom",
      setupFiles: ["./src/__tests__/setup.ts"],
      // The end-to-end tests are Playwright's.
      exclude: [...configDefaults.exclude, "e2e/**"],
      root: fileURLToPath(new URL("./", import.meta.url)),
    },
  }),
);
