import { defineConfig, loadEnv } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'
import { execFileSync } from 'node:child_process'
import path from 'path'
import { componentScannerPlugin } from './vite-plugins/component-scanner'
import { svgIconLoaderPlugin } from './vite-plugins/svg-icon-loader'

const gitShaPattern = /^[0-9a-f]{40}$/

const resolveBuildSha = () => {
  const configuredSha = process.env.NUWA_BUILD_SHA?.trim().toLowerCase()
  if (configuredSha && gitShaPattern.test(configuredSha)) return configuredSha

  try {
    const gitSha = execFileSync('git', ['rev-parse', 'HEAD'], {
      cwd: __dirname,
      encoding: 'utf8',
    })
      .trim()
      .toLowerCase()
    return gitShaPattern.test(gitSha) ? gitSha : 'development'
  } catch (error) {
    console.warn('[vite] 无法读取 Git SHA，版本自动刷新仅在正式构建中启用:', error)
    return 'development'
  }
}

// https://vite.dev/config/
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  const buildSha = mode === 'production' ? resolveBuildSha() : 'development'
  const extraAllowedHosts = (env.VITE_ALLOWED_HOSTS || '')
    .split(',')
    .map((host) => host.trim())
    .filter(Boolean)

  return {
    base: env.VITE_PUBLIC_BASE || '/',
    define: {
      __NUWA_BUILD_SHA__: JSON.stringify(buildSha),
    },
    plugins: [
      react({
        babel: {
          plugins: [
            ['@babel/plugin-proposal-decorators', { legacy: true }],
            ['@babel/plugin-proposal-class-properties', { loose: true }],
          ],
        },
      }),
      tailwindcss(),
      componentScannerPlugin(),
      svgIconLoaderPlugin(),
    ],
    resolve: {
      alias: {
        // 基础路径映射 - 项目根路径
        '@': path.resolve(__dirname, './src'),
        // node-registries 专用别名（插件隔离）
        '@/node-registries': path.resolve(__dirname, './src/plugins/workflow/node-registries'),
        // Workflow stubs - 插件内部依赖
        '@coze-arch/bot-icons': path.resolve(__dirname, './src/plugins/workflow/stubs/bot-icons'),
        '@coze-arch/i18n': path.resolve(__dirname, './src/plugins/workflow/stubs/i18n.tsx'),
        '@coze-arch/i18n/i18n-provider': path.resolve(
          __dirname,
          './src/plugins/workflow/stubs/i18n.tsx'
        ),
        '@coze-arch/bot-semi': path.resolve(__dirname, './src/plugins/workflow/stubs/bot-semi'),
        '@coze-arch/bot-flags': path.resolve(__dirname, './src/plugins/workflow/stubs/bot-flags'),
        '@coze-arch/hooks': path.resolve(__dirname, './src/plugins/workflow/stubs/hooks'),
        '@coze-workflow/base': path.resolve(
          __dirname,
          './src/plugins/workflow/stubs/workflow-base'
        ),
        '@coze-workflow/nodes': path.resolve(
          __dirname,
          './src/plugins/workflow/stubs/workflow-nodes'
        ),
      },
    },
    // 添加优化依赖配置
    optimizeDeps: {
      // 排除有问题的依赖
      exclude: ['mui-material-styles'],
    },
    // 添加构建配置
    build: {
      commonjsOptions: {
        include: [/node_modules/],
        transformMixedEsModules: true,
      },
      rollupOptions: {
        input: {
          main: path.resolve(__dirname, 'index.html'),
        },
      },
    },
    // 添加 ESBuild 配置来处理特殊字符
    esbuild: {
      charset: 'utf8',
      legalComments: 'none',
    },
    server: {
      host: '0.0.0.0', // 监听所有 IP 地址
      port: 3000,
      open: true,
      allowedHosts: [
        '.cpolar.top', // 允许所有 cpolar 子域名
        '.cpolar.cn', // 允许所有 cpolar 子域名
        '.vicp.fun', // 允许内网穿透 vicp.fun 子域名
        'localhost',
        ...extraAllowedHosts,
      ],
      proxy: {
        // 代理 /api 请求到后端
        '/api': {
          target: env.VITE_API_BASE_URL || 'http://localhost:8888',
          changeOrigin: true,
          rewrite: (path) => path.replace(/^\/api/, ''),
        },
      },
    },
  }
})
