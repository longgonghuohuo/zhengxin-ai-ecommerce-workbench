import { describe, expect, it } from 'vitest'
import { Image as ImageIcon } from 'lucide-react'
import { assignToolsToCategories, buildWorkbenchShelf, getWorkbenchGroupTotal, WORKBENCH_TOOLS, type ResolvedWorkbenchTool } from './workbench-tools'
import type { AgentCategoryGroup } from '../types/agent'

const makeTool = (key: string, categories: string[]): ResolvedWorkbenchTool => ({
  key,
  label: key,
  description: '',
  icon: ImageIcon,
  group: 'image',
  categories,
  path: `/${key}`,
  menuName: key,
  resolvedPath: `/${key}`,
})

const shelfGroup = (key: string): AgentCategoryGroup => ({
  category: { ID: 1, CreatedAt: '', UpdatedAt: '', DeletedAt: '', key, name: key, tone: 'slate', sortOrder: 10, status: 1 },
  agents: [], skills: [], total: 0, skillTotal: 0,
})

describe('buildWorkbenchShelf', () => {
  it('合并工具后再过滤：工具独立分类保留，真正空类隐藏', () => {
    const video = shelfGroup('video-content')
    const result = buildWorkbenchShelf([video, shelfGroup('empty')], [makeTool('video', ['video-content'])])
    expect(result.groups).toEqual([video])
    expect(getWorkbenchGroupTotal(video, result.toolsByCategory)).toBe(1)
  })

  it('总数包含完整智能体数、技能数与工具数，不只计算预览', () => {
    const video = { ...shelfGroup('video-content'), total: 21, skillTotal: 15 }
    const result = buildWorkbenchShelf([video], [makeTool('video', ['video-content'])])
    expect(getWorkbenchGroupTotal(video, result.toolsByCategory)).toBe(37)
  })

  it('未匹配工具合并进待分类，与原有未分类内容同框', () => {
    const other: AgentCategoryGroup = { category: null, agents: [], skills: [], total: 2, skillTotal: 3 }
    const result = buildWorkbenchShelf([other], [makeTool('orphan', ['missing'])])
    expect(result.groups).toHaveLength(1)
    expect(getWorkbenchGroupTotal(other, result.toolsByCategory)).toBe(6)
  })

  it('仅技能分类保留，工具被权限过滤后空类消失', () => {
    const skills = { ...shelfGroup('video-content'), skillTotal: 2 }
    expect(buildWorkbenchShelf([skills], []).groups).toHaveLength(1)
    expect(buildWorkbenchShelf([shelfGroup('video-content')], []).groups).toEqual([])
  })
})

const group = (key: string, name: string) => ({ category: { key, name } })

describe('assignToolsToCategories', () => {
  it('视频工具不再回退到电商经营', () => {
    const video = WORKBENCH_TOOLS.find((tool) => tool.key === 'viral-video-replicator')!
    const tool = { ...video, resolvedPath: video.path }
    const result = assignToolsToCategories([tool], [group('ecommerce', '电商经营')])
    expect(result.toolsByCategory.has('ecommerce')).toBe(false)
    expect(result.unassignedTools).toEqual([tool])
  })
  it('按 key 归入在场分类', () => {
    const tool = makeTool('a', ['image-design', '作图设计'])
    const { toolsByCategory, unassignedTools } = assignToolsToCategories(
      [tool],
      [group('image-design', '作图设计（改过名）')]
    )
    expect(toolsByCategory.get('image-design')).toEqual([tool])
    expect(unassignedTools).toEqual([])
  })

  it('按 name 归入后台手工建的分类（key 代码不可知）', () => {
    const tool = makeTool('recruitment', ['人事与组织'])
    const { toolsByCategory } = assignToolsToCategories([tool], [group('custom-8f3a', '人事与组织')])
    expect(toolsByCategory.get('custom-8f3a')).toEqual([tool])
  })

  it('候选顺序优先于分类在列表中的顺序', () => {
    const tool = makeTool('viral-video', ['video-content', '视频内容', 'ecommerce', '电商经营'])
    // 电商经营排在前面，但候选列表里视频内容优先
    const { toolsByCategory } = assignToolsToCategories(
      [tool],
      [group('ecommerce', '电商经营'), group('video-content', '视频内容')]
    )
    expect(toolsByCategory.get('video-content')).toEqual([tool])
    expect(toolsByCategory.has('ecommerce')).toBe(false)
  })

  it('首选分类不在场时退到后续候选', () => {
    const tool = makeTool('viral-video', ['video-content', '视频内容', 'ecommerce', '电商经营'])
    const { toolsByCategory } = assignToolsToCategories([tool], [group('ecommerce', '电商经营')])
    expect(toolsByCategory.get('ecommerce')).toEqual([tool])
  })

  it('全部候选落空的工具进兜底，不丢失', () => {
    const tool = makeTool('orphan', ['不存在的分类'])
    const { toolsByCategory, unassignedTools } = assignToolsToCategories(
      [tool],
      [group('ecommerce', '电商经营'), { category: null }]
    )
    expect(toolsByCategory.size).toBe(0)
    expect(unassignedTools).toEqual([tool])
  })

  it('忽略无 category 的「其他」分组', () => {
    const tool = makeTool('a', ['other'])
    const { unassignedTools } = assignToolsToCategories([tool], [{ category: null }])
    expect(unassignedTools).toEqual([tool])
  })

  it('groups 为空时全部工具落兜底', () => {
    const tools = [makeTool('a', ['x']), makeTool('b', ['y'])]
    const { toolsByCategory, unassignedTools } = assignToolsToCategories(tools, [])
    expect(toolsByCategory.size).toBe(0)
    expect(unassignedTools).toEqual(tools)
  })

  it('同一分类多个工具保持注册表顺序', () => {
    const first = makeTool('first', ['image-design'])
    const second = makeTool('second', ['作图设计'])
    const { toolsByCategory } = assignToolsToCategories(
      [first, second],
      [group('image-design', '作图设计')]
    )
    expect(toolsByCategory.get('image-design')).toEqual([first, second])
  })
})
