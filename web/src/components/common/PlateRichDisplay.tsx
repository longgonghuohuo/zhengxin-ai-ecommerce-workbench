import React from 'react'
import type { Value } from 'platejs'
import { createSlateEditor, serializeHtml } from 'platejs'
import {
  BlockquotePlugin,
  BoldPlugin,
  H1Plugin,
  H2Plugin,
  H3Plugin,
  ItalicPlugin,
  UnderlinePlugin,
  StrikethroughPlugin,
  CodePlugin,
} from '@platejs/basic-nodes/react'
import { LinkPlugin } from '@platejs/link/react'
import { ImagePlugin } from '@platejs/media/react'

import { cn } from '@/lib/utils'

interface PlateRichDisplayProps {
  value?: string
  className?: string
  placeholder?: string
}

export const PlateRichDisplay: React.FC<PlateRichDisplayProps> = ({
  value = '',
  className,
  placeholder = '暂无内容',
}) => {
  const [html, setHtml] = React.useState<string>('')

  React.useEffect(() => {
    const convertToHtml = () => {
      if (!value) {
        setHtml(`<p>${placeholder}</p>`)
        return
      }

      try {
        const parsed = JSON.parse(value)
        if (!Array.isArray(parsed) || parsed.length === 0) {
          setHtml(`<p>${placeholder}</p>`)
          return
        }

        // 手动转换为HTML
        let htmlResult = ''

        parsed.forEach((node: any) => {
          switch (node.type) {
            case 'p':
              const text =
                node.children
                  ?.map((child: any) => {
                    if (child.text) {
                      let content = child.text
                      // 处理文本格式
                      if (child.bold) content = `<strong>${content}</strong>`
                      if (child.italic) content = `<em>${content}</em>`
                      if (child.underline) content = `<u>${content}</u>`
                      if (child.strikethrough) content = `<s>${content}</s>`
                      if (child.code) content = `<code>${content}</code>`
                      return content
                    }
                    return ''
                  })
                  .join('') || ''
              htmlResult += `<p>${text}</p>`
              break

            case 'h1':
              const h1Text = node.children?.map((child: any) => child.text).join('') || ''
              htmlResult += `<h1>${h1Text}</h1>`
              break

            case 'h2':
              const h2Text = node.children?.map((child: any) => child.text).join('') || ''
              htmlResult += `<h2>${h2Text}</h2>`
              break

            case 'h3':
              const h3Text = node.children?.map((child: any) => child.text).join('') || ''
              htmlResult += `<h3>${h3Text}</h3>`
              break

            case 'blockquote':
              const quoteText = node.children?.map((child: any) => child.text).join('') || ''
              htmlResult += `<blockquote>${quoteText}</blockquote>`
              break

            case 'img':
              if (node.url) {
                htmlResult += `<img src="${node.url}" alt="${node.alt || ''}" ${node.width ? `width="${node.width}"` : ''} style="max-width: 100%; height: auto; border-radius: 6px;" />`
              }
              break

            default:
              // 默认处理为段落
              const defaultText = node.children?.map((child: any) => child.text).join('') || ''
              if (defaultText) {
                htmlResult += `<p>${defaultText}</p>`
              }
          }
        })

        setHtml(htmlResult || `<p>${placeholder}</p>`)
      } catch (error) {
        console.error('Failed to parse value:', error)
        setHtml(`<p>${placeholder}</p>`)
      }
    }

    convertToHtml()
  }, [value, placeholder])

  return (
    <div
      className={cn('prose prose-sm max-w-none', className)}
      dangerouslySetInnerHTML={{ __html: html }}
    />
  )
}

export default PlateRichDisplay
