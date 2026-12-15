import { screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { renderWithProviders } from '@/test/render'
import { getProvider } from '../config/provider-data'
import ModelManagerPage from './model-manager-page'

const request = vi.hoisted(() => vi.fn())
vi.mock('@/lib/axios', () => ({ default: request }))

const other = {
  ID: 1, type: 'custom', name: '已有服务商', baseUrl: 'https://example.com/v1',
  isSystem: false, hasApiKey: true, status: true,
}
const preferred = {
  ID: 2, type: 'muskloveai', name: 'MuskLove AI', baseUrl: 'https://api.muskloveai.com/v1',
  isSystem: true, hasApiKey: false, status: false,
}

function renderPage(providers: typeof other[], modelType: 'llm' | 'embedding' = 'llm') {
  request.mockImplementation(async ({ url }) => {
    if (url === '/MM/provider/list') return { list: providers }
    if (url === '/MM/model/list') {
      return { list: [{ ID: 3, name: 'demo-model', modelType, status: true }] }
    }
    return []
  })
  renderWithProviders(<ModelManagerPage modelType={modelType} />)
}

describe('模型服务商的初始选择', () => {
  it('对话模型页面只展示 MuskLove AI，且不会写入配置', async () => {
    expect(getProvider(preferred.type)?.apiHost).toBe(preferred.baseUrl)
    renderPage([other, preferred])
    expect(await screen.findByDisplayValue(preferred.baseUrl)).toBeInTheDocument()
    expect(await screen.findByText('demo-model')).toBeInTheDocument()
    expect(screen.getByRole('switch')).not.toBeChecked()
    expect(screen.queryByRole('button', { name: /已有服务商/ })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /添加自定义服务商/ })).not.toBeInTheDocument()
    expect(request.mock.calls.every(([config]) => config.method === 'get')).toBe(true)
  })

  it('向量模型页面可查看通过环境变量配置的 MuskLove AI', async () => {
    renderPage([other, { ...preferred, status: true, hasApiKey: true }], 'embedding')
    expect(await screen.findByDisplayValue(preferred.baseUrl)).toBeInTheDocument()
    expect(await screen.findByText('demo-model')).toBeInTheDocument()
    expect(screen.getByPlaceholderText('已配置密钥，出于安全原因不回显')).toHaveValue('')
  })

  it('旧库没有预置服务商时不展示其他服务商', async () => {
    renderPage([other])
    expect(await screen.findByText('选择一个服务商查看详情')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /已有服务商/ })).not.toBeInTheDocument()
    expect(screen.queryByDisplayValue(preferred.baseUrl)).not.toBeInTheDocument()
  })
})
