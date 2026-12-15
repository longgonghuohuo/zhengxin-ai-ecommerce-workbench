import { beforeEach, describe, expect, it, vi } from 'vitest'

const { service } = vi.hoisted(() => ({ service: vi.fn() }))

vi.mock('@/lib/axios', () => ({ default: service }))

import { generateJobCardWithAI } from './job-definition-api'
import type { GenerateJobCardInput } from './job-definition-contract'

const input: GenerateJobCardInput = {
  modelId: 7,
  title: 'FDE 工程师',
  department: '解决方案部',
  jdText: '负责企业 AI 项目的需求澄清和落地交付。',
  clarification: {
    hiringReason: '缺少能独立交付的人',
    ninetyDayOutcome: '90 天内主导一个项目上线',
    keyScenario: '客户需求模糊且多方目标不一致',
    mustHave: '复杂 B 端交付与跨团队推进',
    trainableAndBonus: '行业知识可培养',
    disqualifiers: '无法说清个人贡献',
  },
  owners: {
    hr: { id: 'hr', name: '传忻 · HRBP' },
    business: { id: 'business', name: '林然 · FDE 负责人' },
    final: { id: 'final', name: '周嘉 · 业务负责人' },
  },
  prompt: { version: 4, content: '只输出严格 JSON' },
}

describe('generateJobCardWithAI', () => {
  beforeEach(() => {
    service.mockReset()
  })

  it('在后端最长生成时间之后留出错误返回余量', async () => {
    service.mockResolvedValue({})

    await generateJobCardWithAI(input)

    expect(service).toHaveBeenCalledWith(
      expect.objectContaining({
        url: '/recruitment/generateJobCard',
        timeout: 4 * 60 * 1000 + 15 * 1000,
      })
    )
  })
})
