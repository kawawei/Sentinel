/**
 * @file vite.config.ts
 * @description Vite 構建與開發伺服器配置 / Vite build and dev server configuration
 * @description_en Configures React plugin, path aliases, dev server port, and reverse proxy
 * @description_zh 配置 React 插件、路徑別名、開發伺服器埠號與反向代理
 */

import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import path from 'path';

// ========================================
// Vite 配置導出 / Vite Configuration Export
// ========================================
export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
    },
  },
  server: {
    host: '0.0.0.0',
    port: 3000,
    watch: {
      usePolling: true, // 支援 Docker 容器內熱重載 / Container HMR
    },
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
      '/ws': {
        target: 'ws://localhost:8080',
        ws: true,
      },
    },
  },
});
