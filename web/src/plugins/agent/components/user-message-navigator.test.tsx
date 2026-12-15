import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { UserMessageNavigator } from './user-message-navigator'

describe('UserMessageNavigator', () => {
  it('renders one accessible button per user message and navigates to its message index', async () => {
    const onNavigate = vi.fn()
    render(<UserMessageNavigator messageIndexes={[0, 3, 8]} onNavigate={onNavigate} />)
    const user = userEvent.setup({ pointerEventsCheck: 0 })

    expect(screen.getByRole('navigation', { name: '用户消息进度' })).toBeInTheDocument()
    expect(screen.getAllByRole('button')).toHaveLength(3)

    await user.click(screen.getByRole('button', { name: '定位到第 2 条用户消息' }))
    expect(onNavigate).toHaveBeenCalledWith(3)
  })
})
