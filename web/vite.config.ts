import { fileURLToPath, URL } from "node:url"

import tailwindcss from "@tailwindcss/vite"
import vue from "@vitejs/plugin-vue"
import Icons from "unplugin-icons/vite"
import { defineConfig } from "vitest/config"
import { compression } from "vite-plugin-compression2"

// Dev server: `gonix web serve --dev` listens on 127.0.0.1:7777 and Vite
// forwards /api to it. The build is embedded into the Go binary.
export default defineConfig({
  plugins: [
    vue(),
    tailwindcss(),
    Icons({ compiler: "vue3" }),
    // Pre-compressed copies next to each file; the Go server picks them by Accept-Encoding.
    compression({ algorithms: ["gzip", "brotliCompress"], exclude: [/\.(br|gz)$/, /\.(woff2?|png|jpe?g)$/], threshold: 512 }),
  ],
  resolve: { alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) } },
  server: {
    host: "127.0.0.1",
    port: 5173,
    proxy: { "/api": { target: "http://127.0.0.1:7777", changeOrigin: false } },
  },
  build: { sourcemap: false, target: "es2022", chunkSizeWarningLimit: 600 },
  test: { environment: "jsdom", globals: false },
})
