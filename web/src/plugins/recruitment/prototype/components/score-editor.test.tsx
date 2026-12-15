import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { PrototypeCriterion, PrototypeScore } from '../prototype-types'
import { ScoreEditor } from './score-editor'

const criterion: PrototypeCriterion = {
  id: 'criterion-delivery',
  label: '结果交付',
  type: 'required',
  weight: 30,
  description: '能把需求推进到上线和结果回读。',
  verificationQuestion: '请讲一次你如何确认项目产生了真实业务结果？',
  anchors: {
    low: '只描述功能完成',
    medium: '有上线和部分回读',
    high: '有完整结果证据和复盘',
  },
}

const renderEditor = (score: PrototypeScore, onChange = vi.fn()) => {
  render(
    <ScoreEditor
      criteria={[criterion]}
      scores={{ [criterion.id]: score }}
      compact
      onChange={onChange}
    />
  )
  return onChange
}

describe('ScoreEditor', () => {
  it('把面试问题和面试官评价分开，输入后问题仍然可见', async () => {
    const onChange = renderEditor({ score: 0, note: '' })
    const question = screen.getByText(criterion.verificationQuestion)
    const evaluation = screen.getByLabelText('结果交付的面试官评价')

    expect(question).toBeVisible()
    expect(screen.getByText('面试官评价（选填）')).toBeVisible()
    expect(screen.getByText('未填写')).toBeVisible()
    expect(screen.queryByText('必填')).not.toBeInTheDocument()
    expect(evaluation).toHaveAttribute('placeholder', '记录候选人回答中的事实证据和你的判断')
    await userEvent.type(evaluation, '候选人能说清验收数据和个人贡献')

    expect(question).toBeVisible()
    expect(onChange).toHaveBeenCalled()
  })

  it('选中分数使用高对比状态，并明确显示当前分数', () => {
    renderEditor({ score: 3, note: '有部分结果证据' })

    expect(screen.getByRole('button', { name: '结果交付 3 分' })).toHaveClass(
      'bg-foreground',
      'text-background',
      'ring-2'
    )
    expect(screen.getByText('已选 3 分')).toBeInTheDocument()
  })
})
