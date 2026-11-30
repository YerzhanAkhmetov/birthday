import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";

// Dev: фронт на 28473, запросы /api — в бэкенд (по умолчанию `make up` на 28480).
// Другой бэкенд: API_TARGET=http://127.0.0.1:38480 pnpm dev
// changeOrigin: false — Host остаётся localhost:28473 и совпадает с Origin (проверка CSRF в бэкенде).
export default defineConfig({
  plugins: [vue()],
  server: {
    host: "127.0.0.1",
    port: 28473,
    strictPort: true,
    proxy: {
      "/api": { target: process.env.API_TARGET ?? "http://127.0.0.1:28480", changeOrigin: false },
    },
  },
  build: { outDir: "dist", assetsInlineLimit: 0, sourcemap: false },
});
