import { describe, expect, it } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'
import { BeforeAfterCompare } from './before-after-compare'
import { clampPosition, positionFromPointer } from './compare-position'

describe('BeforeAfterCompare', () => {
  it('clamps positions and maps pointer x to a percentage', () => {
    expect(clampPosition(-5)).toBe(0)
    expect(clampPosition(150)).toBe(100)
    expect(clampPosition(Number.NaN)).toBe(50)
    expect(positionFromPointer(25, { left: 0, width: 100 })).toBe(25)
    expect(positionFromPointer(300, { left: 100, width: 100 })).toBe(100)
    expect(positionFromPointer(10, { left: 0, width: 0 })).toBe(50)
  })

  it('reveals the before image by the slider position and switches modes', () => {
    render(<BeforeAfterCompare before="/b.png" after="/a.png" defaultPosition={30} />)
    const before = screen.getByTestId('compare-before')
    expect(before.style.clipPath).toBe('inset(0 70% 0 0)')
    const slider = screen.getByRole('slider')
    expect(slider).toHaveAttribute('aria-valuenow', '30')
    fireEvent.keyDown(slider, { key: 'ArrowRight' })
    expect(slider).toHaveAttribute('aria-valuenow', '32')
    fireEvent.keyDown(slider, { key: 'End' })
    expect(before.style.clipPath).toBe('inset(0 0% 0 0)')
    fireEvent.click(screen.getByRole('button', { name: '成品' }))
    expect(screen.queryByRole('slider')).toBeNull()
    expect(before.style.clipPath).toBe('inset(0 100% 0 0)')
    fireEvent.click(screen.getByRole('button', { name: '原图' }))
    expect(before.style.clipPath).toBe('inset(0 0% 0 0)')
  })
})
