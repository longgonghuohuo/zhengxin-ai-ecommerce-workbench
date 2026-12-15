/// <reference types="vitest" />
// 单测配置独立成文件，不并进 vite.config.ts：
// vite.config 里挂了 workflow 插件的一大堆别名和 dev-server 代理，跑测试时全是无谓开销，
// 而测试需要的 jsdom / setupFiles 又是 build 时的噪音。两边只共享 '@' 这一个别名。
import path from 'path'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  resolve: {
    alias: { '@': path.resolve(__dirname, './src') },
  },
  test: {
    // 组件测试要 DOM；纯逻辑测试在 jsdom 下同样跑得通，
    // 不值得为了那点启动开销去拆两个 project 增加一层配置。
    environment: 'jsdom',
    setupFiles: ['./src/test/setup-dom.ts'],
    include: ['src/**/*.test.{ts,tsx}'],
    css: false,
  },
})
