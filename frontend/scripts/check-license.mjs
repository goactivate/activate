// SPDX-License-Identifier: Apache-2.0
// Checks that every source file names the project's licence in an SPDX line at its top, the licence being the one
// package.json declares. A .vue file starts with an HTML comment; everything else with a // comment.
// Usage: node scripts/check-license.mjs   (npm run license; CI runs it)
import fs from "node:fs";
import path from "node:path";

const id = JSON.parse(fs.readFileSync("package.json", "utf8")).license;
if (!id) {
  console.error('license: package.json has no "license" (an SPDX identifier such as "Apache-2.0" or "Apache-2.0")');
  process.exit(1);
}

const files = [];
function walk(dir) {
  if (!fs.existsSync(dir)) return;
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) walk(full);
    else if (/\.(ts|mts|mjs|vue|scss)$/.test(entry.name) && !entry.name.endsWith(".d.ts")) files.push(full);
  }
}
for (const dir of ["src", "scripts", "e2e"]) walk(dir);
for (const name of fs.readdirSync(".")) if (/\.(ts|mjs)$/.test(name)) files.push(name);

const missing = files.filter((file) => {
  const top = fs.readFileSync(file, "utf8").split("\n", 3).join("\n");
  return !top.includes(`SPDX-License-Identifier: ${id}`);
});
if (missing.length > 0) {
  console.error(`license: ${missing.length} file(s) don't start with "SPDX-License-Identifier: ${id}":`);
  for (const file of missing) console.error(`  ${file}`);
  process.exit(1);
}
console.log(`license: ${files.length} files, all ${id}`);
