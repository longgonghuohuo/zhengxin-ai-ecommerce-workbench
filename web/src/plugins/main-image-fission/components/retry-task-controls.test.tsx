import { describe, it, expect, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { RetryTaskControls } from './retry-task-controls'

const models = [{ id: 1, name: 'claude-opus-4-8', displayName: 'Claude Opus 4.8' }]
describe('failed task retry model', () => {
  it('retains original unless the user explicitly selects an alternative', async () => {
    const onRetry = vi.fn()
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    render(<RetryTaskControls currentModelName="GPT-5.6 Sol" models={models} disabled={false} onRetry={onRetry} />)
    await user.click(screen.getByRole('button', { name: '重试当前阶段' }))
    expect(onRetry).toHaveBeenLastCalledWith(undefined)
    await user.click(screen.getByRole('combobox', { name: '重试使用的分析模型' }))
    await user.click(screen.getByRole('option', { name: 'Claude Opus 4.8' }))
    await user.click(screen.getByRole('button', { name: '重试当前阶段' }))
    expect(onRetry).toHaveBeenLastCalledWith(1)
  })
  it('prevents editing or submitting while pending', () => {
    render(<RetryTaskControls currentModelName="GPT-5.6 Sol" models={models} disabled onRetry={vi.fn()} />)
    expect(screen.getByRole('button', { name: '重试当前阶段' })).toBeDisabled()
    expect(screen.getByRole('combobox', { name: '重试使用的分析模型' })).toBeDisabled()
  })
})
