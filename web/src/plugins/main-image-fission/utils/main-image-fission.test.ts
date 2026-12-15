import { describe, expect, it } from 'vitest'
import type { FissionPlanItem, RulePack } from '../types'
import {
  getAllowedDirections,
  getSourceAssetsError,
  getPlanRequestError,
  getValidationSummary,
  isTaskPolling,
  selectBatchGeneratablePlans,
} from './main-image-fission'

const pack = (id: string, directions: string[]): RulePack => ({
  id,
  name: id,
  description: '',
  maxBlockChars: 16,
  directions: directions.map((direction) => ({ id: direction, label: direction, hint: '' })),
  copyRules: [],
  visualRules: [],
  fidelityRules: [],
  bannedTerms: [],
  bannedBackgroundTerms: [],
  optionMenus: { titles: [], benefits: [], prices: [], layouts: [] },
})

const plan = (
  ID: number,
  status: FissionPlanItem['plan']['status'],
  validation: FissionPlanItem['plan']['validation'] = [],
  promptDirty = false
): FissionPlanItem => ({
  plan: {
    ID,
    CreatedAt: '',
    UpdatedAt: '',
    orgId: 1,
    taskId: 1,
    position: ID,
    newFormula: '',
    title: `方案 ${ID}`,
    inherited: '',
    changed: '',
    targetsWeakness: '',
    sceneDesc: '',
    subjectDesc: '',
    atmosphere: '',
    composition: '',
    textOverlay: '',
    textBlocks: [{ role: 'title', content: '方案标题', zone: '顶部' }],
    imagePrompt: 'prompt',
    validation,
    promptEditVersion: 1,
    promptDirty,
    status,
    modelName: '',
    errorMessage: '',
  },
})

describe('main image fission policy', () => {
  it('使用直连出图流程的页面说明与六种方案状态', async () => {
    const policy = await import('./main-image-fission')

    expect(Reflect.get(policy, 'FISSION_PROCESSING_BANNER')).toBe(
      '后台处理中，刷新或离开页面不会丢失进度；方案约 1–3 分钟，每张主图约 1–3 分钟'
    )
    expect(Reflect.get(policy, 'FISSION_PAGE_DESCRIPTION')).toBe(
      '上传产品白底图和参考图，先拆解并生成设计简报，再直接生成 1024×1024 主图。'
    )
    expect(policy.PLAN_STATUS_LABELS).toEqual({
      draft: '草稿',
      blocked: '需调整',
      queued: '排队中',
      processing: '生成中',
      succeeded: '已生成',
      failed: '失败',
    })
  })

  it('只允许创建 3、4、5 个裂变方案', () => {
    const generic = pack('generic', ['swap_wording'])
    expect(getPlanRequestError(generic, 'swap_wording', 3)).toBeNull()
    expect(getPlanRequestError(generic, 'swap_wording', 4)).toBeNull()
    expect(getPlanRequestError(generic, 'swap_wording', 5)).toBeNull()
    expect(getPlanRequestError(generic, 'swap_wording', 1)).toContain('3、4、5')
    expect(getPlanRequestError(generic, 'swap_wording', 8)).toContain('3、4、5')
  })

  it('裂变方向严格取自当前规则包', () => {
    const generic = pack('generic', ['swap_wording', 'swap_scene'])
    const buv = pack('buv-xiaolvni', ['buv_product_hero', 'buv_texture'])
    expect(getAllowedDirections(generic).map((item) => item.id)).toEqual([
      'swap_wording',
      'swap_scene',
    ])
    expect(getPlanRequestError(buv, 'swap_scene', 3)).toContain('当前规则包')
    expect(getPlanRequestError(buv, 'buv_texture', 3)).toBeNull()
  })

  it('只轮询异步任务状态', () => {
    expect(isTaskPolling('analysis_queued')).toBe(true)
    expect(isTaskPolling('analyzing')).toBe(true)
    expect(isTaskPolling('planning')).toBe(true)
    expect(isTaskPolling('generating')).toBe(true)
    expect(isTaskPolling('analysis_ready')).toBe(false)
    expect(isTaskPolling('plans_ready')).toBe(false)
    expect(isTaskPolling('completed')).toBe(false)
    expect(isTaskPolling('failed')).toBe(false)
  })

  it('区分服务端阻断错误与可继续警告', () => {
    expect(
      getValidationSummary([
        { level: 'error', rule: '违禁词', detail: '命中祛痘' },
        { level: 'warn', rule: '背景可能越界', detail: '出现水花' },
      ])
    ).toEqual({ errors: 1, warnings: 1, blocked: true })
    expect(
      getValidationSummary([{ level: 'warn', rule: '单块文字偏长', detail: '超过 16 字' }])
    ).toEqual({ errors: 0, warnings: 1, blocked: false })
  })

  it('批量生成只提交服务端判定合规且未重复生成的方案', () => {
    const items = [
      plan(1, 'draft'),
      plan(2, 'blocked', [{ level: 'error', rule: '缺卖点文字', detail: '无文字' }]),
      plan(3, 'draft', [{ level: 'warn', rule: '背景可能越界', detail: '水花' }]),
      plan(4, 'queued'),
      plan(5, 'succeeded'),
      plan(6, 'succeeded', [], true),
      plan(7, 'failed'),
    ]
    expect(selectBatchGeneratablePlans(items).map((item) => item.plan.ID)).toEqual([1, 3, 6, 7])
  })
})


it('requires a complete, distinct spokesperson group', () => {
  expect(getSourceAssetsError(1, 2)).toBeNull()
  expect(getSourceAssetsError(1, 2, 3, 4)).toBeNull()
  expect(getSourceAssetsError(1, 2, 3)).toContain('同时')
  expect(getSourceAssetsError(1, 2, undefined, 4)).toContain('同时')
  expect(getSourceAssetsError(1, 2, 3, 3)).toContain('同一')
  expect(getSourceAssetsError(1, 1)).toContain('同一')
})
