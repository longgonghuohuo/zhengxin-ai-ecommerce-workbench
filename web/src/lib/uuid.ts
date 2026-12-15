/**
 * UUID 生成（带降级）。
 *
 * crypto.randomUUID 仅在安全上下文（HTTPS 或 localhost）存在——
 * 局域网 IP 直连（http://192.168.x.x:3000）时为 undefined，裸调直接 TypeError
 * （实测导致移动端打开对外分享页无法发送消息：匿名访客 ID 生成即抛错）。
 * 非安全上下文降级用 getRandomValues 手搓 v4；连 crypto 都没有时用 Math.random 兜底。
 */
export function randomUUID(): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID()
  }
  if (typeof crypto !== 'undefined' && typeof crypto.getRandomValues === 'function') {
    const bytes = crypto.getRandomValues(new Uint8Array(16))
    bytes[6] = (bytes[6] & 0x0f) | 0x40 // version 4
    bytes[8] = (bytes[8] & 0x3f) | 0x80 // variant 10
    const hex = Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('')
    return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`
  }
  // 极端兜底（无 crypto 环境）：随机性弱，但保证不抛错
  return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, (c) => {
    const r = (Math.random() * 16) | 0
    const v = c === 'x' ? r : (r & 0x3) | 0x8
    return v.toString(16)
  })
}
