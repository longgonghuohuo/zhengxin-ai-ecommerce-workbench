import 'reflect-metadata'
import { createRoot } from 'react-dom/client'
import { enableMapSet } from 'immer'
import './index.css'
import App from './App.tsx'
import { startReleaseVersionMonitor } from './lib/release-version'
import { registerAnnotationAgent } from './plugins/annotation-agent/register'

// 启用 Immer 的 MapSet 插件，支持 Map 和 Set 数据结构
enableMapSet()
registerAnnotationAgent()
startReleaseVersionMonitor()

// 发版后，已打开的旧版页面懒加载的 chunk 已被新构建替换（hash 变了），动态 import 会失败。
// 捕获 Vite 的 preloadError 自动整页刷新拉取新版；10 秒内只刷一次，持续失败则放行给错误页，避免死循环。
const CHUNK_RELOAD_AT_KEY = 'nuwa:chunk-reload-at'
window.addEventListener('vite:preloadError', (event) => {
  const lastReloadAt = Number(sessionStorage.getItem(CHUNK_RELOAD_AT_KEY) ?? '0')
  if (Date.now() - lastReloadAt < 10_000) return
  sessionStorage.setItem(CHUNK_RELOAD_AT_KEY, String(Date.now()))
  console.warn('[bootstrap] chunk 加载失败，自动刷新拉取新版本:', event.payload)
  event.preventDefault()
  window.location.reload()
})

createRoot(document.getElementById('root')!).render(<App />)
