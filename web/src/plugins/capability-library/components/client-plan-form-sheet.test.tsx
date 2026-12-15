import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { renderWithProviders } from '@/test/render'
import type { CapabilityAsset, ClientPlanMatchContext } from '../types'
import { ClientPlanFormSheet } from './client-plan-form-sheet'

describe('ClientPlanFormSheet', () => {
  it('carries the diagnosis snapshot into a staged multi-agent plan', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    const onSave = vi.fn()
    const matchContext: ClientPlanMatchContext = {
      customerProfiles: ['xiaohongshu'],
      platforms: ['小红书'],
      businessModules: ['IP与内容'],
      scenes: ['爆款笔记', '爆款标题'],
      primaryScene: '爆款笔记',
      primaryCategories: ['服饰鞋包'],
      secondaryCategories: ['内衣'],
      products: ['无痕内衣'],
      currentStage: 'pilot',
      owner: '',
      successMetric: '',
      availableMaterials: '',
    }
    const asset = {
      ID: 18,
      name: '小红书爆款笔记智能体',
      assetType: 'agent',
      businessModule: 'IP与内容',
      scene: '爆款笔记',
      primaryCategory: '通用',
      secondaryCategory: '跨品类通用',
      masterContent: '公共母版',
      matchGroup: 'primary-scene',
      matchScore: 350,
      matchReasons: ['直达 S 级首战：爆款笔记'],
    } as CapabilityAsset

    renderWithProviders(
      <ClientPlanFormSheet
        open
        onOpenChange={vi.fn()}
        assets={[asset]}
        matchContext={matchContext}
        onSave={onSave}
      />
    )

    expect(await screen.findByText('S级首战：爆款笔记')).toBeInTheDocument()
    await user.type(screen.getByRole('textbox', { name: '客户/项目名称' }), '内衣客户 A')
    await user.click(screen.getByRole('button', { name: '保存多智能体方案' }))

    expect(onSave).toHaveBeenCalledWith(
      expect.objectContaining({
        customerName: '内衣客户 A',
        matchContext,
        items: [
          expect.objectContaining({
            assetID: 18,
            priority: 'S级首战',
            reason: '直达 S 级首战：爆款笔记',
            adaptedContent: '公共母版',
          }),
        ],
      })
    )
  })
})
