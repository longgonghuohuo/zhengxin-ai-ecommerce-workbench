import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { KnowledgeBaseSelector } from '@/plugins/product-analysis/components/knowledge-base-selector'

const options = Array.from({ length: 3 }, (_, index) => ({
  id: index + 1,
  name: `知识库 ${index + 1}`,
  description: `说明 ${index + 1}`,
  contentType: 'document',
  documentCount: index + 1,
}))

describe('KnowledgeBaseSelector', () => {
  it('keeps knowledge optional and enforces the server selection limit', async () => {
    const user = userEvent.setup()
    const onChange = vi.fn()
    const view = render(
      <KnowledgeBaseSelector
        options={options}
        value={[]}
        maxSelected={2}
        onChange={onChange}
      />
    )

    expect(screen.getByText('已选择 0／2 个。知识库仅作为补充证据，不会覆盖固定分析规则和内功问诊门槛。')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /知识库 1/ }))
    expect(onChange).toHaveBeenLastCalledWith([1])

    view.rerender(
      <KnowledgeBaseSelector
        options={options}
        value={[1, 2]}
        maxSelected={2}
        onChange={onChange}
      />
    )
    expect(screen.getByRole('button', { name: /知识库 3/ })).toBeDisabled()
  })

  it('locks selection while an analysis run is active', () => {
    render(
      <KnowledgeBaseSelector
        options={options}
        value={[1]}
        maxSelected={2}
        disabled
        onChange={vi.fn()}
      />
    )
    expect(screen.getByRole('button', { name: /知识库 1/ })).toBeDisabled()
    expect(screen.getByPlaceholderText('搜索知识库名称或描述')).toBeDisabled()
  })
})
