import { useEffect, useRef, useState } from 'react'

/**
 * 估算各平台图片模型的「典型耗时」(秒)。
 * 研究结论：本插件接入的图片平台都是「单次同步出图」——seedream/gpt-image 走 /images/generations|edits，
 * gemini/nano 走 chat/completions，平台都在一个阻塞响应里直接回成片，**不回进度百分比**(连任务式的
 * seedance 视频也只回 status 不回 %)。所以真实进度拿不到，这里按各平台真实延迟画平滑预估进度条。
 */
function etaSeconds(model: string): number {
  const m = (model || '').toLowerCase()
  if (m.includes('gpt-image') || m.includes('dall')) return 45 // 网关慢且常重试
  if (m.includes('gemini') || m.includes('nano') || m.includes('banana')) return 18
  if (m.includes('seedream') || m.includes('doubao') || m.includes('seedance')) return 14
  return 22
}

interface Args {
  id?: number
  status?: string
  /** 服务端 CreatedAt(ISO 字符串)，用它当起点刷新后进度也连续 */
  createdAt?: string
  model?: string
  /** 覆盖按模型推断的典型耗时(秒)，视频等长任务用 */
  etaSeconds?: number
}

interface ProgressState {
  active: boolean
  percent: number
  elapsed: number
  label: string
}

export function useGenerationProgress({ id, status, createdAt, model, etaSeconds: etaOverride }: Args): ProgressState {
  const active = status === 'pending' || status === 'processing'
  const [, tick] = useState(0)
  const startRef = useRef<{ id?: number; t: number }>({ t: 0 })

  // 新任务出现时确定起点：优先服务端 CreatedAt(刷新后连续)，异常则退回本地起点
  useEffect(() => {
    if (!active) return
    if (startRef.current.id !== id) {
      const parsed = createdAt ? Date.parse(createdAt) : NaN
      const valid = !isNaN(parsed) && Date.now() - parsed >= 0 && Date.now() - parsed < 30 * 60 * 1000
      startRef.current = { id, t: valid ? parsed : Date.now() }
    }
  }, [active, id, createdAt])

  // 平滑推进：每 400ms 触发一次重渲染重算 elapsed
  useEffect(() => {
    if (!active) return
    const timer = setInterval(() => tick((x) => x + 1), 400)
    return () => clearInterval(timer)
  }, [active])

  if (status === 'completed') return { active: false, percent: 100, elapsed: 0, label: '已完成' }
  if (!active) return { active: false, percent: 0, elapsed: 0, label: '' }

  const eta = etaOverride && etaOverride > 0 ? etaOverride : etaSeconds(model || '')
  const elapsed = Math.max(0, (Date.now() - startRef.current.t) / 1000)
  // 指数缓动逼近 95%（越接近越慢，符合「最后一公里」体感），完成时由 status 直接跳 100
  const percent = Math.min(95, Math.round((1 - Math.exp(-elapsed / (eta / 2.5))) * 95))
  const label = status === 'pending' ? '排队中' : '生成中'
  return { active: true, percent, elapsed, label }
}
