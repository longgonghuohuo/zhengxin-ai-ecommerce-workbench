import { screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { renderWithProviders } from '@/test/render'
import { LLMModelSelector } from './llm-model-selector'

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

describe('LLMModelSelector 的 allowDefault', () => {
  it('allowDefault=false 且未选模型时，触发器显示占位符而不是「默认 · 某模型」', async () => {
    renderWithProviders(
      <LLMModelSelector value={undefined} onChange={vi.fn()} allowDefault={false} placeholder="选择对话模型" />
    )
    // 关键回归点：曾经这里显示「默认 · DeepSeek V4 Pro」，让用户以为已选好模型，
    // 实际 llmID 为空、表单校验不过，点「创建」毫无反应
    expect(await screen.findByText('选择对话模型')).toBeInTheDocument()
    expect(screen.queryByText(/默认 ·/)).toBeNull()
  })

  it('allowDefault=true 时仍显示「默认 · 生效模型」，聊天输入框等既有场景不受影响', async () => {
    renderWithProviders(
      <LLMModelSelector value={undefined} onChange={vi.fn()} placeholder="使用默认模型" />
    )
    expect(await screen.findByText(/默认 · DeepSeek V4 Pro/)).toBeInTheDocument()
  })

  it('已选具体模型时，两种模式都显示该模型名', async () => {
    renderWithProviders(
      <LLMModelSelector value={7} onChange={vi.fn()} allowDefault={false} placeholder="选择对话模型" />
    )
    expect(await screen.findByText('DeepSeek V4 Pro')).toBeInTheDocument()
  })
})
