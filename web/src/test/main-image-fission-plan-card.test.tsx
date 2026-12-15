import { fireEvent, screen, waitFor } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { PlanCard } from '@/plugins/main-image-fission/components/plan-card'
import type { FissionPlanItem } from '@/plugins/main-image-fission/types'
import { renderWithProviders } from '@/test/render'

const { download, notifyError } = vi.hoisted(() => ({ download: vi.fn(), notifyError: vi.fn() }))
vi.mock('@/plugins/main-image-fission/utils', async (original) => ({ ...await original<object>(), downloadFissionAsset: download }))
vi.mock('@/plugins/media-library/components', () => ({ AuthImage: ({ alt }: { alt: string }) => <img alt={alt} /> }))
vi.mock('sonner', () => ({ toast: { success: vi.fn(), error: notifyError } }))

const item: FissionPlanItem = {
  plan: {
    ID: 7,
    CreatedAt: '',
    UpdatedAt: '',
    orgId: 1,
    taskId: 1,
    position: 1,
    newFormula: 'S6×P3×N1',
    title: '控油利益点版',
    inherited: '',
    changed: '',
    targetsWeakness: '',
    sceneDesc: '',
    subjectDesc: '',
    atmosphere: '',
    composition: '',
    textOverlay: '主标题：祛痘神器',
    textBlocks: [{ role: 'title', content: '祛痘神器', zone: '顶部' }],
    imagePrompt: '【素材保真】……',
    validation: [
      { level: 'error', rule: '违禁词', detail: '图上文字命中「祛痘」' },
      { level: 'warn', rule: '背景可能越界', detail: '场景包含水花' },
    ],
    promptEditVersion: 1,
    promptDirty: false,
    status: 'blocked',
    modelName: '',
    errorMessage: '',
  },
}

describe('PlanCard', () => {
  it('展示服务端 error 和 warn，并阻断单个生图', () => {
    renderWithProviders(
      <PlanCard
        item={item}
        generationAvailable
        busy={false}
        onSaveBrief={vi.fn()}
        onGenerate={vi.fn()}
        onRetry={vi.fn()}
      />
    )

    expect(screen.getByText('阻断 · 违禁词')).toBeInTheDocument()
    expect(screen.getByText('警告 · 背景可能越界')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '生成主图' })).toBeDisabled()
  })
})

const generatedItem: FissionPlanItem = {
  plan: { ...item.plan, status: 'succeeded', validation: [] },
  generated: { ID: 91, name: '成图', originalFilename: 'result.png', mimeType: 'image/png', fileSize: 100, width: 1024, height: 1024, processingStatus: 'ready' },
}
const showResult = () => renderWithProviders(<PlanCard item={generatedItem} generationAvailable busy={false} onSaveBrief={vi.fn()} onGenerate={vi.fn()} onRetry={vi.fn()} />)

it('历史碰撞失败显示简洁重试说明，不再显示已就绪', async () => {
  const retry = vi.fn().mockResolvedValue(undefined)
  const failed: FissionPlanItem = { ...generatedItem, plan: { ...generatedItem.plan, status: 'failed', errorMessage: '商品或文字侵入代言人组合位置，已停止合成，避免改变原格式或遮挡' } }
  renderWithProviders(<PlanCard item={failed} generationAvailable busy={false} onSaveBrief={vi.fn()} onGenerate={vi.fn()} onRetry={retry} />)
  expect(screen.getByText(/侵入代言人/)).toBeInTheDocument()
  expect(screen.queryByText('方案已就绪，等待生成')).not.toBeInTheDocument()
  expect(screen.getByRole('button', { name: `查看大图：${item.plan.title}` })).toBeVisible()
  fireEvent.click(screen.getByRole('button', { name: '重新生成' }))
  await waitFor(() => expect(retry).toHaveBeenCalledWith(7))
})

it('保存正确素材并显示下载失败，之后可重试', async () => {
  download.mockRejectedValueOnce(new Error('下载失败测试'))
  const warn = vi.spyOn(console, 'warn').mockImplementation(() => undefined)
  showResult()
  fireEvent.click(screen.getByRole('button', { name: '保存图片' }))
  expect(download).toHaveBeenCalledWith(91, 'result.png')
  expect(screen.getByRole('button', { name: '正在保存…' })).toBeDisabled()
  await waitFor(() => expect(notifyError).toHaveBeenCalledWith('下载失败测试'))
  expect(screen.getByRole('button', { name: '保存图片' })).toBeEnabled()
  warn.mockRestore()
})

it('点击缩略图可查看大图并保存', () => {
  showResult()
  fireEvent.click(screen.getByRole('button', { name: `查看大图：${item.plan.title}` }))
  expect(screen.getByRole('dialog')).toBeVisible()
  expect(screen.getByRole('img', { name: `${item.plan.title} · 大图` })).toBeVisible()
  expect(screen.getByRole('button', { name: '保存图片' })).toBeVisible()
})

it('仅有服务端合成标记的成图显示原图锁定，历史成图不误标', () => {
  const { rerender } = renderWithProviders(<PlanCard item={generatedItem} generationAvailable busy={false} onSaveBrief={vi.fn()} onGenerate={vi.fn()} onRetry={vi.fn()} />)
  expect(screen.queryByText('肖像与签名已锁定 · 原图合成')).not.toBeInTheDocument()
  const locked = { ...generatedItem, plan: { ...generatedItem.plan, assetLockVersion: 'original-reviewed-v1' } }
  rerender(<PlanCard item={locked} generationAvailable busy={false} onSaveBrief={vi.fn()} onGenerate={vi.fn()} onRetry={vi.fn()} />)
  expect(screen.getByText('肖像与签名已锁定 · 原图合成')).toBeVisible()
})

it('拦截过额外人物并重出的成图显示说明，普通成图不显示', () => {
  const { rerender } = renderWithProviders(<PlanCard item={generatedItem} generationAvailable busy={false} onSaveBrief={vi.fn()} onGenerate={vi.fn()} onRetry={vi.fn()} />)
  expect(screen.queryByText(/已拦截图片模型多画的人物/)).not.toBeInTheDocument()
  const blocked = { ...generatedItem, plan: { ...generatedItem.plan, assetLockVersion: 'original-reviewed-v1', layoutReview: { pipeline: 'direct-v2', extraPerson: { detected: 1, regenerated: true } } } }
  rerender(<PlanCard item={blocked} generationAvailable busy={false} onSaveBrief={vi.fn()} onGenerate={vi.fn()} onRetry={vi.fn()} />)
  expect(screen.getByText(/已拦截图片模型多画的人物并自动重出 1 次/)).toBeVisible()
  expect(screen.getByText('肖像与签名已锁定 · 原图合成')).toBeVisible()
})
