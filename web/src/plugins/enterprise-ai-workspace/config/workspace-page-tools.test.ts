import { describe, expect, it } from 'vitest'
import { resolveWorkspacePageTools } from './workspace-page-tools'
import { WORKBENCH_TOOLS } from '@/plugins/agent/config/workbench-tools'

describe('retired recruitment entries', () => {
  it('does not restore recruitment tools even when a stale menu is provided', () => {
    const menus = [{ name: 'RecruitmentWorkspace', path: 'recruitment/workspace' }]
    expect(resolveWorkspacePageTools(menus)).toEqual([])
    expect(WORKBENCH_TOOLS.some((tool) => tool.menuName === 'RecruitmentWorkspace')).toBe(false)
  })
})
