import React from 'react'
import { cn } from '@/lib/utils'
import { iconRegistry, iconNames, iconsByPlugin } from './registry'

interface SvgIconProps {
  name: string
  color?: string
  className?: string
  size?: number | string
  [key: string]: any
}

/**
 * 解析 SVG 字符串并提取路径和属性
 */
const parseSvgContent = (svgContent: string) => {
  // 清理 SVG 内容
  const cleanContent = svgContent
    .replace(/<\?xml[^>]*\?>/g, '')
    .replace(/<!DOCTYPE[^>]*>/g, '')
    .trim()

  // 提取 viewBox
  const viewBoxMatch = cleanContent.match(/viewBox="([^"]*)"/)
  const viewBox = viewBoxMatch ? viewBoxMatch[1] : '0 0 1024 1024'

  // 支持的 SVG 元素类型
  const supportedElements = ['path', 'circle', 'rect', 'ellipse', 'line', 'polyline', 'polygon']
  const elements: Array<{ type: string; props: Record<string, any> }> = []

  // 解析每种元素类型
  supportedElements.forEach((elementType) => {
    const regex = new RegExp(`<${elementType}([^>]*)(?:/>|></${elementType}>)`, 'g')
    const matches = cleanContent.matchAll(regex)

    for (const match of matches) {
      const attributesString = match[1]
      const props: Record<string, any> = {}

      // 解析属性
      const attributeRegex = /(\w+)="([^"]*)"/g
      let attrMatch
      while ((attrMatch = attributeRegex.exec(attributesString)) !== null) {
        const [, name, value] = attrMatch
        props[name] = value
      }

      // 确保有 fill 属性
      if (!props.fill) {
        props.fill = 'currentColor'
      }

      elements.push({
        type: elementType,
        props,
      })
    }
  })

  return { viewBox, elements }
}

/**
 * 渲染 SVG 元素
 */
const renderSvgElement = (
  element: { type: string; props: Record<string, any> },
  index: number,
  color: string
) => {
  const { type, props } = element

  // 处理 fill 颜色，但不包含 key
  const processedProps = {
    ...props,
    fill: props.fill === 'currentColor' ? color : props.fill,
  }

  switch (type) {
    case 'path':
      return <path key={index} {...processedProps} />
    case 'circle':
      return <circle key={index} {...processedProps} />
    case 'rect':
      return <rect key={index} {...processedProps} />
    case 'ellipse':
      return <ellipse key={index} {...processedProps} />
    case 'line':
      return <line key={index} {...processedProps} />
    case 'polyline':
      return <polyline key={index} {...processedProps} />
    case 'polygon':
      return <polygon key={index} {...processedProps} />
    default:
      return null
  }
}

/**
 * SVG图标组件
 * 支持系统图标和插件图标
 * 使用安全的 React 元素创建方式，避免 dangerouslySetInnerHTML
 *
 * @example
 * // 系统图标
 * <SvgIcon name="user" />
 *
 * // 插件图标
 * <SvgIcon name="organizational-organization" />
 */
export const SvgIcon: React.FC<SvgIconProps> = ({
  name,
  color = 'currentColor',
  className,
  size,
  ...props
}) => {
  // 检查图标是否存在
  const iconInfo = iconRegistry[name]

  if (!iconInfo) {
    console.warn(`SVG icon "${name}" not found. Available icons:`, iconNames)
    return (
      <span
        className={cn('text-muted-foreground inline-block', className)}
        style={{
          width: size || '1em',
          height: size || '1em',
          color,
          ...props.style,
        }}
        title={`Icon "${name}" not found`}
      >
        ?
      </span>
    )
  }

  // 解析 SVG 内容
  const { viewBox, elements } = parseSvgContent(iconInfo.content)

  return (
    <svg
      className={cn('svg-icon', className)}
      viewBox={viewBox}
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      {...props}
    >
      {elements.map((element, index) => renderSvgElement(element, index, color))}
    </svg>
  )
}

/**
 * 获取所有可用的图标名称
 */
export const getAvailableIcons = (): string[] => {
  return iconNames
}

/**
 * 检查图标是否存在
 */
export const hasIcon = (name: string): boolean => {
  return iconNames.includes(name)
}

/**
 * 按插件分组获取图标
 */
export const getIconsByPlugin = (): Record<string, string[]> => {
  return iconsByPlugin
}

/**
 * SVG Sprite 加载器组件
 * 用于初始化SVG图标系统
 */
export const SvgSpriteLoader: React.FC = () => {
  return null // 这个组件不需要渲染任何内容，只是为了兼容性
}

export default SvgIcon
