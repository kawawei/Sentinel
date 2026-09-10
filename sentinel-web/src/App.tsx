/**
 * @file App.tsx
 * @description 應用程式根組件 / Application Root Component
 * @description_en Root container providing obsidian dark theme and live war room page
 * @description_zh 系統根組件，承載深曜石黑工業主題與即時戰情中心頁面
 */

import React from 'react';
import { LiveViewPage } from '@/pages/live-view';

// ========================================
// 根組件實作 / Root App Implementation
// ========================================

export const App: React.FC = () => {
  return (
    <div className="w-screen h-screen bg-[#0B0F17] text-slate-100 overflow-hidden select-none">
      <LiveViewPage />
    </div>
  );
};

export default App;
