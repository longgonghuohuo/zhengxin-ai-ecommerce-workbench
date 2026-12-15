import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { JobDefinitionDraft, JobDefinitionRuntime } from './job-definition-contract'
import { createEmptyJobDefinitionDraft } from './job-definition-contract'
import { createJobCardFixture } from './job-card-test-fixture'
import { JobDefinitionWorkbench } from './job-definition-workbench'

const prompt = { version: 3, content: '基于 JD 和澄清答案生成 5 至 7 项标准' }
const clarificationPrompt = { version: 1, content: '根据 JD 生成六项澄清初稿' }
const models = [
  {
    modelId: 7,
    name: 'qwen3.7-plus',
    displayName: '千问 3.7 Plus',
    providerName: '阿里云百炼·千问',
    recommended: true,
    inputPrice: 2,
    outputPrice: 8,
  },
  {
    modelId: 8,
    name: 'qwen3.8-max',
    displayName: '千问 3.8 Max',
    providerName: '阿里云百炼·千问',
    recommended: false,
    inputPrice: 12,
    outputPrice: 36,
  },
]
const members = [
  { id: '1', name: '传忻 · HRBP' },
  { id: '2', name: '林然 · FDE 负责人' },
  { id: '3', name: '周嘉 · 业务负责人' },
]

const makeRuntime = (loadedDraft: JobDefinitionDraft | null = null) => {
  const runtime: JobDefinitionRuntime = {
    loadDraft: vi.fn().mockResolvedValue(loadedDraft),
    saveDraft: vi.fn().mockResolvedValue(undefined),
    clearDraft: vi.fn().mockResolvedValue(undefined),
    loadPrompt: vi.fn().mockResolvedValue(prompt),
    savePrompt: vi.fn().mockResolvedValue({ version: 4, content: '新提示词' }),
    loadClarificationPrompt: vi.fn().mockResolvedValue(clarificationPrompt),
    saveClarificationPrompt: vi.fn().mockResolvedValue({ version: 2, content: '新澄清提示词' }),
    listAIModels: vi.fn().mockResolvedValue(models),
    prefillClarification: vi.fn().mockResolvedValue({
      title: 'FDE 工程师',
      department: '解决方案部',
      clarification: {
        hiringReason: '缺少独立交付人才',
        ninetyDayOutcome: '主导一个项目上线',
        keyScenario: '客户需求模糊且上线紧迫',
        mustHave: '复杂 B 端交付',
        trainableAndBonus: 'AI 工具经验',
        disqualifiers: '无法说清个人贡献',
      },
      uncertainties: [],
      modelId: 7,
      modelName: 'qwen3.8-max',
      promptVersion: 1,
    }),
    listMembers: vi.fn().mockResolvedValue(members),
    generateJobCard: vi.fn().mockImplementation(async (input) => createJobCardFixture(input)),
  }
  return runtime
}

describe('JobDefinitionWorkbench', () => {
  beforeEach(() => {
    window.scrollTo = vi.fn()
  })

  it('打开后直接粘贴 JD，没有开始步骤或并行输入', async () => {
    const runtime = makeRuntime()
    render(<JobDefinitionWorkbench runtime={runtime} />)

    const editor = await screen.findByLabelText('JD 原文')
    expect(screen.getByRole('heading', { name: '粘贴 JD' })).toBeInTheDocument()
    expect(screen.queryByText('选择起点')).not.toBeInTheDocument()
    expect(screen.queryByText('让 AI 帮我写 JD')).not.toBeInTheDocument()
    expect(screen.getAllByRole('textbox')).toHaveLength(1)
    expect(screen.getByLabelText('岗位定义进度')).toHaveTextContent(
      /1\s*粘贴 JD\s*2\s*澄清\s*3\s*岗位卡/
    )

    fireEvent.change(editor, { target: { value: '岗位名称：FDE 工程师\n'.repeat(180) } })
    expect(screen.getByRole('button', { name: '去澄清需求' })).toBeVisible()
    await userEvent.click(screen.getByRole('button', { name: '去澄清需求' }))
    expect(await screen.findByRole('heading', { name: '招聘需求澄清' })).toBeInTheDocument()
  })

  it('把完整澄清答案、负责人和提示词快照交给运行适配器', async () => {
    const loadedDraft: JobDefinitionDraft = {
      ...createEmptyJobDefinitionDraft(),
      step: 'clarification',
      jdText: '岗位名称：FDE 工程师\n所属部门：解决方案部\n负责企业 AI 项目交付。',
      title: 'FDE 工程师',
      department: '解决方案部',
      owners: {
        hr: members[0],
        business: members[1],
        final: members[2],
      },
    }
    const runtime = makeRuntime(loadedDraft)
    render(<JobDefinitionWorkbench runtime={runtime} />)

    const user = userEvent.setup()
    await user.type(await screen.findByLabelText(/1\. 为什么现在要招/), '缺少独立交付人才')
    await user.type(screen.getByLabelText(/2\. 入职 90 天/), '主导一个项目上线')
    await user.type(screen.getByLabelText(/3\. 最能区分/), '客户需求模糊且上线紧迫')
    await user.type(screen.getByLabelText(/4\. 哪些能力/), '复杂 B 端交付')

    const generateButton = screen.getByRole('button', { name: '生成岗位卡' })
    expect(generateButton).toBeEnabled()
    await user.click(generateButton)

    expect(await screen.findByRole('heading', { name: 'FDE 工程师' })).toBeInTheDocument()
    expect(runtime.generateJobCard).toHaveBeenCalledWith(
      expect.objectContaining({
        title: 'FDE 工程师',
        modelId: 7,
        department: '解决方案部',
        jdText: expect.stringContaining('负责企业 AI 项目交付'),
        clarification: expect.objectContaining({ ninetyDayOutcome: '主导一个项目上线' }),
        owners: expect.objectContaining({ business: members[1] }),
        prompt,
      })
    )
    expect(screen.getAllByRole('article')).toHaveLength(6)
    expect(screen.getByText('传忻 · HRBP')).toBeInTheDocument()
    expect(screen.getByText('林然 · FDE 负责人')).toBeInTheDocument()
    expect(screen.getByText('周嘉 · 业务负责人')).toBeInTheDocument()
  })

  it('默认选择较快模型，生成期间弹窗显示可核验的处理进度', async () => {
    const loadedDraft: JobDefinitionDraft = {
      ...createEmptyJobDefinitionDraft(),
      step: 'clarification',
      jdText: '负责企业 AI 项目交付。',
      title: 'FDE 工程师',
      department: '解决方案部',
      owners: { hr: members[0], business: members[1], final: members[2] },
    }
    const runtime = makeRuntime(loadedDraft)
    vi.mocked(runtime.generateJobCard).mockImplementation(
      () => new Promise(() => undefined)
    )

    render(<JobDefinitionWorkbench runtime={runtime} />)
    expect(await screen.findByLabelText('AI 模型')).toHaveTextContent('千问 3.7 Plus')
    await userEvent.click(await screen.findByRole('button', { name: '生成岗位卡' }))

    const dialog = await screen.findByRole('dialog', { name: '正在生成岗位卡' })
    const status = within(dialog).getByRole('status')
    expect(status).toHaveTextContent(/正在用\s*千问 3\.7 Plus/)
    expect(status).toHaveTextContent('已等待 0:00')
    const progress = within(dialog).getByRole('list', { name: '岗位卡生成进度' })
    expect(progress).toHaveTextContent('读取 JD 与澄清答案')
    expect(progress).toHaveTextContent('提炼岗位使命与成功条件')
    expect(progress).toHaveTextContent('生成 5–7 项评判标准')
    expect(progress).toHaveTextContent('校验权重、问题与评分锚点')
    expect(within(dialog).queryByRole('button', { name: /close/i })).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: '正在生成', hidden: true })).toBeDisabled()
  })

  it('刷新回读已生成岗位卡，且可返回澄清页', async () => {
    const base = {
      title: 'FDE 工程师',
      department: '解决方案部',
      jdText: '负责企业 AI 项目交付。',
      clarification: {
        hiringReason: '缺少独立交付人才',
        ninetyDayOutcome: '主导一个项目上线',
        keyScenario: '客户需求模糊且上线紧迫',
        mustHave: '复杂 B 端交付',
        trainableAndBonus: '',
        disqualifiers: '',
      },
      owners: { hr: members[0], business: members[1], final: members[2] },
    }
    const card = createJobCardFixture({ ...base, modelId: 7, prompt })
    const runtime = makeRuntime({
      schemaVersion: 1,
      step: 'card',
      ...base,
      aiModelId: 7,
      uncertainties: [],
      card,
    })

    render(<JobDefinitionWorkbench runtime={runtime} />)
    expect(await screen.findByRole('heading', { name: 'FDE 工程师' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: '进入招聘工作台' })).toHaveAttribute(
      'href',
      '/recruitment-hifi.html?from=job-card'
    )
    await userEvent.click(screen.getByRole('button', { name: '返回招聘需求澄清' }))
    expect(await screen.findByDisplayValue('主导一个项目上线')).toBeInTheDocument()
  })

  it('正式运行时从最新版岗位卡直接创建岗位并返回工作台', async () => {
    const base = {
      title: 'FDE 工程师',
      department: '解决方案部',
      jdText: '负责企业 AI 项目交付。',
      clarification: {
        hiringReason: '缺少独立交付人才',
        ninetyDayOutcome: '主导一个项目上线',
        keyScenario: '客户需求模糊且上线紧迫',
        mustHave: '复杂 B 端交付',
        trainableAndBonus: '',
        disqualifiers: '',
      },
      owners: { hr: members[0], business: members[1], final: members[2] },
    }
    const card = createJobCardFixture({ ...base, modelId: 7, prompt })
    const runtime = makeRuntime({
      schemaVersion: 1,
      step: 'card',
      ...base,
      aiModelId: 7,
      uncertainties: [],
      card,
    })
    runtime.publishJobCard = vi.fn().mockResolvedValue({ jobId: 42 })
    const onPublished = vi.fn()

    render(<JobDefinitionWorkbench runtime={runtime} onPublished={onPublished} />)

    await userEvent.click(await screen.findByRole('button', { name: '创建岗位卡' }))
    expect(runtime.publishJobCard).toHaveBeenCalledWith(card)
    expect(onPublished).toHaveBeenCalledWith(42)
    expect(screen.queryByRole('link', { name: '进入招聘工作台' })).not.toBeInTheDocument()
  })

  it('岗位卡使用固定目录和单列详情，不让评分信息横向跳读', async () => {
    const base = {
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
      owners: { hr: members[0], business: members[1], final: members[2] },
    }
    const card = createJobCardFixture({ ...base, modelId: 7, prompt })
    const runtime = makeRuntime({
      schemaVersion: 1,
      step: 'card',
      ...base,
      aiModelId: 7,
      uncertainties: [],
      card,
    })

    render(<JobDefinitionWorkbench runtime={runtime} />)

    expect(await screen.findByRole('navigation', { name: '评价标准目录' })).toBeInTheDocument()
    expect(screen.queryByText('1 分')).not.toBeInTheDocument()

    await userEvent.click(screen.getByRole('button', { name: '展开结果交付的评估详情' }))
    const anchors = screen.getByRole('list', { name: '评分锚点' })
    expect(within(anchors).getAllByRole('listitem')).toHaveLength(3)
    expect(within(anchors).getByText('1 分')).toBeInTheDocument()
    expect(within(anchors).getByText('3 分')).toBeInTheDocument()
    expect(within(anchors).getByText('5 分')).toBeInTheDocument()
  })

  it('生成失败后保留表单并可重试', async () => {
    const loadedDraft: JobDefinitionDraft = {
      ...createEmptyJobDefinitionDraft(),
      step: 'clarification',
      jdText: '一段真实 JD',
      title: '产品经理',
      department: '产品部',
      clarification: {
        hiringReason: '解决产品方向问题',
        ninetyDayOutcome: '交付一个可验收版本',
        keyScenario: '在信息不全时做产品决策',
        mustHave: '用户研究和结果定义',
        trainableAndBonus: '',
        disqualifiers: '',
      },
      owners: { hr: members[0], business: members[1], final: members[2] },
    }
    const runtime = makeRuntime(loadedDraft)
    vi.mocked(runtime.generateJobCard).mockRejectedValueOnce(new Error('当前生成服务不可用'))
    render(<JobDefinitionWorkbench runtime={runtime} />)

    await userEvent.click(await screen.findByRole('button', { name: '生成岗位卡' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('当前生成服务不可用')
    expect(screen.getByDisplayValue('交付一个可验收版本')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '生成岗位卡' })).toBeEnabled()
    await waitFor(() => expect(runtime.saveDraft).toHaveBeenCalled())
  })
})
