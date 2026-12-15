import { describe, expect, it } from 'vitest'
import type { CapabilityAssetInput, ClientPlan } from '../types'
import {
  exportCapabilityJSON,
  exportCapabilityMarkdown,
  exportClientPlanCSV,
  exportClientPlanMarkdown,
  parseCapabilityImport,
  parseCapabilityMarkdown,
} from './import-export'

const skill: CapabilityAssetInput = {
  assetUUID: 'fda735ee-4bc5-4bb0-8976-1495accf8de2',
  name: '小红书买家分享图 Skill',
  assetType: 'skill',
  businessModule: '视觉设计',
  scene: '买家分享',
  primaryCategory: '通用',
  secondaryCategory: '跨品类通用',
  description: '生成真实感素材',
  problem: '解决过度棚拍感',
  input: '产品图、参考图',
  output: '生成提示词',
  platforms: ['小红书'],
  tags: ['设计', '真实感'],
  masterContent: '# Skill\n\n禁止磨皮：保留皮肤纹理。',
  files: [{ path: 'references/checklist.md', content: '# 验收\n- 产品不变形' }],
  internalNote: '适合服饰和饰品',
  status: 1,
}

describe('capability library import/export', () => {
  it('round-trips hierarchical categories through Markdown and JSON', () => {
    const categorized = {
      ...skill,
      primaryCategory: '服饰鞋包',
      secondaryCategory: '女装',
    }

    const markdownParsed = parseCapabilityMarkdown(exportCapabilityMarkdown(categorized))
    const jsonParsed = parseCapabilityImport(exportCapabilityJSON([categorized]), '能力库.json')

    expect(markdownParsed).toMatchObject({
      primaryCategory: '服饰鞋包',
      secondaryCategory: '女装',
    })
    expect(jsonParsed.assets[0]).toMatchObject({
      primaryCategory: '服饰鞋包',
      secondaryCategory: '女装',
    })
  })

  it('round-trips a single capability through Markdown', () => {
    const markdown = exportCapabilityMarkdown(skill)
    const parsed = parseCapabilityMarkdown(markdown)
    expect(markdown).toContain('schema: nuwa-capability/v1')
    expect(parsed).toMatchObject({
      name: skill.name,
      assetType: 'skill',
      businessModule: '视觉设计',
      primaryCategory: '通用',
      secondaryCategory: '跨品类通用',
      platforms: ['小红书'],
      tags: ['设计', '真实感'],
      masterContent: skill.masterContent,
    })
    expect(parsed.assetUUID).toBeUndefined()
    expect(parsed.files).toEqual([])
  })

  it('round-trips Skill files through JSON', () => {
    const json = exportCapabilityJSON([skill])
    const parsed = parseCapabilityImport(json, '能力库.json')
    expect(parsed.schema).toBe('nuwa-capability-library/v1')
    expect(parsed.assets).toHaveLength(1)
    expect(parsed.assets[0].files).toEqual(skill.files)
  })

  it('rejects invalid imported types', () => {
    const invalid = JSON.stringify({
      schema: 'nuwa-capability-library/v1',
      assets: [{ name: '插件', assetType: 'plugin', masterContent: 'x' }],
    })
    expect(() => parseCapabilityImport(invalid, 'invalid.json')).toThrow(/agent.*skill/i)
  })

  it('exports an Excel-friendly CSV with UTF-8 BOM', () => {
    const plan = {
      customerName: '示例客户',
      customerContext: '服饰电商',
      diagnosis: '先解决视觉素材',
      matchContext: {
        customerProfiles: ['xiaohongshu'],
        platforms: ['小红书'],
        businessModules: ['产品开发', 'IP与内容'],
        scenes: ['产品与用户需求矩阵', '爆款笔记'],
        primaryScene: '产品与用户需求矩阵',
        primaryCategories: ['服饰鞋包'],
        secondaryCategories: ['内衣'],
        products: ['无痕内衣'],
        currentStage: 'pilot',
        owner: '陪跑小王',
        successMetric: '完成 10 篇首轮测试',
        availableMaterials: '产品资料、历史笔记',
      },
      status: 'draft',
      items: [
        {
          assetName: skill.name,
          assetType: 'skill',
          businessModule: '视觉设计',
          scene: '买家分享',
          primaryCategory: '通用',
          secondaryCategory: '跨品类通用',
          priority: '首批落地',
          reason: '提升素材真实感',
          input: skill.input,
          output: skill.output,
          tags: skill.tags,
          adaptedContent: '客户适配稿',
          note: '先测试 3 张',
        },
      ],
    } as ClientPlan
    const csv = exportClientPlanCSV(plan)
    const markdown = exportClientPlanMarkdown(plan)
    expect(csv.charCodeAt(0)).toBe(0xfeff)
    expect(csv).toContain('"示例客户"')
    expect(csv).toContain('"一级品类","二级品类"')
    expect(csv).toContain('"通用","跨品类通用"')
    expect(csv).toContain('"客户适配稿"')
    expect(csv).toContain('"S级首战"')
    expect(csv).toContain('"产品与用户需求矩阵"')
    expect(csv).toContain('"产品对象"')
    expect(csv).toContain('"无痕内衣"')
    expect(csv).toContain('"小红书内容电商"')
    expect(csv).toContain('"首战试点"')
    expect(markdown).toContain('- 品类：通用 / 跨品类通用')
    expect(markdown).toContain('- S 级首战：产品与用户需求矩阵')
    expect(markdown).toContain('- 产品对象：无痕内衣')
    expect(markdown).toContain('- 客户类型：小红书内容电商')
    expect(markdown).toContain('- 当前阶段：首战试点')
  })
})
