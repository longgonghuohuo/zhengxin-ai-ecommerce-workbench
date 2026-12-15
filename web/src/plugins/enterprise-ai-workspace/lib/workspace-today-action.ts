import type { WorkspaceTodayItem, WorkspaceTodayStatus } from '../types'

export interface TodayAction {
  /** 按钮文案（按载体 + 状态区分动作词） */
  label: string
  /** 站内跳转目标；null 表示当前用户无法执行（如页面工具无权限） */
  target: string | null
}

export interface TodayStatusMeta {
  label: string
  tone: 'done' | 'pending' | 'muted'
}

/** 状态徽标文案只陈述可证明的事实 */
export function todayStatusMeta(status: WorkspaceTodayStatus): TodayStatusMeta {
  switch (status) {
    case 'done':
      return { label: '今日已完成', tone: 'done' }
    case 'pending':
      return { label: '待运行', tone: 'pending' }
    case 'unset':
      return { label: '未设置', tone: 'muted' }
    default:
      return { label: '待开始', tone: 'muted' }
  }
}

/**
 * 把今日工作条目解析成一个动作：
 * - agent：已完成 → 查看对话；否则 → 去对话（新会话）
 * - scheduled：已完成且有会话 → 查看结果；待运行 → 管理任务；未设置 → 去创建
 * - skill：打开 Skill
 * - tool：有权限 → 打开工具；无权限 → 不可用
 */
export function resolveTodayAction(
  item: WorkspaceTodayItem,
  toolPath: string | null
): TodayAction {
  switch (item.capabilityType) {
    case 'agent': {
      if (item.status === 'done' && item.sessionID) {
        return { label: '查看对话', target: `/agent/conversations?sessionId=${encodeURIComponent(item.sessionID)}` }
      }
      if (item.agentUUID) {
        return {
          label: '去对话',
          target: `/agent/conversations?agentUUID=${encodeURIComponent(item.agentUUID)}&new=true`,
        }
      }
      return { label: '去对话', target: '/agent/conversations?new=true' }
    }
    case 'scheduled': {
      if (item.status === 'done' && item.sessionID) {
        return { label: '查看结果', target: `/agent/conversations?sessionId=${encodeURIComponent(item.sessionID)}` }
      }
      if (item.status === 'pending') {
        return { label: '管理任务', target: '/agent/conversations?view=scheduled' }
      }
      return { label: '去创建', target: '/agent/conversations?view=scheduled' }
    }
    case 'skill':
      return item.skillID
        ? { label: '打开 Skill', target: `/agent/skill-detail?id=${item.skillID}` }
        : { label: '打开 Skill', target: null }
    case 'tool':
      return toolPath ? { label: '打开工具', target: toolPath } : { label: '暂无权限', target: null }
    default:
      return { label: '去处理', target: null }
  }
}
