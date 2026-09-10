/**
 * @file tailwind.config.js
 * @description Tailwind CSS 樣式配置 / Tailwind CSS Configuration
 * @description_en Defines Sentinel obsidian dark industrial theme colors, fonts, and animation
 * @description_zh 定義 Sentinel 深曜石黑安防工業主題色盤、字型與動畫特效
 */

/** @type {import('tailwindcss').Config} */
export default {
  content: [
    './index.html',
    './src/**/*.{js,ts,jsx,tsx}',
  ],
  darkMode: 'class',
  theme: {
    extend: {
      colors: {
        // 深曜石黑安防工業主題 / Obsidian Dark Industrial Theme
        obsidian: {
          bg: '#0B0F17',         // 主背景 / Main background
          surface: '#111827',    // 卡片表面 / Card surface
          elevated: '#1E293B',   // 凸起面板 / Elevated panel
          border: '#1E293B',     // 邊框 / Border
          borderLight: '#334155',// 高亮邊框 / Light border
        },
        alarm: {
          red: '#DC2626',        // 火警紅 (NFPA Level 1) / Fire alarm red
          yellow: '#F59E0B',     // 警示黃 (NFPA Supervisory) / Warning yellow
          blue: '#2563EB',       // 故障藍 (Trouble) / Trouble blue
          green: '#10B981',      // 正常綠 (Normal) / Normal green
        },
        thermal: {
          cyan: '#0D9488',       // 測溫青 / Thermometry cyan
          orange: '#EA580C',     // 高溫橙 / High temperature orange
          hot: '#EF4444',        // 極限紅 / Critical hot
        },
      },
      fontFamily: {
        mono: ['JetBrains Mono', 'Fira Code', 'Courier New', 'monospace'],
        sans: ['Inter', '-apple-system', 'BlinkMacSystemFont', 'Segoe UI', 'Roboto', 'sans-serif'],
      },
      animation: {
        'pulse-fast': 'pulse 1s cubic-bezier(0.4, 0, 0.6, 1) infinite',
        'ping-slow': 'ping 2s cubic-bezier(0, 0, 0.2, 1) infinite',
      },
    },
  },
  plugins: [],
};
