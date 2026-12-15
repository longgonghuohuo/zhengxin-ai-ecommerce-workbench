import { screen, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { renderWithProviders } from '@/test/render'
import { LLMGenerationConfigPanel } from './llm-generation-config-panel'

const apiMocks = vi.hoisted(() => ({
  getAllModels: vi.fn(),
  getDefaults: vi.fn(),
}))

vi.mock('../api/model-new', () => ({ getAllModels: apiMocks.getAllModels }))
vi.mock('../api/default', () => ({ getDefaults: apiMocks.getDefaults }))

const MODELS = [
  {
    id: 7,
    name: 'deepseek-v4-pro',
    displayName: 'DeepSeek V4 Pro',
    providerName: 'DeepSeek',
    providerType: 'deepseek',
    baseUrl: 'https://api.example.com',
  },
]

apiMocks.getAllModels.mockResolvedValue(MODELS)
apiMocks.getDefaults.mockResolvedValue({ llm: { model: MODELS[0] } })

/**
 * 这组用例锁的是「面板→选择器」这一层的属性透传，而不是选择器自身的渲染。
 * 2026-08-26 生产事故的根因正是这一层漏传 allowDefault：只测选择器杀不掉这个变异。
 */
beforeEach(() => {
  apiMocks.getAllModels.mockClear()
  apiMocks.getDefaults.mockClear()
})

describe('LLMGenerationConfigPanel 的 allowDefaultModel 透传', () => {
  it('allowDefaultModel=false 必须一路传到选择器：不拉默认模型，也不显示「默认 · 某模型」', async () => {
    renderWithProviders(
      <LLMGenerationConfigPanel
        value={{}}
        onChange={vi.fn()}
        onModelChange={vi.fn()}
        showModelSelector
        allowDefaultModel={false}
        modelSelectorPlaceholder="选择对话模型"
      />
    )
    expect(await screen.findByText('选择对话模型')).toBeInTheDocument()
    // 关键杀手断言：选择器内部的默认模型查询是 enabled: allowDefault。
    // 一旦漏传（allowDefault 退回 true），这个请求就会发出——这是确定性信号，
    // 不像文案断言那样会被异步加载的时序掩盖。
    await waitFor(() => expect(apiMocks.getAllModels).toHaveBeenCalled())
    expect(apiMocks.getDefaults).not.toHaveBeenCalled()
    expect(screen.queryByText(/默认 ·/)).toBeNull()
  })

  it('不传 allowDefaultModel 时保持既有行为（默认可选「使用默认模型」）', async () => {
    renderWithProviders(
      <LLMGenerationConfigPanel
        value={{}}
        onChange={vi.fn()}
        onModelChange={vi.fn()}
        showModelSelector
        modelSelectorPlaceholder="使用默认模型"
      />
    )
    expect(await screen.findByText(/默认 · DeepSeek V4 Pro/)).toBeInTheDocument()
  })
})
