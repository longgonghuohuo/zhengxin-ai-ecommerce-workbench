import type { SKUStatus } from '../types'
export const statusLabels: Record<SKUStatus, string> = {
  queued: '等待处理',
  planning: '识别产品与规划画面',
  generating: '正在生成 1 张 SKU 图',
  checking: '正在核对商品与文字',
  succeeded: '图片已生成',
  failed: '生成失败',
}
