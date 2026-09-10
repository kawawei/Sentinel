/**
 * @file main.tsx
 * @description 前端應用程式啟動入口 / Frontend Application Bootstrapper
 * @description_en Initializes React 18 Concurrent Root, mounts App, and loads styles
 * @description_zh 初始化 React 18 Concurrent Root 入口，載入 Tailwind 全域樣式並掛載 App
 */

import React from 'react';
import ReactDOM from 'react-dom/client';
import App from './App';
import './index.css';

// ========================================
// 掛載 React 應用程式 / Mount React Root
// ========================================
const rootElement = document.getElementById('root');

if (rootElement) {
  ReactDOM.createRoot(rootElement).render(
    <React.StrictMode>
      <App />
    </React.StrictMode>
  );
} else {
  console.error('[Sentinel] Root element not found in DOM.');
}
