import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { ApparelTaskAssetView } from '../types'
import { TaskInputAssets } from './task-input-assets'

vi.mock('@/plugins/media-library/components', () => ({
  AuthImage: ({ alt, assetId }: { alt: string; assetId: number }) => (
    <img alt={alt} data-asset-id={assetId} />
  ),
}))
const asset = (
  assetId: number,
  role: ApparelTaskAssetView['role'],
  position: number,
  name = '图片.png'
): ApparelTaskAssetView => ({
  assetId,
  role,
  roleTitle: role === 'model' ? '模特图' : '服装图',
  position,
  name,
  mimeType: 'image/png',
  width: 1200,
  height: 1800,
})

describe('TaskInputAssets', () => {
  it('orders roles by contract and images by position without mutating the task; previews the selected source', async () => {
    const assets = [asset(2, 'garment', 1), asset(3, 'model', 2), asset(1, 'model', 1)]
    const before = structuredClone(assets)
    render(
      <TaskInputAssets
        assets={assets}
        roleOrder={['model', 'garment']}
        userInstruction={'保留花色\n保持版型'}
      />
    )
    expect(screen.getAllByRole('img').map((image) => image.getAttribute('data-asset-id'))).toEqual([
      '1',
      '3',
      '2',
    ])
    expect(assets).toEqual(before)
    const user = userEvent.setup()
    await user.click(screen.getByRole('button', { name: '放大查看模特图 · 图 2' }))
    const dialog = screen.getByRole('dialog', { name: '模特图 · 图 2' })
    expect(within(dialog).getByRole('img')).toHaveAttribute('data-asset-id', '3')
    await user.keyboard('{Escape}')
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(screen.getByText(/本任务的所有结果共用/)).toBeInTheDocument()
  })

  it('keeps missing input distinct from a task that only saved instructions', () => {
    render(<TaskInputAssets assets={[]} userInstruction="保留花色" />)
    expect(screen.getByText('这个任务没有留下可回溯的输入素材。')).toBeInTheDocument()
    expect(screen.getByText('保留花色')).toBeInTheDocument()
    expect(screen.queryByRole('button')).not.toBeInTheDocument()
  })

  it('labels unreadable input without claiming it was certainly deleted', () => {
    render(<TaskInputAssets assets={[asset(1, 'model', 1, '')]} />)
    expect(screen.getByText('素材不可用或已删除')).toBeInTheDocument()
    expect(screen.queryByRole('button')).not.toBeInTheDocument()
  })
})
