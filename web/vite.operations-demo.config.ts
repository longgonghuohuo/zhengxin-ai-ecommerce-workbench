import { defineConfig, mergeConfig } from 'vite'
import base from './vite.config'
export default defineConfig((env) =>
  mergeConfig(typeof base === 'function' ? base(env) : base, {
    cacheDir: '../.operations-demo/vite-cache',
    server: {
      host: '127.0.0.1',
      port: 3014,
      strictPort: true,
      open: false,
      proxy: { '/api': { target: 'http://127.0.0.1:8894', changeOrigin: true, rewrite: (path: string) => path } },
    },
  })
)
