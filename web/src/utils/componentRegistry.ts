/**
 * 组件注册工具
 *
 * 这个文件帮助后端开发者理解如何在菜单中配置组件路径
 *
 * ## 工作原理
 *
 * 1. **约定优于配置**：
 *    - 后端菜单中的 component 字段格式：`features/模块名/pages/页面名.tsx`
 *    - 前端会自动转换为：`@/features/模块名/pages/页面名`
 *
 * 2. **预定义映射**：
 *    - 对于特殊情况，可以在 `router.store.ts` 中的 `componentPathMap` 添加映射
 *
 * 3. **后备方案**：
 *    - 如果组件不存在，会显示占位符页面
 *
 * ## 使用示例
 *
 * ### 后端菜单配置示例：
 * ```go
 * {
 *   Path: "my-feature",
 *   Name: "myFeature",
 *   Component: "features/my-feature/pages/MyFeaturePage.tsx",
 *   Meta: {
 *     Title: "我的功能",
 *     Icon: "settings",
 *   },
 * }
 * ```
 *
 * ### 对应的前端文件结构：
 * ```
 * src/features/my-feature/
 * ├── api/
 * │   └── index.ts
 * ├── components/
 * │   └── MyFeatureForm.tsx
 * ├── hooks/
 * │   └── useMyFeatureQuery.ts
 * ├── pages/
 * │   └── MyFeaturePage.tsx  // 这个文件会被自动加载
 * └── types.ts
 * ```
 *
 * ### 页面组件导出格式：
 * ```tsx
 * // MyFeaturePage.tsx
 * export function MyFeaturePage() {
 *   return <div>我的功能页面</div>;
 * }
 *
 * // 或者默认导出
 * export default function MyFeaturePage() {
 *   return <div>我的功能页面</div>;
 * }
 * ```
 */

// 组件路径验证工具
export const validateComponentPath = (componentPath: string): boolean => {
  // 检查路径格式是否符合约定
  const pattern = /^features\/[a-z-]+\/pages\/[A-Z][a-zA-Z]+Page\.tsx$/
  return pattern.test(componentPath)
}

// 生成组件路径
export const generateComponentPath = (moduleName: string, pageName: string): string => {
  // 确保模块名是 kebab-case
  const kebabModuleName = moduleName.toLowerCase().replace(/[^a-z0-9]/g, '-')

  // 确保页面名是 PascalCase 并以 Page 结尾
  const pascalPageName = pageName.charAt(0).toUpperCase() + pageName.slice(1)
  const finalPageName = pascalPageName.endsWith('Page') ? pascalPageName : `${pascalPageName}Page`

  return `features/${kebabModuleName}/pages/${finalPageName}.tsx`
}

// 获取所有已注册的组件路径
export const getRegisteredComponents = (): string[] => {
  // 这里可以扩展为从构建时扫描文件系统生成
  return [
    'features/dashboard/pages/DashboardPage.tsx',
    'features/user/pages/UserPage.tsx',
    'features/role/pages/RolePage.tsx',
    'features/menu/pages/MenuPage.tsx',
    'features/api/pages/ApiPage.tsx',
    'features/dictionary/pages/DictionaryPage.tsx',
    'features/file/pages/FilePage.tsx',
    'features/system-monitor/pages/SystemMonitorPage.tsx',
    'features/plugins/pages/PluginMarketPage.tsx',
    'features/plugin-core/pages/PluginCorePage.tsx',
    'features/profile/pages/ProfilePage.tsx',
    'features/system-settings/pages/SystemSettingsPage.tsx',
    'features/operation/pages/OperationPage.tsx',
    'features/system-params/pages/SystemParamsPage.tsx',
  ]
}

// 开发时的组件路径检查工具
export const checkComponentExists = async (componentPath: string): Promise<boolean> => {
  try {
    const actualPath = `@/${componentPath.replace(/\.tsx$/, '')}`
    await import(/* @vite-ignore */ actualPath)
    return true
  } catch {
    return false
  }
}

/**
 * 开发者指南
 *
 * ## 添加新页面的步骤：
 *
 * 1. **创建页面组件**：
 *    ```bash
 *    mkdir -p src/features/my-feature/{api,components,hooks,pages}
 *    ```
 *
 * 2. **实现页面组件**：
 *    ```tsx
 *    // src/features/my-feature/pages/MyFeaturePage.tsx
 *    export function MyFeaturePage() {
 *      return <div>我的功能</div>;
 *    }
 *    ```
 *
 * 3. **后端添加菜单**：
 *    ```go
 *    {
 *      Path: "my-feature",
 *      Component: "features/my-feature/pages/MyFeaturePage.tsx",
 *      Meta: { Title: "我的功能" },
 *    }
 *    ```
 *
 * 4. **（可选）添加路径映射**：
 *    如果需要特殊处理，在 `router.store.ts` 的 `componentPathMap` 中添加：
 *    ```ts
 *    "features/my-feature/pages/MyFeaturePage.tsx": "@/features/my-feature/pages/MyFeaturePage"
 *    ```
 *
 * ## 注意事项：
 *
 * - 组件必须使用函数组件（Function Component）
 * - 支持默认导出和命名导出
 * - 页面组件名建议以 `Page` 结尾
 * - 模块名使用 kebab-case（如：my-feature）
 * - 页面名使用 PascalCase（如：MyFeaturePage）
 */
