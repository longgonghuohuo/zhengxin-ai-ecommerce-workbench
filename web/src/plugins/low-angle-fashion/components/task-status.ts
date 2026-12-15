import type { LowAngleStatus } from '../types'
export const statusLabels: Record<LowAngleStatus, string> = {
  queued: '等待处理',
  analyzing: '识别产品外观',
  generating: '正在生成低角度广告图',
  checking: '正在核对产品与构图',
  succeeded: '图片已生成',
  failed: '生成失败',
}
export const checkLabels: Record<string, string> = {
  passed: '通过',
  needs_review: '待人工核对',
  failed: '发现不一致',
}
export const checkItemLabels: Record<string, string> = {
  composition: '低角度构图',
  anatomy: '模特与持握',
  fidelity: '产品保真',
  text: '包装文字',
}
