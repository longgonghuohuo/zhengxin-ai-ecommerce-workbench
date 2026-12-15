/**
 * 剪贴板复制（带降级）。
 *
 * navigator.clipboard 仅在安全上下文（HTTPS 或 localhost）存在——
 * 局域网 IP 直连（http://192.168.x.x:3000）时它是 undefined，裸调必失败。
 * 本工具先走标准 API，不可用/失败时降级为隐藏 textarea + document.execCommand('copy')。
 *
 * 返回是否复制成功；调用方按返回值给 toast，不需要再 try/catch。
 */
export async function copyText(text: string): Promise<boolean> {
  if (typeof navigator !== 'undefined' && navigator.clipboard && window.isSecureContext) {
    try {
      await navigator.clipboard.writeText(text)
      return true
    } catch {
      // 继续走降级
    }
  }
  try {
    const textarea = document.createElement('textarea')
    textarea.value = text
    textarea.setAttribute('readonly', '')
    textarea.style.position = 'fixed'
    textarea.style.top = '0'
    textarea.style.left = '0'
    textarea.style.opacity = '0'
    textarea.style.pointerEvents = 'none'
    document.body.appendChild(textarea)
    textarea.focus()
    textarea.select()
    const ok = document.execCommand('copy')
    document.body.removeChild(textarea)
    return ok
  } catch {
    return false
  }
}
