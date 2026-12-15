import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { beforeEach, expect, it, vi } from 'vitest'
import { MainImageFissionPage } from '@/plugins/main-image-fission/pages/main-image-fission-page'
import type { FissionAssetSummary } from '@/plugins/main-image-fission/types'

const { create } = vi.hoisted(() => ({ create: vi.fn() }))
vi.mock('@/hooks/useConfirmDialog', () => ({ useConfirmDialog: () => ({ confirm: vi.fn(), ConfirmDialog: () => null }) }))
vi.mock('@/plugins/main-image-fission/components', () => ({
  AnalysisPanel: () => null, CopyOptionsForm: () => null, PlanCard: () => null, RulePackSelector: () => null,
  SourceImageCard: ({ title, onChange }: { title: string; onChange: (asset: FissionAssetSummary) => void }) => {
    const id = ['产品白底图', '爆款参考图', '代言人人物画像', '代言人签名'].indexOf(title) + 1
    return <button onClick={() => onChange({ ID: id, name: title, originalFilename: `${id}.png`, mimeType: 'image/png', fileSize: 100, width: 512, height: 512, processingStatus: 'ready' })}>{title}</button>
  },
}))
vi.mock('@/plugins/main-image-fission/hooks', () => {
  const mutation = () => ({ isPending: false, mutate: vi.fn(), mutateAsync: vi.fn() })
  return {
    useFissionConfig: () => ({ data: { planCounts: [3, 4, 5], analysisAvailable: true, generationAvailable: true, generationModel: 'gpt-image-2', analysisModelId: 2, analysisModels: [{ id: 2, name: 'claude-opus-4-7', displayName: 'Claude Opus' }], rulePacks: [{ id: 'buv-xiaolvni', directions: [{ id: 'buv_product_hero', label: '换文案' }] }] } }),
    useFissionTask: () => ({ data: undefined }), useFissionTasks: () => ({ data: { list: [] } }),
    useCreateFissionTask: () => ({ isPending: false, mutateAsync: create }),
    useCreateFissionPlans: mutation, useDeleteFissionTask: mutation, useGenerateAllFissionPlans: mutation,
    useGenerateFissionPlan: mutation, useRetryFissionPlan: mutation, useRetryFissionTask: mutation,
    useUpdateFissionPlanBrief: mutation,
  }
})

beforeEach(() => create.mockReset().mockResolvedValue({ ID: 55 }))

it('submits all four asset roles and the selected analysis model only after the group is complete', async () => {
  render(<MemoryRouter><MainImageFissionPage /></MemoryRouter>)
  fireEvent.click(screen.getByRole('button', { name: '产品白底图' }))
  fireEvent.click(screen.getByRole('button', { name: '爆款参考图' }))
  fireEvent.click(screen.getByRole('button', { name: '代言人人物画像' }))
  expect(screen.getByRole('button', { name: '开始拆解参考图' })).toBeDisabled()
  expect(screen.getByRole('alert')).toHaveTextContent('同时上传')
  fireEvent.click(screen.getByRole('button', { name: '代言人签名' }))
  expect(screen.getByRole('button', { name: '开始拆解参考图' })).toBeEnabled()
  fireEvent.click(screen.getByRole('button', { name: '开始拆解参考图' }))
  await waitFor(() => expect(create).toHaveBeenCalledWith({ productAssetId: 1, referenceAssetId: 2, spokespersonAssetId: 3, spokespersonSignatureAssetId: 4, analysisModelId: 2, rulePack: 'buv-xiaolvni' }))
})

it('allows BUV fission without optional spokesperson assets and exposes no extra modes', async () => {
  render(<MemoryRouter><MainImageFissionPage /></MemoryRouter>)
  expect(screen.getByRole('heading', { name: 'BUV 小绿泥参考图裂变' })).toBeInTheDocument()
  expect(screen.queryByText('通用电商主图')).not.toBeInTheDocument()
  expect(screen.queryByText('保留原版，局部微调')).not.toBeInTheDocument()
  fireEvent.click(screen.getByRole('button', { name: '产品白底图' }))
  fireEvent.click(screen.getByRole('button', { name: '爆款参考图' }))
  expect(screen.getByRole('button', { name: '开始拆解参考图' })).toBeEnabled()
  fireEvent.click(screen.getByRole('button', { name: '开始拆解参考图' }))
  await waitFor(() => expect(create).toHaveBeenCalledWith({ productAssetId: 1, referenceAssetId: 2, spokespersonAssetId: undefined, spokespersonSignatureAssetId: undefined, analysisModelId: 2, rulePack: 'buv-xiaolvni' }))
})
