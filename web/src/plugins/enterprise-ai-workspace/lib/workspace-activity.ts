export interface WorkspaceActivity {
  id: string
  taskTitle: string
  source: 'home' | 'capability'
  actionAt: string
}

interface LegacyWorkspaceActivity {
  id?: string
  assetName?: string
  actionAt?: string
}

const STORAGE_KEY = 'nuwa-enterprise-ai-workspace-activities-v1'

const todayKey = (date = new Date()) => date.toLocaleDateString('sv-SE')

export function readWorkspaceActivities(): WorkspaceActivity[] {
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY)
    if (!raw) return []
    const parsed = JSON.parse(raw) as Array<WorkspaceActivity | LegacyWorkspaceActivity>
    if (!Array.isArray(parsed)) return []
    return parsed
      .map((item) => {
        const legacy = item as LegacyWorkspaceActivity
        const current = item as WorkspaceActivity
        const taskTitle = current.taskTitle || legacy.assetName || ''
        const actionAt = current.actionAt || legacy.actionAt || ''
        if (!taskTitle || !actionAt) return null
        return {
          id: current.id || legacy.id || `${actionAt}-${taskTitle}`,
          taskTitle,
          source: current.source || ('capability' as const),
          actionAt,
        }
      })
      .filter((item): item is WorkspaceActivity => Boolean(item))
      .filter((item) => todayKey(new Date(item.actionAt)) === todayKey())
  } catch (error) {
    console.warn('读取企业 AI 工作台今日记录失败', error)
    return []
  }
}

export function recordWorkspaceActivity(
  activity: Omit<WorkspaceActivity, 'id' | 'actionAt'>
): WorkspaceActivity[] {
  const current = readWorkspaceActivities()
  const next = [
    {
      ...activity,
      id: `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`,
      actionAt: new Date().toISOString(),
    },
    ...current,
  ].slice(0, 50)
  try {
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(next))
  } catch (error) {
    console.warn('保存企业 AI 工作台今日记录失败', error)
  }
  return next
}
