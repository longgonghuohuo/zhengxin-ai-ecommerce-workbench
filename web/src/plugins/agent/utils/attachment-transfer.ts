/** Browser attachment references: reuse uploaded URLs without uploading the same file again. */
export interface AttachmentReference {
  url: string
  name: string
  type: string
  size?: number
}
export const ATTACHMENT_MIME = 'application/x-nuwa-attachment+json'
const TEXT_PREFIX = 'nuwa-attachment:'
const mimeTypes: Record<string, string> = {
  png: 'image/png', jpg: 'image/jpeg', jpeg: 'image/jpeg', webp: 'image/webp', gif: 'image/gif',
  pdf: 'application/pdf', txt: 'text/plain', csv: 'text/csv', mp3: 'audio/mpeg', wav: 'audio/wav',
  mp4: 'video/mp4', webm: 'video/webm', doc: 'application/msword',
  docx: 'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
  xlsx: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
}

export function attachmentReference(value: unknown): AttachmentReference | null {
  if (!value || typeof value !== 'object') return null
  const item = value as Record<string, unknown>
  if (typeof item.url !== 'string') return null
  let url: URL
  try { url = new URL(item.url) } catch { return null } // Untrusted drag/clipboard input.
  if (!['https:', 'http:'].includes(url.protocol) || url.username || url.password) return null
  let filename = url.pathname.split('/').pop() || '附件'
  try { filename = decodeURIComponent(filename) } catch { /* Keep malformed filename verbatim. */ }
  const name = typeof item.name === 'string' && item.name ? item.name : filename
  const type = typeof item.type === 'string' && item.type
    ? item.type : mimeTypes[name.split('.').pop()?.toLowerCase() || ''] || 'application/octet-stream'
  return { url: item.url, name, type, ...(typeof item.size === 'number' && Number.isFinite(item.size) && item.size >= 0 ? { size: item.size } : {}) }
}

function parseReference(text: string): AttachmentReference | null {
  try { return attachmentReference(JSON.parse(text)) } catch { return null } // External payload may not be JSON.
}

export function attachmentHtml(attachment: AttachmentReference): string {
  const link = document.createElement('a')
  link.setAttribute('data-nuwa-attachment', encodeURIComponent(JSON.stringify(attachment)))
  link.href = attachment.url
  link.textContent = attachment.name
  return link.outerHTML
}

export function writeAttachmentDrag(data: DataTransfer, attachment: AttachmentReference): void {
  data.setData(ATTACHMENT_MIME, JSON.stringify(attachment))
  data.setData('text/html', attachmentHtml(attachment))
  data.setData('text/uri-list', attachment.url)
  data.setData('text/plain', attachment.url)
  data.effectAllowed = 'copy'
}

export function hasAttachmentDrag(data: DataTransfer | null): boolean {
  return Array.from(data?.types || []).some(t => ['Files', ATTACHMENT_MIME, 'text/uri-list', 'text/html'].includes(t))
}

export function readAttachmentTransfer(data: DataTransfer, source: 'drop' | 'paste'): AttachmentReference | null {
  const custom = data.getData(ATTACHMENT_MIME)
  if (custom) return parseReference(custom)
  const html = data.getData('text/html')
  if (html) {
    const doc = new DOMParser().parseFromString(html, 'text/html')
    const encoded = doc.querySelector('[data-nuwa-attachment]')?.getAttribute('data-nuwa-attachment')
    if (encoded) {
      try { return parseReference(decodeURIComponent(encoded)) } catch { return null }
    }
    // Native image drags from older open chat tabs carry HTML/URI, not a File.
    if (source === 'drop') {
      const img = doc.querySelector('img[src]')
      if (img) return attachmentReference({ url: img.getAttribute('src'), name: img.getAttribute('alt'), type: 'image/png' })
    }
  }
  const text = data.getData('text/plain')
  if (text.startsWith(TEXT_PREFIX)) return parseReference(text.slice(TEXT_PREFIX.length))
  if (source === 'drop') {
    const uri = data.getData('text/uri-list').split(/\r?\n/).find(line => line && !line.startsWith('#'))
    if (uri) return attachmentReference({ url: uri })
  }
  return null
}

export function attachmentClipboardText(attachment: AttachmentReference): string {
  return TEXT_PREFIX + JSON.stringify(attachment)
}
