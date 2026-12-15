import { describe, expect, it } from 'vitest'
import type { WorkspaceTodayItem } from '../types'
import { resolveTodayAction, todayStatusMeta } from './workspace-today-action'

const base: WorkspaceTodayItem = {
  ID: 1,
  title: 'x',
  description: '',
  capabilityType: 'agent',
  agentUUID: 'agent-1',
  agentName: '教练',
  skillID: null,
  menuName: '',
  taskKeyword: '',
  sortOrder: 0,
  status: 'open',
  sessionID: '',
  scheduledTaskID: 0,
  lastRunAt: '',
}

describe('resolveTodayAction', () => {
  it('agent：未完成去新对话，已完成回到今日会话', () => {
    expect(resolveTodayAction(base, null)).toEqual({
      label: '去对话',
      target: '/agent/conversations?agentUUID=agent-1&new=true',
    })
    expect(resolveTodayAction({ ...base, status: 'done', sessionID: 's1' }, null)).toEqual({
      label: '查看对话',
      target: '/agent/conversations?sessionId=s1',
    })
  })

  it('scheduled：按 done / pending / unset 给出不同动作', () => {
    const sched = { ...base, capabilityType: 'scheduled' as const, agentUUID: null }
    expect(resolveTodayAction({ ...sched, status: 'done', sessionID: 's2' }, null).label).toBe('查看结果')
    expect(resolveTodayAction({ ...sched, status: 'pending' }, null)).toEqual({
      label: '管理任务',
      target: '/agent/conversations?view=scheduled',
    })
    expect(resolveTodayAction({ ...sched, status: 'unset' }, null).label).toBe('去创建')
  })

  it('tool：有权限打开，无权限不可用', () => {
    const tool = { ...base, capabilityType: 'tool' as const, menuName: 'RecruitmentWorkspace' }
    expect(resolveTodayAction(tool, '/recruitment/workspace')).toEqual({
      label: '打开工具',
      target: '/recruitment/workspace',
    })
    expect(resolveTodayAction(tool, null)).toEqual({ label: '暂无权限', target: null })
  })

  it('状态徽标只陈述事实', () => {
    expect(todayStatusMeta('done').label).toBe('今日已完成')
    expect(todayStatusMeta('open').label).toBe('待开始')
  })
})
