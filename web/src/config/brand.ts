/**
 * 全站品牌信息
 *
 * 品牌名 / 全称 / Logo 统一在此配置，改名只需改这一处，
 * 避免散落在 Header / Sidebar / 登录页 / 初始化页 等处硬编码。
 *
 * 注意：index.html 的 <title> 是静态 HTML，无法 import 本文件，
 * 如需同步请一并修改 index.html。
 */
export const BRAND = {
  /** 品牌名（侧栏、登录页、页脚等展示用） */
  name: '女娲',
  /** 英文名（wordmark 等英文场景展示用） */
  nameEn: 'Nuwa V4',
  /** 标签页标题全称（document.title 默认值） */
  fullName: '女娲 · AI 原生开发底座',
  /** 站点描述（meta description） */
  description: 'AI 原生的全栈开发底座',
  /** Logo 路径。?v= 是缓存版本号：同路径换图必须升版本，否则老用户
   * （尤其 favicon 缓存，黏性可达数周）会一直看到旧图。index.html 的静态 favicon 需同步。 */
  logo: '/logo.png?v=20260825',
} as const

/** 品牌名简写，便于直接引用 */
export const APP_NAME = BRAND.name

/**
 * 各主域名对应的 ICP 备案号（页脚展示用）
 *
 * 按当前访问域名匹配：命中主域或其子域即展示对应备案号，
 * 未收录的域名（如本地开发 localhost）不展示。
 */
export const ICP_NUMBERS: Record<string, string> = {}

/** 取当前访问域名对应的 ICP 备案号，未配置返回空串 */
export function getIcpNumber(hostname: string = window.location.hostname): string {
  for (const [domain, icp] of Object.entries(ICP_NUMBERS)) {
    if (hostname === domain || hostname.endsWith(`.${domain}`)) return icp
  }
  return ''
}
