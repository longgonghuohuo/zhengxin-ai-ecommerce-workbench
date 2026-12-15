import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createEmptyJobDefinitionDraft } from './job-definition-contract'
import { createJobCardFixture } from './job-card-test-fixture'
import { createStandaloneJobDefinitionRuntime } from './standalone-job-definition-runtime'
import { inferJobIdentity } from './job-definition-utils'

describe('standalone job definition runtime', () => {
  beforeEach(() => window.localStorage.clear())

  it('保存、回读并只清空当前岗位草稿', async () => {
    let prompt = { version: 1, content: '系统提示词' }
    const runtime = createStandaloneJobDefinitionRuntime({
      delayMs: 0,
      services: {
        loadPrompt: vi.fn().mockImplementation(async () => prompt),
        savePrompt: vi.fn().mockImplementation(async ({ content }) => {
          prompt = { version: prompt.version + 1, content }
          return prompt
        }),
        listAIModels: vi.fn().mockResolvedValue([]),
        prefillClarification: vi.fn(),
      },
    } as never)
    const draft = { ...createEmptyJobDefinitionDraft(), jdText: '一段真实 JD' }

    await runtime.saveDraft(draft)
    expect(await runtime.loadDraft()).toEqual(draft)

    const savedPrompt = await runtime.savePrompt('自定义提示词')
    await runtime.clearDraft()
    expect(await runtime.loadDraft()).toBeNull()
    expect(await runtime.loadPrompt()).toEqual(savedPrompt)
  })

  it('把完整输入交给真实服务端生成器，不使用本地模板兜底', async () => {
    const input = {
      modelId: 7,
      title: 'FDE 工程师',
      department: '解决方案部',
      jdText: '负责企业 AI 项目交付。',
      clarification: {
        hiringReason: '缺少独立交付人才',
        ninetyDayOutcome: '主导一个项目上线',
        keyScenario: '客户需求模糊且上线紧迫',
        mustHave: '复杂 B 端交付',
        trainableAndBonus: 'AI 工具经验',
        disqualifiers: '无法说清个人贡献',
      },
      owners: {
        hr: { id: '1', name: '传忻 · HRBP' },
        business: { id: '2', name: '林然 · FDE 负责人' },
        final: { id: '3', name: '周嘉 · 业务负责人' },
      },
      prompt: { version: 3, content: '只输出严格 JSON' },
    }
    const aiCard = createJobCardFixture(input)
    const generateOnServer = vi.fn().mockResolvedValue(aiCard)
    const runtime = createStandaloneJobDefinitionRuntime({
      delayMs: 0,
      generateJobCard: generateOnServer,
    } as never)

    const result = await runtime.generateJobCard(input)

    expect(generateOnServer).toHaveBeenCalledOnce()
    expect(generateOnServer).toHaveBeenCalledWith(input)
    expect((result as typeof aiCard).modelName).toBe('claude-opus-4-7')
  })

  it('只从 JD 中提取明确出现的岗位名称和部门', () => {
    expect(inferJobIdentity('岗位名称：FDE 工程师\n所属部门：解决方案部')).toEqual({
      title: 'FDE 工程师',
      department: '解决方案部',
    })
  })
})
