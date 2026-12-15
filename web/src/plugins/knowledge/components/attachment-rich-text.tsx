import { FileText, Film, ImageIcon } from 'lucide-react'

type AttachmentNode =
  | { type: 'text'; value: string }
  | { type: 'image'; value: string }
  | { type: 'video'; value: string }
  | { type: 'file'; value: string }

const attachmentTagToTypeMap = {
  图片: 'image',
  视频: 'video',
  文件: 'file',
} as const

const attachmentPattern = /<(图片|视频|文件)>([\s\S]*?)<\/\1>/g

export const parseAttachmentContent = (content?: string): AttachmentNode[] => {
  if (!content) {
    return []
  }

  const nodes: AttachmentNode[] = []
  let lastIndex = 0

  for (const match of content.matchAll(attachmentPattern)) {
    const index = match.index ?? 0

    if (index > lastIndex) {
      nodes.push({
        type: 'text',
        value: content.slice(lastIndex, index),
      })
    }

    const tagName = match[1] as keyof typeof attachmentTagToTypeMap
    const value = match[2]?.trim()
    if (value) {
      nodes.push({
        type: attachmentTagToTypeMap[tagName],
        value,
      })
    }

    lastIndex = index + match[0].length
  }

  if (lastIndex < content.length) {
    nodes.push({
      type: 'text',
      value: content.slice(lastIndex),
    })
  }

  return nodes.length > 0 ? nodes : [{ type: 'text', value: content }]
}

export const getAttachmentPlainText = (content?: string) =>
  parseAttachmentContent(content)
    .map((node) => {
      if (node.type === 'text') {
        return node.value
      }

      if (node.type === 'image') {
        return `[图片] ${node.value}`
      }

      if (node.type === 'video') {
        return `[视频] ${node.value}`
      }

      return `[文件] ${node.value}`
    })
    .join('')
    .trim()

interface AttachmentRichTextProps {
  content?: string
  compact?: boolean
}

export function AttachmentRichText({
  content,
  compact = false,
}: AttachmentRichTextProps) {
  const nodes = parseAttachmentContent(content)

  if (nodes.length === 0) {
    return null
  }

  return (
    <div className={`space-y-3 ${compact ? 'text-sm leading-6' : 'text-sm leading-7'}`}>
      {nodes.map((node, index) => {
        if (node.type === 'text') {
          const trimmedText = node.value.trim()
          if (!trimmedText) {
            return null
          }

          return (
            <div key={`${node.type}-${index}`} className="whitespace-pre-wrap break-words text-muted-foreground">
              {trimmedText}
            </div>
          )
        }

        if (node.type === 'image') {
          return (
            <a
              key={`${node.type}-${index}`}
              href={node.value}
              target="_blank"
              rel="noreferrer"
              className="block overflow-hidden rounded-2xl border bg-secondary transition hover:border-primary/40"
            >
              <div className="flex items-center gap-2 border-b px-3 py-2 text-xs text-muted-foreground">
                <ImageIcon className="h-4 w-4" />
                图片附件
              </div>
              <img
                src={node.value}
                alt="QA 附件图片"
                className={`w-full object-cover ${compact ? 'max-h-48' : 'max-h-80'}`}
              />
            </a>
          )
        }

        if (node.type === 'video') {
          return (
            <div
              key={`${node.type}-${index}`}
              className="overflow-hidden rounded-2xl border bg-secondary"
            >
              <div className="flex items-center gap-2 border-b px-3 py-2 text-xs text-muted-foreground">
                <Film className="h-4 w-4" />
                视频附件
              </div>
              <video
                controls
                preload="metadata"
                className={`w-full bg-black ${compact ? 'max-h-48' : 'max-h-80'}`}
              >
                <source src={node.value} />
              </video>
            </div>
          )
        }

        return (
          <a
            key={`${node.type}-${index}`}
            href={node.value}
            target="_blank"
            rel="noreferrer"
            className="flex items-center gap-3 rounded-2xl border bg-secondary px-4 py-3 text-sm text-muted-foreground transition hover:border-primary/40 hover:text-primary"
          >
            <FileText className="h-4 w-4 flex-shrink-0" />
            <span className="min-w-0 flex-1 truncate">{node.value}</span>
          </a>
        )
      })}
    </div>
  )
}
