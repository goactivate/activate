// SPDX-License-Identifier: Apache-2.0
// Checks that src/ is arranged as the README says: each folder imports only from the folders below it,
// features don't reach into each other, nothing imports the entry, and nothing imports in a circle.
// Usage: node scripts/check-structure.mjs   (npm run structure; npm run build runs it)
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const src = path.join(path.dirname(fileURLToPath(import.meta.url)), "..", "src");

// What each top-level folder may import, besides itself. content/ is the site's data, and anything may read it.
const below = {
  content: [],
  api: ["content"],
  utils: ["content", "api"],
  stores: ["content", "api", "utils"],
  composables: ["content", "api", "utils", "stores"],
  components: ["content", "api", "utils", "stores", "composables"],
  features: ["content", "api", "utils", "stores", "composables", "components"],
  views: ["content", "api", "utils", "stores", "composables", "components"],
  plugins: ["content", "api", "utils", "stores", "composables"],
  router: ["content", "api", "utils", "stores", "composables", "components", "features", "views"],
};

// Features may use each other. A private feature, e.g. ["features/admin"], is used by nothing outside itself
// (the router aside), so it can be removed or locked down without touching the rest.
const privateFeatures = [];

// The files of the interface, as paths relative to src/ with forward slashes. Tests may import anything, so they are left out.
const files = [];
(function walk(dir) {
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      if (entry.name !== "__tests__") walk(full);
    } else if (/\.(ts|vue)$/.test(entry.name)) {
      files.push(path.relative(src, full).split(path.sep).join("/"));
    }
  }
})(src);
const known = new Set(files);

// What a file imports of the interface's own code: the @/ alias and relative paths, in import, export … from and import().
const importPattern = /\b(?:from|import)\s*\(?\s*["']([^"']+)["']/g;
function resolve(from, specifier) {
  let base;
  if (specifier.startsWith("@/")) base = specifier.slice(2);
  else if (specifier.startsWith(".")) base = path.posix.normalize(path.posix.join(path.posix.dirname(from), specifier));
  else return null; // a package
  return [base, `${base}.ts`, `${base}.vue`, `${base}/index.ts`].find((candidate) => known.has(candidate)) ?? null;
}

const graph = new Map(files.map((file) => [file, new Set()]));
for (const file of files) {
  const text = fs.readFileSync(path.join(src, file), "utf8");
  for (const match of text.matchAll(importPattern)) {
    const target = resolve(file, match[1]);
    if (target && target !== file) graph.get(file).add(target);
  }
}

// Where a file sits: "entry" (main.ts, App.vue, env.d.ts at the top of src/), one of the folders in `below`, or
// "unknown". For a feature, also which one.
function place(file) {
  const parts = file.split("/");
  if (parts.length === 1) return { layer: "entry" };
  const layer = parts[0];
  if (!(layer in below)) return { layer: "unknown" };
  return { layer, feature: layer === "features" ? `features/${parts[1]}` : undefined };
}

const problems = [];
for (const [file, targets] of graph) {
  const from = place(file);
  if (from.layer === "unknown") {
    problems.push(
      `${file}: src/${file.split("/")[0]}/ is not one of the folders this check knows (${Object.keys(below).join(", ")})`,
    );
    continue;
  }
  if (from.layer === "entry") continue; // the entry may use anything
  for (const target of targets) {
    const to = place(target);
    if (to.layer === "entry") {
      problems.push(`${file} imports ${target}: nothing imports the entry`);
    } else if (to.layer === "unknown") {
      continue; // reported once, for the file itself
    } else if (to.layer === from.layer) {
      if (from.feature && to.feature !== from.feature && privateFeatures.includes(to.feature)) {
        problems.push(`${file} imports ${target}: ${to.feature} is private, and nothing outside it uses it`);
      }
    } else if (!below[from.layer].includes(to.layer)) {
      problems.push(`${file} imports ${target}: ${from.layer}/ does not use ${to.layer}/`);
    }
  }
}

// Import cycles, by a depth-first walk that notices a file it is still inside. Type-only imports count too, so a cycle
// made of types alone is reported; break it by moving the shared type down a layer.
const state = new Map(); // 1: on the current path, 2: done
const pathSoFar = [];
function visit(file) {
  state.set(file, 1);
  pathSoFar.push(file);
  for (const target of graph.get(file)) {
    if (state.get(target) === 1) {
      problems.push(`import cycle: ${[...pathSoFar.slice(pathSoFar.indexOf(target)), target].join(" -> ")}`);
    } else if (!state.has(target)) {
      visit(target);
    }
  }
  pathSoFar.pop();
  state.set(file, 2);
}
for (const file of files) if (!state.has(file)) visit(file);

if (problems.length > 0) {
  console.error(`The source is not arranged as the README says (${problems.length}):`);
  for (const problem of problems) console.error(`  ${problem}`);
  process.exit(1);
}
console.log(`structure: ${files.length} files, all where they belong`);
