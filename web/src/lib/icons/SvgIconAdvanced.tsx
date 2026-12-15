import React, { useMemo } from 'react'
import { cn } from '@/lib/utils'
import { iconRegistry, iconNames, iconsByPlugin } from './registry'

interface SvgIconProps {
  name: string
  color?: string
  className?: string
  size?: number | string
  [key: string]: any
}

interface ParsedSvgElement {
  type: string
  props: Record<string, any>
}

interface ParsedSvgContent {
  viewBox: string
  elements: ParsedSvgElement[]
}

// 解析结果缓存
const parseCache = new Map<string, ParsedSvgContent>()

/**
 * 解析 SVG 字符串并提取所有元素和属性
 */
const parseSvgContent = (svgContent: string): ParsedSvgContent => {
  // 检查缓存
  if (parseCache.has(svgContent)) {
    return parseCache.get(svgContent)!
  }

  // 清理 SVG 内容
  const cleanContent = svgContent
    .replace(/<\?xml[^>]*\?>/g, '')
    .replace(/<!DOCTYPE[^>]*>/g, '')
    .replace(/\r\n/g, '')
    .replace(/\n/g, '')
    .trim()

  // 提取 viewBox
  const viewBoxMatch = cleanContent.match(/viewBox="([^"]*)"/)
  const viewBox = viewBoxMatch ? viewBoxMatch[1] : '0 0 1024 1024'

  // 支持的 SVG 元素类型
  const supportedElements = [
    'path',
    'circle',
    'rect',
    'ellipse',
    'line',
    'polyline',
    'polygon',
    'g',
    'defs',
    'use',
  ]

  const elements: ParsedSvgElement[] = []

  // 解析每种元素类型
  supportedElements.forEach((elementType) => {
    const regex = new RegExp(`<${elementType}([^>]*?)(?:/>|>.*?</${elementType}>)`, 'g')
    let match

    while ((match = regex.exec(cleanContent)) !== null) {
      const attributesString = match[1]
      const props: Record<string, any> = {}

      // 解析属性
      const attributeRegex = /(\w+(?:-\w+)*)="([^"]*)"/g
      let attrMatch

      while ((attrMatch = attributeRegex.exec(attributesString)) !== null) {
        const [, name, value] = attrMatch
        // 转换属性名为 React 格式
        const reactPropName =
          name === 'class'
            ? 'className'
            : name.includes('-')
              ? name.replace(/-([a-z])/g, (_, letter) => letter.toUpperCase())
              : name
        props[reactPropName] = value
      }

      // 确保有 fill 属性（除了某些不需要的元素）
      if (!props.fill && !['defs', 'g', 'use'].includes(elementType)) {
        props.fill = 'currentColor'
      }

      elements.push({
        type: elementType,
        props,
      })
    }
  })

  const result = { viewBox, elements }

  // 缓存结果
  parseCache.set(svgContent, result)

  return result
}

/**
 * 渲染 SVG 元素
 */
const renderSvgElement = (
  element: ParsedSvgElement,
  index: number,
  color: string
): React.ReactElement | null => {
  const { type, props } = element

  // 处理 fill 颜色
  const processedProps = {
    ...props,
    fill: props.fill === 'currentColor' ? color : props.fill,
    key: `${type}-${index}`,
  }

  // 移除不需要的属性
  if ('class' in processedProps) {
    delete (processedProps as any).class
  }

  switch (type) {
    case 'path':
      return <path {...processedProps} />
    case 'circle':
      return <circle {...processedProps} />
    case 'rect':
      return <rect {...processedProps} />
    case 'ellipse':
      return <ellipse {...processedProps} />
    case 'line':
      return <line {...processedProps} />
    case 'polyline':
      return <polyline {...processedProps} />
    case 'polygon':
      return <polygon {...processedProps} />
    case 'g':
      return <g {...processedProps} />
    case 'defs':
      return <defs {...processedProps} />
    case 'use':
      return <use {...processedProps} />
    default:
      console.warn(`Unsupported SVG element type: ${type}`)
      return null
  }
}

/**
 * 高级 SVG 图标组件
 * 特性：
 * - 不使用 dangerouslySetInnerHTML
 * - 支持多种 SVG 元素类型
 * - 解析结果缓存
 * - 更好的错误处理
 * - 性能优化
 *
 * @example
 * // 系统图标
 * <SvgIconAdvanced name="user" />
 *
 * // 插件图标
 * <SvgIconAdvanced name="organizational-organization" />
 *
 * // 自定义样式
 * <SvgIconAdvanced name="user" size={24} color="#ff0000" className="my-icon" />
 */
export const SvgIconAdvanced: React.FC<SvgIconProps> = ({
  name,
  color = 'currentColor',
  className,
  size,
  ...props
}) => {
  // 检查图标是否存在
  const iconInfo = iconRegistry[name]

  // 使用 useMemo 优化解析性能
  const parsedContent = useMemo(() => {
    if (!iconInfo) return null

    try {
      return parseSvgContent(iconInfo.content)
    } catch (error) {
      console.error(`Error parsing SVG icon "${name}":`, error)
      return null
    }
  }, [iconInfo, name])

  if (!iconInfo || !parsedContent) {
    console.warn(`SVG icon "${name}" not found or failed to parse. Available icons:`, iconNames)
    return (
      <span
        className={cn('text-muted-foreground inline-flex items-center justify-center', className)}
        style={{
          width: size || '1em',
          height: size || '1em',
          color,
          fontSize: '0.75em',
          ...props.style,
        }}
        title={`Icon "${name}" not found`}
      >
        ?
      </span>
    )
  }

  const { viewBox, elements } = parsedContent

  return (
    <svg
      className={cn('svg-icon', className)}
      style={{
        width: typeof size === 'number' ? `${size}px` : size || '1em',
        height: typeof size === 'number' ? `${size}px` : size || '1em',
        color,
        display: 'inline-block',
        verticalAlign: 'middle',
        ...props.style,
      }}
      viewBox={viewBox}
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      role="img"
      aria-label={`${name} icon`}
      {...props}
    >
      {elements.map((element, index) => renderSvgElement(element, index, color))}
    </svg>
  )
}

/**
 * 清除解析缓存
 */
export const clearSvgParseCache = (): void => {
  parseCache.clear()
}

/**
 * 获取缓存统计信息
 */
export const getSvgCacheStats = (): { size: number; keys: string[] } => {
  return {
    size: parseCache.size,
    keys: Array.from(parseCache.keys()).map((key) => key.substring(0, 50) + '...'),
  }
}

export default SvgIconAdvanced
