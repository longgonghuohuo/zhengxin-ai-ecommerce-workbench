import type { AuditMessage, AuditMessagePart } from '../types'

export interface AuditImage {
  url: string
  alt: string
}

interface ImageGeneratorResult {
  image_urls?: unknown
  image_url?: unknown
}

function safeImageURL(value: unknown): string {
  if (typeof value !== 'string') return ''
  const url = value.trim()
  if (!url) return ''
  const normalizedURL = url.toLowerCase()
  if (normalizedURL.startsWith('data:image/svg+xml')) return ''
  if (
    normalizedURL.startsWith('https://') ||
    normalizedURL.startsWith('http://') ||
    url.startsWith('//') ||
    url.startsWith('/') ||
    normalizedURL.startsWith('data:image/')
  ) {
    return url
  }
  return ''
}

function messagePartImageURL(part: AuditMessagePart): string {
  return safeImageURL(part.image_url?.url || part.image_url?.URL || part.url || part.URL)
}

function parseImageGeneratorResult(output: unknown): ImageGeneratorResult | null {
  if (output && typeof output === 'object' && !Array.isArray(output)) {
    return output as ImageGeneratorResult
  }
  if (typeof output !== 'string' || !output.trim()) return null

  try {
    const parsed: unknown = JSON.parse(output)
    return parsed && typeof parsed === 'object' && !Array.isArray(parsed)
      ? (parsed as ImageGeneratorResult)
      : null
  } catch (error) {
    console.warn('[conversation-audit] 生图工具结果解析失败:', error)
    return null
  }
}

export function extractAuditMessageContent(message: AuditMessage): {
  text: string
  images: AuditImage[]
} {
  const parts = Array.isArray(message.content) ? message.content : []
  const text = parts
    .filter((part) => part.type === 'text' && part.text)
    .map((part) => part.text)
    .join('\n')

  const images: AuditImage[] = []
  const seen = new Set<string>()
  let messageImageIndex = 0
  let generatedImageIndex = 0

  const appendImage = (rawURL: unknown, source: 'message' | 'generated') => {
    const url = safeImageURL(rawURL)
    if (!url || seen.has(url)) return
    seen.add(url)
    if (source === 'generated') {
      generatedImageIndex += 1
      images.push({ url, alt: `生成图片 ${generatedImageIndex}` })
      return
    }
    messageImageIndex += 1
    images.push({ url, alt: `消息图片 ${messageImageIndex}` })
  }

  for (const part of parts) {
    if (part.type === 'image_url') {
      appendImage(messagePartImageURL(part), 'message')
    }
  }

  for (const step of Array.isArray(message.steps) ? message.steps : []) {
    if (step.type !== 'tool' || step.name !== 'image_generator') continue
    const result = parseImageGeneratorResult(step.output)
    if (!result) continue

    if (Array.isArray(result.image_urls)) {
      for (const url of result.image_urls) appendImage(url, 'generated')
    }
    appendImage(result.image_url, 'generated')
  }

  return { text, images }
}
