import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { renderWithProviders } from '@/test/render'
import { WorkbenchPanel } from './workbench-panel'
import type { Workbench } from '../types/workbench'

const { navigate, bans } = vi.hoisted(() => ({ navigate: vi.fn(), bans: vi.fn(async () => []) }))
vi.mock('react-router-dom', async (importOriginal) => ({ ...await importOriginal<typeof import('react-router-dom')>(), useNavigate: () => navigate }))
vi.mock('@/store/router.store', () => ({ useMenus: () => [
  { name: 'ViralVideoReplicatorWorkbench', path: '/video', component: 'plugins/video/workbench.tsx' },
  { name: 'AgentList', path: '/agents', component: 'plugins/agent/agent-page.tsx' },
  { name: 'AgentSkill', path: '/skills', component: 'plugins/agent/agent-skill-page.tsx' },
] }))
vi.mock('../api/workbench', () => ({ getMyToolBans: bans }))
vi.mock('./workbench-recent-creations', () => ({ WorkbenchRecentCreations: () => null }))

describe('WorkbenchPanel scene categories', () => {
  it('同类三种入口同框、总数正确、角标与点击行为保留', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    const onStartChat = vi.fn()
    const onStartSkill = vi.fn()
    const data: Workbench = { myAgents: [], defaultAgentUUID: 'default', groups: [{
      category: { ID: 1, CreatedAt: '', UpdatedAt: '', DeletedAt: '', key: 'video-content', name: '短视频与直播', tone: 'rose', sortOrder: 1, status: 1 },
      agents: [{ ID: 10, CreatedAt: '', UpdatedAt: '', DeletedAt: '', uuid: 'video-agent', name: '视频拆解助理', visibilityScope: 'organization' }], total: 1,
      skills: [{ ID: 20, CreatedAt: '', UpdatedAt: '', DeletedAt: '', content: '', name: '小红书视频 Skill', description: '测试技能', status: 1 }], skillTotal: 1,
    }] }
    renderWithProviders(<WorkbenchPanel data={data} onStartChat={onStartChat} onStartSkill={onStartSkill} />)
    await waitFor(() => expect(bans).toHaveBeenCalled())
    expect(screen.getByRole('button', { name: /短视频与直播.*3 个/ })).toBeInTheDocument()
    expect(screen.getByText('组织定制')).toBeInTheDocument()
    expect(screen.getByText('技能', { exact: true })).toBeInTheDocument()
    expect(screen.getByText('工具', { exact: true })).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /视频拆解助理/ }))
    expect(onStartChat).toHaveBeenCalledWith('video-agent')
    await user.click(screen.getByRole('button', { name: /小红书视频 Skill/ }))
    expect(onStartSkill).toHaveBeenCalledWith('小红书视频 Skill')
    await user.click(screen.getByRole('button', { name: /爆款短视频/ }))
    expect(navigate).toHaveBeenCalledWith('/video')
  })

  it('没有智能体和技能的视频分类仍展示工具', async () => {
    const data: Workbench = { myAgents: [], defaultAgentUUID: 'default', groups: [{
      category: { ID: 1, CreatedAt: '', UpdatedAt: '', DeletedAt: '', key: 'video-content', name: '短视频与直播', tone: 'rose', sortOrder: 1, status: 1 },
      agents: [], total: 0, skills: [], skillTotal: 0,
    }] }
    renderWithProviders(<WorkbenchPanel data={data} onStartChat={vi.fn()} onStartSkill={vi.fn()} />)
    expect(await screen.findByRole('button', { name: /短视频与直播.*1 个/ })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /爆款短视频/ })).toBeInTheDocument()
    expect(screen.queryByText('工具箱', { exact: true })).not.toBeInTheDocument()
  })
})
