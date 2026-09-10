/**
 * @file vite-env.d.ts
 * @description Vite 環境變數型別定義 / Vite Environment Variables Type Definition
 * @description_en Provides TypeScript types for import.meta.env variables
 * @description_zh 提供 import.meta.env 環境變數的嚴格型別定義
 */

/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_API_BASE_URL?: string;
  readonly VITE_WHEP_BASE_URL?: string;
  readonly VITE_WS_TELEMETRY_URL?: string;
  readonly VITE_DEFAULT_STREAM_VISIBLE?: string;
  readonly VITE_DEFAULT_STREAM_THERMAL?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
