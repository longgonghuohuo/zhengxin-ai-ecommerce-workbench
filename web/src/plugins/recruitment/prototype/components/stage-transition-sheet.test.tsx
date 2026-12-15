import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import {
  initialPrototypeCandidates,
  initialPrototypeJobs,
  prototypeMembers,
} from '../prototype-data'
import { StageTransitionSheet } from './stage-transition-sheet'

describe('StageTransitionSheet', () => {
  it('录音、岗位评分和面试官评价都不阻塞进入业务二面', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    const job = initialPrototypeJobs[0]!
    const candidate = {
      ...initialPrototypeCandidates[0]!,
      recordingName: undefined,
      scores: Object.fromEntries(job.criteria.map((item) => [item.id, { score: 0, note: '' }])),
    }
    const onConfirm = vi.fn()

    render(
      <StageTransitionSheet
        open
        onOpenChange={vi.fn()}
        candidate={candidate}
        toStage="business"
        job={job}
        members={prototypeMembers}
        onConfirm={onConfirm}
      />
    )

    const confirmButton = screen.getByRole('button', { name: '确认进入业务二面' })
    expect(confirmButton).toBeEnabled()
    expect(screen.getByRole('status')).toHaveTextContent('信息已齐全，可以进入业务二面')
    expect(screen.getAllByText('选填')).toHaveLength(2)

    await user.click(confirmButton)
    expect(onConfirm).toHaveBeenCalledWith(expect.objectContaining({ stage: 'business' }))
  })
})
