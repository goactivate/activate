// SPDX-License-Identifier: Apache-2.0
// The facts about the interface that more than one file needs, written down once. Files in content/ import nothing,
// because the build and the scripts read them before Vite's @ alias exists.

export const app = {
  // Always Activate, with a capital A. It is the product's name and is never translated.
  name: "Activate",
  // The key the colour mode is kept under in the browser. The inline script in index.html reads the same one before the
  // first paint.
  themeKey: "activate-theme",
  // How many days a machine's activation lasts from its last word, and how long before a machine that has not asked is
  // called quiet: Windows' own numbers, which the server counts by too (models.ActivationLasts, models.QuietAfter).
  lastsDays: 180,
  quietAfterDays: 14,
  // How far a machine's clock may be from the server's before it is called out, in hours (kms.MaxClockSkew).
  clockToleranceHours: 4,
} as const;
