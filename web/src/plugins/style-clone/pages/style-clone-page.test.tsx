import { act, fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { StylePreset } from '../types'
import { StyleClonePage } from './style-clone-page'

const testState = vi.hoisted(() => ({
  analyzeError: null as Error | null,
  analyzeMutate: vi.fn(),
  analyzeProductMutate: vi.fn(),
  generateMutate: vi.fn(),
  saveMutate: vi.fn(),
  uploadedImages: [
    { id: '1', url: 'https://example.com/1.png' },
    { id: '2', url: 'https://example.com/2.png' },
    { id: '3', url: 'https://example.com/3.png' },
  ],
  productImages: [{ id: 'product-1', url: 'https://example.com/jacket.png' }],
}))

vi.mock('@/plugins/ai-image-gen/components/multi-image-uploader', () => ({
  MultiImageUploader: ({
    label,
    maxCount,
    showOrder,
    maxFileSizeMB,
    acceptedMimeTypes,
    onImagesChange,
  }: {
    label: string
    maxCount: number
    showOrder?: boolean
    maxFileSizeMB?: number
    acceptedMimeTypes?: string[]
    onImagesChange: (images: Array<{ id: string; url: string }>) => void
  }) => (
    <button
      type="button"
      aria-label={`上传${label}`}
      data-max-count={maxCount}
      data-show-order={String(Boolean(showOrder))}
      data-max-file-size={maxFileSizeMB}
      data-accepted-mime-types={acceptedMimeTypes?.join(',')}
      onClick={() =>
        onImagesChange(label === '产品事实图' ? testState.productImages : testState.uploadedImages)
      }
    >
      {label}
    </button>
  ),
}))

vi.mock('@/plugins/model-manager/components', () => ({
  MediaModelSelector: ({
    onChange,
    onSelect,
  }: {
    onChange: (id: string) => void
    onSelect: (model: { name: string }) => void
  }) => (
    <button
      onClick={() => {
        onChange('1')
        onSelect({ name: 'test-image-model' })
      }}
    >
      模型选择
    </button>
  ),
}))

vi.mock('@/plugins/ai-image-gen/components/aspect-ratio-picker', () => ({
  AspectRatioPicker: () => <div>比例选择</div>,
}))

vi.mock('../components', () => ({
  DecomposeTable: () => null,
  ReferenceAnalysisEvidence: () => null,
  StyleTableLibrary: ({ onApplyPreset }: { onApplyPreset: (preset: StylePreset) => void }) => (
    <button
      onClick={() =>
        onApplyPreset({
          key: 'ccd-night',
          version: 'v1',
          name: 'CCD',
          category: '街拍',
          tags: [],
          description: '预设描述',
          referenceImageUrls: [],
          rules: [],
          samples: [],
          suitableFor: [],
          avoid: [],
          provenance: 'AI 示例',
          stylePrompt: '官方规则',
        })
      }
    >
      测试套用官方预设
    </button>
  ),
  StylePresetDetail: ({ preset }: { preset: StylePreset }) => <div>官方详情：{preset.name}</div>,
}))

vi.mock('../hooks/use-style-clone', () => ({
  useAnalyzeReference: () => ({
    mutate: testState.analyzeMutate,
    isPending: false,
    isError: Boolean(testState.analyzeError),
    error: testState.analyzeError,
  }),
  useAnalyzeProduct: () => ({ mutate: testState.analyzeProductMutate, isPending: false }),
  useBatchGenerate: () => ({ mutate: testState.generateMutate, isPending: false }),
  useTaskStatus: () => ({ data: { items: [] } }),
  useCreateStyleTable: () => ({ mutate: testState.saveMutate, isPending: false }),
  useStyleTables: () => ({ data: { list: [], total: 0 }, isLoading: false }),
  useDeleteStyleTable: () => ({ mutate: vi.fn(), isPending: false }),
}))

describe('StyleClonePage multi-reference workflow', () => {
  beforeEach(() => {
    testState.analyzeError = null
    testState.analyzeMutate.mockReset()
    testState.analyzeProductMutate.mockReset()
    testState.generateMutate.mockReset()
    testState.saveMutate.mockReset()
    testState.uploadedImages = [
      { id: '1', url: 'https://example.com/1.png' },
      { id: '2', url: 'https://example.com/2.png' },
      { id: '3', url: 'https://example.com/3.png' },
    ]
  })

  it('keeps a failed analysis visible and lets the user retry with uploaded images', () => {
    testState.analyzeError = new Error('默认视觉模型已不可用，请联系管理员')
    render(<StyleClonePage />)
    fireEvent.click(screen.getByRole('button', { name: '上传风格对标样本' }))
    expect(screen.getByRole('alert')).toHaveTextContent('默认视觉模型已不可用')
    const retry = screen.getByRole('button', { name: '联合拆解 3 张参考图' })
    expect(retry).toBeEnabled()
    fireEvent.click(retry)
    expect(testState.analyzeMutate).toHaveBeenCalledOnce()
    expect(screen.getByRole('button', { name: '批量出图（4 版）' })).toBeDisabled()
  })

  it('keeps the selected official preset when an older reference analysis returns, and clears it on switching back', () => {
    render(<StyleClonePage />)
    fireEvent.click(screen.getByRole('button', { name: '上传风格对标样本' }))
    fireEvent.click(screen.getByRole('button', { name: '联合拆解 3 张参考图' }))
    const callbacks = testState.analyzeMutate.mock.calls[0][1]
    fireEvent.click(screen.getByRole('button', { name: '测试套用官方预设' }))
    act(() =>
      callbacks.onSuccess({
        fields: { styleOverall: '旧结果' },
        perImage: [],
        consensusGenes: [],
        styleSummary: '旧结果',
        regenPrompt: '旧结果',
        stylePrompt: '旧提示词',
        analysisVersion: 'multi-reference-v2',
        analysisProof: 'proof',
      })
    )
    expect(screen.getByText('官方详情：CCD')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '上传风格对标样本' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '存入风格库' })).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: '上传参考图反推' }))
    expect(screen.queryByText('官方详情：CCD')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: '还需 3 张参考图' })).toBeDisabled()
    expect(screen.getByPlaceholderText('拆解完成后自动生成，可手动微调')).toHaveValue('')
  })

  it('ignores a stale save response after selecting an official preset', () => {
    render(<StyleClonePage />)
    fireEvent.click(screen.getByRole('button', { name: '上传风格对标样本' }))
    fireEvent.click(screen.getByRole('button', { name: '联合拆解 3 张参考图' }))
    act(() =>
      testState.analyzeMutate.mock.calls[0][1].onSuccess({
        fields: { styleOverall: '旧风格' },
        perImage: [{}, {}, {}],
        consensusGenes: [{}],
        styleSummary: '旧风格',
        regenPrompt: '',
        stylePrompt: '旧规则',
        analysisVersion: 'multi-reference-v2',
        analysisProof: 'proof',
      })
    )
    fireEvent.change(screen.getByPlaceholderText('例：法式温柔轻婚礼风'), {
      target: { value: '待保存风格' },
    })
    fireEvent.click(screen.getByRole('button', { name: '存入风格库' }))
    expect(testState.saveMutate).toHaveBeenCalledOnce()
    fireEvent.click(screen.getByRole('button', { name: '测试套用官方预设' }))
    act(() =>
      testState.saveMutate.mock.calls[0][1].onSuccess({
        ID: 17,
        stylePrompt: '旧规则',
        analysisVersion: 'multi-reference-v2',
      })
    )
    fireEvent.click(screen.getByRole('button', { name: '模型选择' }))
    fireEvent.click(screen.getByRole('button', { name: '上传产品事实图' }))
    fireEvent.click(screen.getByRole('button', { name: '识别产品与展示方式' }))
    act(() =>
      testState.analyzeProductMutate.mock.calls[0][1].onSuccess({
        analysis: {
          version: 'product-semantics-v1',
          productCategory: 'adult_apparel',
          productType: '外套',
          targetAudience: '成人',
          recommendedMode: 'model_worn',
          modelRequired: true,
          modelProfile: '成人',
          mustPreserve: ['颜色'],
          forbiddenChanges: ['改色'],
          confidence: 0.9,
          rationale: '可见',
        },
        analysisProof: 'signed-proof',
      })
    )
    fireEvent.click(screen.getByRole('button', { name: '批量出图（4 版）' }))
    expect(testState.generateMutate.mock.calls[0][0]).toMatchObject({
      stylePresetKey: 'ccd-night',
      styleTableId: undefined,
    })
  })

  it('submits the official key/version with product proof and never sends an editable style override', () => {
    render(<StyleClonePage />)
    fireEvent.click(screen.getByRole('button', { name: '测试套用官方预设' }))
    expect(screen.getByRole('button', { name: '批量出图（4 版）' })).toBeDisabled()
    fireEvent.click(screen.getByRole('button', { name: '模型选择' }))
    fireEvent.click(screen.getByRole('button', { name: '上传产品事实图' }))
    fireEvent.click(screen.getByRole('button', { name: '识别产品与展示方式' }))
    act(() =>
      testState.analyzeProductMutate.mock.calls[0][1].onSuccess({
        analysis: {
          version: 'product-semantics-v1',
          productCategory: 'adult_apparel',
          productType: '外套',
          targetAudience: '成人',
          recommendedMode: 'model_worn',
          modelRequired: true,
          modelProfile: '成人',
          mustPreserve: ['颜色'],
          forbiddenChanges: ['改色'],
          confidence: 0.9,
          rationale: '可见',
        },
        analysisProof: 'signed-proof',
      })
    )
    fireEvent.click(screen.getByRole('button', { name: '批量出图（4 版）' }))
    expect(testState.generateMutate).toHaveBeenCalledOnce()
    expect(testState.generateMutate.mock.calls[0][0]).toMatchObject({
      stylePresetKey: 'ccd-night',
      stylePresetVersion: 'v1',
      styleTableId: undefined,
      stylePrompt: undefined,
      productAnalysisProof: 'signed-proof',
      productImageUrls: ['https://example.com/jacket.png'],
    })
  })

  it('requires 3-8 style references and submits the whole ordered set', () => {
    render(<StyleClonePage />)

    const uploader = screen.getByRole('button', { name: '上传风格对标样本' })
    expect(uploader).toHaveAttribute('data-max-count', '8')
    expect(uploader).toHaveAttribute('data-show-order', 'true')
    expect(uploader).toHaveAttribute('data-max-file-size', '10')
    expect(uploader).toHaveAttribute('data-accepted-mime-types', 'image/jpeg,image/png,image/webp')
    expect(screen.getByRole('button', { name: '还需 3 张参考图' })).toBeDisabled()

    fireEvent.click(uploader)

    const analyzeButton = screen.getByRole('button', { name: '联合拆解 3 张参考图' })
    expect(analyzeButton).toBeEnabled()
    fireEvent.click(analyzeButton)

    expect(testState.analyzeMutate).toHaveBeenCalledTimes(1)
    expect(testState.analyzeMutate.mock.calls[0][0]).toMatchObject({
      imageUrls: [
        'https://example.com/1.png',
        'https://example.com/2.png',
        'https://example.com/3.png',
      ],
    })
  }, 15_000)

  it('discards an in-flight result after the reference set changes', () => {
    render(<StyleClonePage />)
    const uploader = screen.getByRole('button', { name: '上传风格对标样本' })
    fireEvent.click(uploader)
    fireEvent.click(screen.getByRole('button', { name: '联合拆解 3 张参考图' }))

    const callbacks = testState.analyzeMutate.mock.calls[0][1]
    testState.uploadedImages = [
      { id: '4', url: 'https://example.com/4.png' },
      { id: '5', url: 'https://example.com/5.png' },
      { id: '6', url: 'https://example.com/6.png' },
    ]
    fireEvent.click(uploader)
    act(() => {
      callbacks.onSuccess({
        fields: { styleOverall: '旧结果' },
        perImage: [],
        consensusGenes: [],
        styleSummary: '旧结果',
        regenPrompt: '旧结果',
        stylePrompt: '旧结果不应回写',
        analysisVersion: 'multi-reference-v2',
        analysisProof: 'proof',
      })
    })

    expect(screen.getByPlaceholderText('拆解完成后自动生成，可手动微调')).toHaveValue('')
  }, 15_000)

  it('requires product semantics and shows the category presentation route', () => {
    render(<StyleClonePage />)

    expect(screen.getByRole('button', { name: '批量出图（4 版）' })).toBeDisabled()
    fireEvent.click(screen.getByRole('button', { name: '上传产品事实图' }))
    const analyzeProductButton = screen.getByRole('button', { name: '识别产品与展示方式' })
    expect(analyzeProductButton).toBeEnabled()
    fireEvent.click(analyzeProductButton)

    expect(testState.analyzeProductMutate).toHaveBeenCalledTimes(1)
    expect(testState.analyzeProductMutate.mock.calls[0][0]).toEqual({
      imageUrls: ['https://example.com/jacket.png'],
      productInfo: '',
    })

    act(() => {
      testState.analyzeProductMutate.mock.calls[0][1].onSuccess({
        analysis: {
          version: 'product-semantics-v1',
          productCategory: 'adult_apparel',
          productType: '浅蓝色羽绒外套',
          targetAudience: '中性成人',
          recommendedMode: 'model_worn',
          modelRequired: true,
          modelProfile: '中性成人真人模特',
          mustPreserve: ['浅蓝色', '立领', '前中拉链', '横向绗缝'],
          forbiddenChanges: ['不得改色或改变绗缝结构'],
          confidence: 0.94,
          rationale: '可见成人尺码羽绒外套结构',
        },
        analysisProof: 'signed-proof',
      })
    })

    expect(screen.getByTestId('product-semantic-result')).toHaveTextContent('成人服装')
    expect(screen.getByTestId('product-semantic-result')).toHaveTextContent('真人上身/佩戴')
    expect(screen.getByTestId('product-semantic-result')).toHaveTextContent(
      '浅蓝色；立领；前中拉链；横向绗缝'
    )
  })

  it('invalidates product semantics when the product facts change', () => {
    render(<StyleClonePage />)
    fireEvent.click(screen.getByRole('button', { name: '上传产品事实图' }))
    fireEvent.click(screen.getByRole('button', { name: '识别产品与展示方式' }))
    act(() => {
      testState.analyzeProductMutate.mock.calls[0][1].onSuccess({
        analysis: {
          version: 'product-semantics-v1',
          productCategory: 'adult_apparel',
          productType: '羽绒外套',
          targetAudience: '中性成人',
          recommendedMode: 'model_worn',
          modelRequired: true,
          modelProfile: '中性成人真人模特',
          mustPreserve: ['浅蓝色'],
          forbiddenChanges: ['不得改色'],
          confidence: 0.9,
          rationale: '服装结构可见',
        },
        analysisProof: 'signed-proof',
      })
    })
    expect(screen.getByTestId('product-semantic-result')).toBeInTheDocument()

    fireEvent.change(
      screen.getByPlaceholderText('产品名、材质、卖点。只会照用，不会编造价格或功效'),
      {
        target: { value: '儿童羽绒服' },
      }
    )
    expect(screen.queryByTestId('product-semantic-result')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: '批量出图（4 版）' })).toBeDisabled()
  })

  it('blocks automatic generation when product recognition confidence is low', () => {
    render(<StyleClonePage />)
    fireEvent.click(screen.getByRole('button', { name: '上传产品事实图' }))
    fireEvent.click(screen.getByRole('button', { name: '识别产品与展示方式' }))
    act(() => {
      testState.analyzeProductMutate.mock.calls[0][1].onSuccess({
        analysis: {
          version: 'product-semantics-v1',
          productCategory: 'other',
          productType: '未明确分类的产品',
          targetAudience: '通用消费者',
          recommendedMode: 'product_only',
          modelRequired: false,
          modelProfile: '',
          mustPreserve: ['产品可见结构'],
          forbiddenChanges: ['不得改色'],
          confidence: 0.4,
          rationale: '图片信息不足',
        },
        analysisProof: 'signed-proof',
      })
    })

    expect(
      screen.getByText('识别置信度较低，请补充产品信息重新识别，或手动选择展示方式')
    ).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '批量出图（4 版）' })).toBeDisabled()
  })
})
