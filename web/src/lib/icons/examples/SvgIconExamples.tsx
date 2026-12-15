import React from 'react'
import { SvgIcon } from '../SvgIcon'
import { SvgIconAdvanced, clearSvgParseCache, getSvgCacheStats } from '../SvgIconAdvanced'
import { getAvailableIcons, hasIcon, getIconsByPlugin } from '../SvgIcon'

/**
 * SVG 图标使用示例
 * 展示如何使用不同的 SVG 图标组件
 */
export const SvgIconExamples: React.FC = () => {
  const availableIcons = getAvailableIcons()
  const iconsByPlugin = getIconsByPlugin()

  const handleClearCache = () => {
    clearSvgParseCache()
    console.log('SVG parse cache cleared')
  }

  const handleShowCacheStats = () => {
    const stats = getSvgCacheStats()
    console.log('Cache stats:', stats)
  }

  return (
    <div className="p-6 space-y-8">
      <h1 className="text-2xl font-bold mb-6">SVG 图标使用示例</h1>

      {/* 基础用法 */}
      <section>
        <h2 className="text-xl font-semibold mb-4">基础用法</h2>
        <div className="flex items-center gap-4 mb-4">
          <SvgIcon name="user" />
          <SvgIcon name="user" size={24} />
          <SvgIcon name="user" size={32} color="#c96442" />
          <SvgIcon
            name="user"
            size={40}
            color="#ef4444"
            className="hover:scale-110 transition-transform"
          />
        </div>

        <div className="bg-secondary p-4 rounded-lg">
          <code className="text-sm">
            {`<SvgIcon name="user" />
<SvgIcon name="user" size={24} />
<SvgIcon name="user" size={32} color="#c96442" />
<SvgIcon name="user" size={40} color="#ef4444" className="hover:scale-110 transition-transform" />`}
          </code>
        </div>
      </section>

      {/* 高级组件用法 */}
      <section>
        <h2 className="text-xl font-semibold mb-4">高级组件用法（带缓存优化）</h2>
        <div className="flex items-center gap-4 mb-4">
          <SvgIconAdvanced name="user" />
          <SvgIconAdvanced name="model-manager-llm" size={24} />
          <SvgIconAdvanced name="organizational-organization" size={32} color="#10b981" />
          <SvgIconAdvanced name="voice-clone-clone" size={40} color="#b86b4f" />
        </div>

        <div className="bg-secondary p-4 rounded-lg">
          <code className="text-sm">
            {`<SvgIconAdvanced name="user" />
<SvgIconAdvanced name="model-manager-llm" size={24} />
<SvgIconAdvanced name="organizational-organization" size={32} color="#10b981" />
<SvgIconAdvanced name="voice-clone-clone" size={40} color="#b86b4f" />`}
          </code>
        </div>
      </section>

      {/* 错误处理 */}
      <section>
        <h2 className="text-xl font-semibold mb-4">错误处理</h2>
        <div className="flex items-center gap-4 mb-4">
          <SvgIcon name="non-existent-icon" />
          <SvgIconAdvanced name="another-non-existent-icon" size={24} />
        </div>

        <div className="bg-secondary p-4 rounded-lg">
          <code className="text-sm">
            {`<SvgIcon name="non-existent-icon" />
<SvgIconAdvanced name="another-non-existent-icon" size={24} />`}
          </code>
        </div>
      </section>

      {/* 可用图标列表 */}
      <section>
        <h2 className="text-xl font-semibold mb-4">可用图标</h2>
        <div className="grid grid-cols-2 md:grid-cols-4 gap-4 mb-4">
          {availableIcons.map((iconName) => (
            <div key={iconName} className="flex items-center gap-2 p-2 border rounded">
              <SvgIconAdvanced name={iconName} size={20} />
              <span className="text-sm truncate">{iconName}</span>
            </div>
          ))}
        </div>
      </section>

      {/* 按插件分组的图标 */}
      <section>
        <h2 className="text-xl font-semibold mb-4">按插件分组</h2>
        {Object.entries(iconsByPlugin).map(([pluginName, icons]) => (
          <div key={pluginName} className="mb-4">
            <h3 className="text-lg font-medium mb-2">{pluginName}</h3>
            <div className="flex flex-wrap gap-2">
              {icons.map((iconName) => (
                <div key={iconName} className="flex items-center gap-1 p-2 bg-secondary rounded">
                  <SvgIconAdvanced name={iconName} size={16} />
                  <span className="text-xs">{iconName}</span>
                </div>
              ))}
            </div>
          </div>
        ))}
      </section>

      {/* 工具函数 */}
      <section>
        <h2 className="text-xl font-semibold mb-4">工具函数</h2>
        <div className="space-y-2 mb-4">
          <p>检查图标是否存在: hasIcon("user") = {hasIcon('user').toString()}</p>
          <p>检查不存在的图标: hasIcon("fake-icon") = {hasIcon('fake-icon').toString()}</p>
          <p>可用图标数量: {availableIcons.length}</p>
        </div>

        <div className="flex gap-2">
          <button
            onClick={handleShowCacheStats}
            className="px-4 py-2 bg-primary text-white rounded hover:bg-primary"
          >
            显示缓存统计
          </button>
          <button
            onClick={handleClearCache}
            className="px-4 py-2 bg-red-500 text-white rounded hover:bg-red-600"
          >
            清除缓存
          </button>
        </div>
      </section>

      {/* 性能对比 */}
      <section>
        <h2 className="text-xl font-semibold mb-4">性能对比</h2>
        <div className="bg-yellow-50 p-4 rounded-lg">
          <h3 className="font-medium mb-2">优势：</h3>
          <ul className="list-disc list-inside space-y-1 text-sm">
            <li>✅ 不使用 dangerouslySetInnerHTML，更安全</li>
            <li>✅ 支持多种 SVG 元素类型（path, circle, rect 等）</li>
            <li>✅ 解析结果缓存，提高性能</li>
            <li>✅ 更好的错误处理和调试信息</li>
            <li>✅ 支持无障碍访问（aria-label, role）</li>
            <li>✅ TypeScript 类型安全</li>
          </ul>
        </div>
      </section>
    </div>
  )
}

export default SvgIconExamples
