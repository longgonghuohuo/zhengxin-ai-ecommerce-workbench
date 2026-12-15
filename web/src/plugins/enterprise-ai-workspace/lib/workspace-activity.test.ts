import { beforeEach, describe, expect, it } from 'vitest'
import { readWorkspaceActivities, recordWorkspaceActivity } from './workspace-activity'

const STORAGE_KEY = 'nuwa-enterprise-ai-workspace-activities-v1'

describe('workspace activity', () => {
  beforeEach(() => {
    window.localStorage.clear()
  })

  it('记录从首页发起的事项', () => {
    const result = recordWorkspaceActivity({
      taskTitle: '整理客户跟进重点',
      source: 'home',
    })

    expect(result[0]).toMatchObject({
      taskTitle: '整理客户跟进重点',
      source: 'home',
    })
    expect(readWorkspaceActivities()).toEqual(result)
  })

  it('兼容读取旧版能力打开记录', () => {
    window.localStorage.setItem(
      STORAGE_KEY,
      JSON.stringify([
        {
          id: 'legacy-1',
          assetName: '客户跟进总结智能体',
          businessModule: '客户跟进',
          assetType: 'agent',
          actionAt: new Date().toISOString(),
        },
      ])
    )

    expect(readWorkspaceActivities()).toEqual([
      expect.objectContaining({
        id: 'legacy-1',
        taskTitle: '客户跟进总结智能体',
        source: 'capability',
      }),
    ])
  })
})
