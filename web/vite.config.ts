import process from 'node:process';
import { fileURLToPath, URL } from 'node:url';
import vue from '@vitejs/plugin-vue';
import { defineConfig } from 'vite';

// Алиасы импортов — как в шаблоне Mechta (решение 15): app, pages, domains, shared; legacy — экраны до переноса.
const src = (dir: string) => fileURLToPath(new URL(`./src/${dir}`, import.meta.url));

// Dev: фронт на 28473, запросы /api — в бэкенд (по умолчанию `make up` на 28480).
// Другой бэкенд: API_TARGET=http://127.0.0.1:38480 pnpm dev
// changeOrigin: false — Host остаётся localhost:28473 и совпадает с Origin (проверка CSRF в бэкенде).
export default defineConfig({
  plugins: [
    vue(),
  ],
  resolve: {
    alias: {
      app: src('app'),
      pages: src('pages'),
      domains: src('domains'),
      shared: src('shared'),
      legacy: src('legacy'),
    },
  },
  server: {
    host: '127.0.0.1',
    port: 28473,
    strictPort: true,
    proxy: {
      '/api': { target: process.env.API_TARGET ?? 'http://127.0.0.1:28480', changeOrigin: false },
    },
  },
  build: { outDir: 'dist', assetsInlineLimit: 0, sourcemap: false },
});
