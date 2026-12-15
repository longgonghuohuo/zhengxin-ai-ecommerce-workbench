import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import type { FissionPlanItem } from '../types'
import { PlanCard } from './plan-card'

vi.mock('@/plugins/media-library/components', () => ({
  AuthImage: ({ alt }: { alt: string }) => <div role="img" aria-label={alt} />,
}))

const legacyGeneratedItem: FissionPlanItem = {
  plan: {
    ID: 1,
    CreatedAt: '',
    UpdatedAt: '',
    orgId: 1,
    taskId: 1,
    position: 1,
    title: '历史主图',
    status: 'failed',
    imagePrompt: '已存提示词',
    validation: [],
    newFormula: '',
    inherited: '',
    changed: '',
    targetsWeakness: '',
    sceneDesc: '石材台面',
    subjectDesc: '商品居中',
    atmosphere: '柔和侧光',
    composition: '视线落在包装',
    textOverlay: '标题：清爽洁面',
    textBlocks: [{ role: 'title', content: '清爽洁面', zone: '顶部' }],
    promptEditVersion: 1,
    promptDirty: false,
    modelName: '',
    errorMessage: '历史生成状态失败',
  },
  generated: {
    ID: 2,
    width: 1024,
    height: 1024,
    name: '主图',
    originalFilename: 'main.png',
    mimeType: 'image/png',
    fileSize: 100,
    processingStatus: 'ready',
  },
}

describe('PlanCard', () => {
  it('有生成素材时始终展示，并标记旧版流程', () => {
    render(
      <PlanCard
        item={legacyGeneratedItem}
        generationAvailable
        busy={false}
        onSaveBrief={vi.fn()}
        onGenerate={vi.fn()}
        onRetry={vi.fn()}
      />
    )

    expect(screen.getByRole('button', { name: '查看大图：历史主图' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '保存图片' })).toBeInTheDocument()
    expect(screen.getByText('旧版流程')).toBeInTheDocument()
    expect(screen.getByText('失败')).toBeInTheDocument()
  })

  it('原图合成人物遮挡文字时显示重新生成提示', () => {
    const overlapItem = {
      ...legacyGeneratedItem,
      plan: {
        ...legacyGeneratedItem.plan,
        status: 'succeeded',
        assetLockVersion: 'original-reviewed-v1',
        layoutReview: {
          pipeline: 'direct-v2',
          placement: { overlap: ['text'] },
        },
      },
    } as unknown as FissionPlanItem

    render(
      <PlanCard
        item={overlapItem}
        generationAvailable
        busy={false}
        onSaveBrief={vi.fn()}
        onGenerate={vi.fn()}
        onRetry={vi.fn()}
      />
    )

    expect(screen.getByText(/人物可能遮住文字/)).toBeInTheDocument()
    expect(screen.queryByText('肖像与签名已锁定 · 原图合成')).not.toBeInTheDocument()
  })
})
