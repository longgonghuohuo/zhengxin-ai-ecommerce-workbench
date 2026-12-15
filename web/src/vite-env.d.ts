/// <reference types="vite/client" />

declare const __NUWA_BUILD_SHA__: string

interface ImportMetaEnv {
  // API配置
  readonly VITE_API_BASE_URL: string
  readonly VITE_BASE_API: string
  readonly VITE_API_TIMEOUT: string

  // 应用配置
  readonly VITE_APP_TITLE: string
  readonly VITE_APP_LOGO: string

  // 认证配置
  readonly VITE_AUTH_STORAGE_KEY: string
  readonly VITE_AUTH_REFRESH_INTERVAL: string

  // 插件配置
  readonly VITE_PLUGIN_AUTO_LOAD: string
  readonly VITE_PLUGIN_DEV_MODE: string

  // 上传配置
  readonly VITE_UPLOAD_URL: string
  readonly VITE_MAX_UPLOAD_SIZE: string

  // WebSocket配置
  readonly VITE_WS_URL: string

  // 主题配置
  readonly VITE_DEFAULT_THEME: string
  readonly VITE_ENABLE_THEME_SWITCHER: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
