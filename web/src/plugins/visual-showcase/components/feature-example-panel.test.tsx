import { fireEvent, render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { FeatureExamplePanel } from './feature-example-panel'
import { styleCloneExample } from '@/plugins/style-clone/constants/style-clone-example'

describe('FeatureExamplePanel', () => {
  it('labels the demo and preserves its collapsed/expanded interaction', async () => {
    const user = userEvent.setup()
    render(<FeatureExamplePanel example={styleCloneExample} />)
    expect(screen.getByText('AI 演示素材 · 非实际任务结果')).toBeVisible()
    expect(screen.getByRole('button', { name: '放大输入 · 产品原图' })).toBeVisible()
    await user.click(screen.getByRole('button', { name: '收起范例' }))
    expect(screen.queryByRole('button', { name: '放大输入 · 产品原图' })).not.toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: '查看效果范例' }))
    expect(screen.getByRole('button', { name: '放大输出 · 风格效果图' })).toBeVisible()
  })

  it('opens the chosen reference, closes with Escape and restores focus', async () => {
    const user = userEvent.setup()
    render(<FeatureExamplePanel example={styleCloneExample} />)
    const trigger = screen.getByRole('button', { name: '放大参考图 2' })
    await user.click(trigger)
    const dialog = screen.getByRole('dialog')
    expect(within(dialog).getByRole('img')).toHaveAttribute(
      'src',
      styleCloneExample.references[1].src
    )
    await user.keyboard('{Escape}')
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(trigger).toHaveFocus()
  })

  it('shows full input, output, references and instructions without generation controls', async () => {
    const user = userEvent.setup()
    render(<FeatureExamplePanel example={styleCloneExample} />)
    await user.click(screen.getByRole('button', { name: '查看完整范例' }))
    const dialog = screen.getByRole('dialog')
    expect(within(dialog).getAllByRole('img')).toHaveLength(5)
    expect(within(dialog).getByText('生成并检查结果')).toBeVisible()
    expect(within(dialog).queryByRole('button', { name: '生成' })).not.toBeInTheDocument()
  })

  it('shows an explicit failed-image state and records a diagnostic', () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => undefined)
    render(<FeatureExamplePanel example={styleCloneExample} />)
    fireEvent.error(screen.getByAltText(styleCloneExample.before.alt))
    expect(screen.getByRole('status')).toHaveTextContent('图片暂不可用')
    expect(warn).toHaveBeenCalledWith(
      '[feature-example] image failed:',
      styleCloneExample.before.label
    )
    warn.mockRestore()
  })
})
