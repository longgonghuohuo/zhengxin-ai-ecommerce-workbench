import { copyText } from '@/lib/clipboard'
import { attachmentClipboardText, attachmentHtml, type AttachmentReference } from './attachment-transfer'

async function imagePng(url: string): Promise<Blob> {
  // Load an already-visible media URL without sending application authentication to its host.
  const image = new Image()
  image.crossOrigin = 'anonymous'
  image.src = url
  await image.decode()
  if (!image.naturalWidth || image.naturalWidth * image.naturalHeight > 40_000_000) {
    throw new Error('图片过大，无法写入系统图片剪贴板')
  }
  const canvas = document.createElement('canvas')
  canvas.width = image.naturalWidth
  canvas.height = image.naturalHeight
  const context = canvas.getContext('2d')
  if (!context) throw new Error('浏览器不支持图片复制')
  context.drawImage(image, 0, 0)
  return new Promise((resolve, reject) => canvas.toBlob(blob => blob ? resolve(blob) : reject(new Error('图片转换失败')), 'image/png'))
}

/** Documents retain metadata for website paste; images additionally write native PNG when supported. */
export async function copyAttachment(attachment: AttachmentReference): Promise<'image' | 'reference'> {
  if (navigator.clipboard?.write && typeof ClipboardItem !== 'undefined') {
    const formats = {
      'text/html': new Blob([attachmentHtml(attachment)], { type: 'text/html' }),
      'text/plain': new Blob([attachmentClipboardText(attachment)], { type: 'text/plain' }),
    }
    if (attachment.type.startsWith('image/')) {
      try {
        // Start clipboard.write in the original user gesture (required by Safari).
        await navigator.clipboard.write([new ClipboardItem({ ...formats, 'image/png': imagePng(attachment.url) })])
        return 'image'
      } catch (error) {
        console.warn('[attachment-copy] Native image copy failed; trying attachment reference', error)
      }
    }
    try {
      await navigator.clipboard.write([new ClipboardItem(formats)])
      return 'reference'
    } catch (error) {
      console.warn('[attachment-copy] Rich clipboard unavailable; trying text reference', error)
    }
  }
  if (await copyText(attachmentClipboardText(attachment))) return 'reference'
  throw new Error('浏览器未允许复制，请检查剪贴板权限后重试')
}
