// SPDX-License-Identifier: Apache-2.0
import js from "@eslint/js";
import pluginVitest from "@vitest/eslint-plugin";
import { defineConfigWithVueTs, vueTsConfigs } from "@vue/eslint-config-typescript";
import skipFormatting from "eslint-config-prettier/flat";
import pluginPlaywright from "eslint-plugin-playwright";
import pluginVue from "eslint-plugin-vue";
import { globalIgnores } from "eslint/config";

// What Vue's starter project sets up (ESLint's recommended rules, the Vue style guide through eslint-plugin-vue's
// flat/recommended, typescript-eslint's recommended rules), then Vitest's and Playwright's rules for their tests, and
// last the switch that turns off every layout rule, because Prettier owns layout.
export default defineConfigWithVueTs(
  { name: "app/files-to-lint", files: ["**/*.{ts,mts,vue,mjs}"] },
  globalIgnores(["node_modules/**", "playwright-report/**", "test-results/**"]),
  js.configs.recommended,
  pluginVue.configs["flat/recommended"],
  vueTsConfigs.recommended,
  {
    name: "app/node-scripts",
    files: ["scripts/**/*.mjs"],
    languageOptions: { globals: { console: "readonly", process: "readonly" } },
  },
  {
    ...pluginVitest.configs.recommended,
    files: ["src/**/__tests__/*"],
    rules: {
      ...pluginVitest.configs.recommended.rules,
      // expect's second argument is the message that says which case failed.
      "vitest/valid-expect": ["error", { maxArgs: 2 }],
      // A test may define small components of its own.
      "vue/one-component-per-file": "off",
    },
  },
  { ...pluginPlaywright.configs["flat/recommended"], files: ["e2e/**/*.ts"] },
  skipFormatting,
);
