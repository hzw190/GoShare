import { readFileSync } from "node:fs";
import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";
export default defineConfig({
  base: process.env.GOSHARE_BASE || "/",
  publicDir: "public",
  cacheDir: "node_modules/.vite",
  build: { outDir: "../dist", emptyOutDir: true },
  plugins: [
    vue(),
    {
      name: "goshare-licenses",
      apply: "build",
      generateBundle() {
        // Go embeds dist/ in every release, including the scratch image.
        for (const [name, sourcePath] of [
          ["LICENSE", "../LICENSE"],
          ["THIRD_PARTY_NOTICES.txt", "../docs/THIRD_PARTY_NOTICES.txt"],
        ]) {
          this.emitFile({
            type: "asset",
            fileName: name === "LICENSE" ? "LICENSE.txt" : name,
            source: readFileSync(new URL(sourcePath, import.meta.url)),
          });
        }
      },
    },
  ],
  server: {
    proxy: { "/api": "http://127.0.0.1:8787", "/v1": "http://127.0.0.1:8787" },
  },
});
