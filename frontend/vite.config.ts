// SPDX-License-Identifier: Apache-2.0
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath, URL } from "node:url";

import vue from "@vitejs/plugin-vue";
import { defineConfig, type Plugin } from "vite";

// emptyOutDir wipes build/spa on every build, and that directory has to contain a tracked .gitkeep: //go:embed all:spa
// needs at least one file to embed, so a clean checkout without it does not compile at all. Restoring the file after
// the bundle is written keeps builds clean without breaking the checkout.
function keepEmbedDirectory(outDir: string): Plugin {
  return {
    name: "keep-embed-directory",
    apply: "build",
    closeBundle() {
      fs.mkdirSync(outDir, { recursive: true });
      fs.writeFileSync(path.join(outDir, ".gitkeep"), "");
    },
  };
}

// Straight into the Go tree. //go:embed cannot reach outside its own package directory, so the built files have to
// land beside build/embed.go rather than in a dist/ here that something then copies: a copy step is a step that can be
// skipped, and skipping it produces a binary that builds cleanly and serves no interface.
const OUT_DIR = path.resolve(import.meta.dirname, "../build/spa");

// Where the Go server that the interface is developed against serves this interface: 8080, its default.
// ACTIVATE_DEV_API points the development server at another, for a second checkout or a port that is taken.
const SERVER = process.env.ACTIVATE_DEV_API || "http://127.0.0.1:8080";

export default defineConfig(({ mode }) => ({
  base: "/",
  plugins: [vue(), keepEmbedDirectory(OUT_DIR)],

  resolve: {
    alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) },
  },

  css: {
    preprocessorOptions: {
      scss: {
        // Bootstrap 5.3 is still written against the old Sass module system and emits several hundred deprecation
        // warnings on every build. They are upstream's to fix and there is nothing actionable here, so they are
        // silenced rather than left to bury a warning that does matter. Revisit when Bootstrap moves to @use.
        silenceDeprecations: ["import", "global-builtin", "color-functions", "if-function"],
        quietDeps: true,
      },
    },
  },

  build: {
    outDir: OUT_DIR,
    emptyOutDir: true,
    // Nothing is inlined into the script or the stylesheet: every imported file is one of its own under assets/, named
    // by its contents, so a browser keeps it for good and a change to the stylesheet does not fetch the fonts again.
    // It also keeps every font a file of the server's own, which the Content-Security-Policy is written for.
    assetsInlineLimit: 0,
    sourcemap: mode !== "production",

    rolldownOptions: {
      output: {
        // Content-hashed names, which is what lets the Go side serve everything under assets/ with a one-year
        // immutable cache.
        entryFileNames: "assets/js/[hash].js",
        chunkFileNames: "assets/js/[hash].js",
        assetFileNames: (info) => {
          const name = info.names?.[0] ?? "";
          if (name.endsWith(".css")) return "assets/css/[hash][extname]";
          if (/\.(woff2?|ttf|eot)$/.test(name)) return "assets/fonts/[hash][extname]";
          if (/\.(png|jpe?g|gif|svg|webp|avif|ico)$/.test(name)) return "assets/img/[hash][extname]";
          return "assets/[hash][extname]";
        },
      },
    },
  },

  server: {
    // A port of its own beside the Go server's, and no other: a server that quietly took the next free port would be
    // one the proxy below knows nothing of. 18081 rather than 18080, which other projects' development servers take.
    host: "127.0.0.1",
    port: 18081,
    strictPort: true,
    // Same origin in development as in production, so there is no CORS to configure and the API client needs no base
    // URL. These are the paths the Go server answers itself.
    proxy: {
      "/api": SERVER,
      "/health": SERVER,
      "/activate.ps1": SERVER,
    },
  },
}));
