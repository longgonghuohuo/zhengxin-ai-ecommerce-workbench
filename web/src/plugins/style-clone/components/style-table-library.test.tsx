import { fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { StylePreset } from '../types'
import { StyleTableLibrary } from './style-table-library'

const state = vi.hoisted(() => ({
  error: true,
  keyword: '',
  page: 1,
  refetch: vi.fn(),
  presets: [] as StylePreset[],
}))
vi.mock('../hooks/use-style-clone', () => ({
  useStyleTables: (params: { keyword: string; page: number }) => {
    state.keyword = params.keyword
    state.page = params.page
    return {
      data: { list: [], total: 25 },
      isLoading: false,
      isError: state.error,
      error: new Error('组织风格读取失败'),
      refetch: state.refetch,
    }
  },
  useStylePresets: () => ({
    data: state.presets,
    isLoading: false,
    isError: false,
    refetch: vi.fn(),
  }),
  useDeleteStyleTable: () => ({ mutate: vi.fn(), isPending: false }),
}))

const preset: StylePreset = {
  key: 'ccd-night',
  version: 'v1',
  name: 'CCD 夜间街拍',
  category: '街拍',
  tags: ['直闪'],
  description: '近亮远暗',
  referenceImageUrls: ['/style-library/v1/ccd-01.png'],
  rules: [{ dimension: '光线', rule: '正面直闪' }],
  samples: [{ imageUrl: '/style-library/v1/ccd-01.png', observation: '人物明亮' }],
  suitableFor: ['外套'],
  avoid: ['不可改变商品颜色'],
  provenance: '原创 AI 示例',
  stylePrompt: '风格规则',
}

const show = () => {
  const onApplyPreset = vi.fn()
  render(
    <StyleTableLibrary
      open
      onOpenChange={vi.fn()}
      onApply={vi.fn()}
      onApplyPreset={onApplyPreset}
    />
  )
  return onApplyPreset
}

describe('StyleTableLibrary', () => {
  beforeEach(() => {
    state.error = true
    state.presets = [preset]
    state.refetch.mockReset()
  })
  it('shows a retryable error instead of treating a failed request as an empty library', () => {
    show()
    fireEvent.click(screen.getByRole('button', { name: '我的风格' }))
    expect(screen.getByText('组织风格读取失败')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: '重试' }))
    expect(state.refetch).toHaveBeenCalledOnce()
    expect(screen.queryByText(/还没有保存/)).not.toBeInTheDocument()
  })
  it('previews a preset and applies its canonical key and version without a delete action', () => {
    const apply = show()
    fireEvent.click(screen.getByRole('button', { name: '查看CCD 夜间街拍' }))
    expect(screen.getByText('不可改变商品颜色')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /删除/ })).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: '使用这套风格' }))
    expect(apply).toHaveBeenCalledWith(preset)
  })
  it('filters by tags and preserves the controls when the search has no matches', () => {
    show()
    fireEvent.change(screen.getByRole('textbox', { name: '搜索风格' }), {
      target: { value: '直闪' },
    })
    expect(screen.getByRole('button', { name: '查看CCD 夜间街拍' })).toBeInTheDocument()
    fireEvent.change(screen.getByRole('textbox', { name: '搜索风格' }), {
      target: { value: '不存在' },
    })
    expect(screen.getByText('没有符合条件的风格')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: '清空筛选' }))
    expect(screen.getByRole('button', { name: '查看CCD 夜间街拍' })).toBeInTheDocument()
  })
  it('requests the next private page and resets page when the keyword changes', () => {
    state.error = false
    show()
    fireEvent.click(screen.getByRole('button', { name: '我的风格' }))
    fireEvent.click(screen.getByRole('button', { name: '下一页' }))
    expect(state.page).toBe(2)
    fireEvent.change(screen.getByRole('textbox', { name: '搜索风格' }), {
      target: { value: '通勤' },
    })
    expect(state.page).toBe(1)
    expect(state.keyword).toBe('通勤')
  })
  it('combines direction and keyword filters and keeps the category controls in sync', () => {
    state.presets = [
      preset,
      { ...preset, key: 'ins-film', name: '法式胶片日常', category: 'ins', tags: ['胶片'] },
      { ...preset, key: 'xhs-cafe', name: '咖啡店松弛感', category: '小红书', tags: ['窗光'] },
      { ...preset, key: 'rain', name: '电影雨夜', category: '个性风格', tags: ['雨夜'] },
    ]
    show()
    fireEvent.click(screen.getByRole('button', { name: 'ins' }))
    expect(screen.getByRole('combobox', { name: '风格分类' })).toHaveValue('ins')
    expect(screen.getByRole('button', { name: '查看法式胶片日常' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '查看咖啡店松弛感' })).not.toBeInTheDocument()
    fireEvent.change(screen.getByRole('textbox', { name: '搜索风格' }), {
      target: { value: '雨夜' },
    })
    expect(screen.getByText('没有符合条件的风格')).toBeInTheDocument()
    fireEvent.change(screen.getByRole('combobox', { name: '风格分类' }), {
      target: { value: '个性风格' },
    })
    expect(screen.getByRole('button', { name: '个性风格' })).toHaveAttribute(
      'aria-pressed',
      'true'
    )
    expect(screen.getByRole('button', { name: '查看电影雨夜' })).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: '小红书' }))
    fireEvent.click(screen.getByRole('button', { name: '清空筛选' }))
    expect(screen.getAllByRole('button', { name: /^查看/ })).toHaveLength(4)
  })
})
