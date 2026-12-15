import { beforeEach, describe, expect, it, vi } from 'vitest'

const { serviceMock } = vi.hoisted(() => ({ serviceMock: vi.fn() }))

vi.mock('@/lib/axios', () => ({ default: serviceMock }))

import { getCapabilityAssetList, getCapabilityFilters } from './capability-library'

describe('capability library API adapter', () => {
  beforeEach(() => serviceMock.mockReset())

  it('preserves counted modules and module-scoped scenes from the backend', async () => {
    serviceMock.mockResolvedValue({
      businessModules: ['视觉设计'],
      scenes: ['主图点击预测'],
      platforms: ['淘宝'],
      tags: ['主图'],
      categoryTree: [{ primaryCategory: '服饰鞋包', secondaryCategories: ['女装', '内衣'] }],
      agentCount: 74,
      skillCount: 42,
      moduleOptions: [{ value: '视觉设计', count: 21 }],
      sceneGroups: { 视觉设计: [{ value: '主图点击预测', count: 8 }] },
    })

    await expect(getCapabilityFilters()).resolves.toMatchObject({
      moduleOptions: [{ value: '视觉设计', count: 21 }],
      sceneGroups: { 视觉设计: [{ value: '主图点击预测', count: 8 }] },
      categoryTree: [{ primaryCategory: '服饰鞋包', secondaryCategories: ['女装', '内衣'] }],
    })
    expect(serviceMock).toHaveBeenCalledWith({
      url: '/capabilityLibrary/getCapabilityFilters',
      method: 'get',
    })
  })

  it('serializes prescription dimensions as repeated query keys', async () => {
    serviceMock.mockResolvedValue({ list: [], total: 0, page: 1, pageSize: 18 })

    await getCapabilityAssetList({
      page: 1,
      pageSize: 18,
      matchMode: 'prescription',
      customerProfiles: ['shelf-ecommerce', 'xiaohongshu'],
      businessModules: ['产品开发', 'IP与内容'],
      scenes: ['产品与用户需求矩阵', '爆款笔记'],
      primaryScene: '产品与用户需求矩阵',
      primaryCategories: ['服饰鞋包'],
      secondaryCategories: ['内衣'],
      products: ['无痕内衣', '家居服'],
    })

    const request = serviceMock.mock.calls[0][0]
    expect(request.params).toBeInstanceOf(URLSearchParams)
    expect(request.params.getAll('customerProfiles')).toEqual(['shelf-ecommerce', 'xiaohongshu'])
    expect(request.params.getAll('businessModules')).toEqual(['产品开发', 'IP与内容'])
    expect(request.params.getAll('products')).toEqual(['无痕内衣', '家居服'])
    expect(request.params.get('primaryScene')).toBe('产品与用户需求矩阵')
  })
})
