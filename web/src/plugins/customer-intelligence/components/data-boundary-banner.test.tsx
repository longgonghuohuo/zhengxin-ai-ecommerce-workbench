import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { DataBoundaryBanner } from './data-boundary-banner'
import { ManagerStatusBadge } from './status-badges'

describe('customer intelligence data boundaries', () => {
  it('keeps fixture mode visibly marked', () => {
    render(
      <DataBoundaryBanner
        dataMode="fixture"
        sourceStatus="stale"
        dataAsOf="2026-08-10T18:30:00+08:00"
      />
    )
    expect(screen.getByText('当前为合成数据')).toBeInTheDocument()
    expect(screen.getByText(/不对应真实客户/)).toBeInTheDocument()
  })

  it('renders pending ownership as pending rather than confirmed', () => {
    render(<ManagerStatusBadge status="pending" />)
    expect(screen.getByText('待人工确认')).toBeInTheDocument()
    expect(screen.queryByText('已确认')).not.toBeInTheDocument()
  })
})
