import type { WhiteBgStatus } from '../types'
export const statusLabels: Record<WhiteBgStatus, string> = {
  queued: '等待处理',
  analyzing: '识别产品与瑕疵',
  generating: '正在生成白底精修图',
  checking: '正在核对背景与产品',
  succeeded: '图片已生成',
  failed: '生成失败',
}
export const checkLabels: Record<string, string> = {
  passed: '通过',
  needs_review: '待人工核对',
  failed: '发现不一致',
}
export const checkItemLabels: Record<string, string> = {
  background: '背景纯白',
  fidelity: '产品保真',
  cleanliness: '瑕疵清理',
  text: '包装文字',
}
