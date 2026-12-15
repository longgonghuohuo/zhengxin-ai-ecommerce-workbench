import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'
import { createEmptyJobDefinitionDraft } from '../job-definition/job-definition-contract'
import { createJobCardFixture } from '../job-definition/job-card-test-fixture'
import { standaloneStorageKeys } from '../job-definition/standalone-job-definition-runtime'
import { RecruitmentHifiApp } from './recruitment-hifi-app'

beforeAll(() => {
  Object.defineProperty(URL, 'createObjectURL', {
    configurable: true,
    value: vi.fn(() => 'blob:prototype-resume'),
  })
  Object.defineProperty(URL, 'revokeObjectURL', {
    configurable: true,
    value: vi.fn(),
  })
  Object.defineProperty(HTMLMediaElement.prototype, 'play', {
    configurable: true,
    value: vi.fn(function (this: HTMLMediaElement) {
      fireEvent.play(this)
      return Promise.resolve()
    }),
  })
  Object.defineProperty(HTMLMediaElement.prototype, 'pause', {
    configurable: true,
    value: vi.fn(function (this: HTMLMediaElement) {
      fireEvent.pause(this)
    }),
  })
})

beforeEach(() => {
  window.localStorage.clear()
  window.history.replaceState({}, '', '/')
})

const getFdeCard = () => {
  const heading = screen.getAllByRole('heading', { name: 'FDE 工程师' })[0]
  const card = heading?.closest('[data-slot="card"]')
  if (!card) throw new Error('FDE 岗位卡不存在')
  return card as HTMLElement
}

const openFdePipeline = async (user: ReturnType<typeof userEvent.setup>) => {
  await user.click(within(getFdeCard()).getByRole('button', { name: /查看候选人/ }))
}

describe('RecruitmentHifiApp', () => {
  it('从已生成岗位卡直达完整工作台，并在后续评分中继承新标准', async () => {
    const base = {
      title: 'FDE 工程师',
      department: '解决方案部',
      jdText: '负责企业 AI 项目交付。',
      clarification: {
        hiringReason: '缺少独立交付人才',
        ninetyDayOutcome: '完成一个项目上线和回读',
        keyScenario: '客户需求模糊且时间紧迫',
        mustHave: '复杂 B 端交付',
        trainableAndBonus: '',
        disqualifiers: '',
      },
      owners: {
        hr: { id: 'member-hr', name: '传忻 · HRBP' },
        business: { id: 'member-fde', name: '林然 · FDE 负责人' },
        final: { id: 'member-business', name: '周嘉 · 业务负责人' },
      },
    }
    const card = createJobCardFixture({
      modelId: 7,
      ...base,
      prompt: { version: 4, content: '生成可核验的岗位标准' },
    })
    window.localStorage.setItem(
      standaloneStorageKeys.draft,
      JSON.stringify({ ...createEmptyJobDefinitionDraft(), ...base, step: 'card', card })
    )
    window.history.replaceState({}, '', '/recruitment-hifi.html?from=job-card')

    const user = userEvent.setup({ pointerEventsCheck: 0 })
    render(<RecruitmentHifiApp />)

    expect(screen.getByRole('heading', { name: '候选人阶段看板' })).toBeInTheDocument()
    expect(screen.getByText('岗位标准 v4')).toBeInTheDocument()
    expect(
      within(screen.getByRole('region', { name: 'HR 一面' })).getByText('负责人：传忻')
    ).toBeInTheDocument()

    const candidateButton = screen.getByText('林晓').closest('button')
    if (!candidateButton) throw new Error('林晓候选人卡不存在')
    await user.click(candidateButton)
    await user.click(screen.getByRole('tab', { name: '当前任务' }))

    const scoreRegion = screen.getByRole('region', { name: '岗位评分（选填）' })
    expect(within(scoreRegion).getByText('结果交付')).toBeInTheDocument()
    expect(scoreRegion.querySelectorAll('article')).toHaveLength(6)
  })

  it('岗位卡展示完整漏斗并进入带双简历入口的阶段看板', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    render(<RecruitmentHifiApp />)

    const jobCard = getFdeCard()
    expect(within(jobCard).getByText('提交简历')).toBeInTheDocument()
    expect(within(jobCard).getByText('约到一面')).toBeInTheDocument()
    expect(within(jobCard).getByText('一面通过')).toBeInTheDocument()
    expect(within(jobCard).getByText('进入二面')).toBeInTheDocument()
    expect(within(jobCard).getByText('二面通过')).toBeInTheDocument()
    expect(within(jobCard).getByText('进入终面')).toBeInTheDocument()
    expect(within(jobCard).getByText('录取')).toBeInTheDocument()

    await openFdePipeline(user)

    expect(screen.getByRole('heading', { name: '候选人阶段看板' })).toBeInTheDocument()
    expect(screen.getByRole('region', { name: '简历初筛' })).toBeInTheDocument()
    expect(
      within(screen.getByRole('region', { name: '简历初筛' })).getByText('负责人：潘瑞')
    ).toBeInTheDocument()
    expect(
      within(screen.getByRole('region', { name: 'HR 一面' })).getByText('负责人：传忻')
    ).toBeInTheDocument()
    expect(
      within(screen.getByRole('region', { name: '业务二面' })).getByText('负责人：林然')
    ).toBeInTheDocument()
    expect(
      within(screen.getByRole('region', { name: '终面' })).getByText('负责人：周嘉')
    ).toBeInTheDocument()
    expect(
      within(screen.getByRole('region', { name: '已录取' })).getByText('负责人：徐婷')
    ).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '添加简历' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /导入简历/ })).toBeInTheDocument()
    expect(screen.getByText('建议 3.9 分')).toBeInTheDocument()
    expect(screen.getByText('AI 已初筛 · 待 HR 确认')).toBeInTheDocument()
  })

  it('从一句模糊需求生成 JD、评判标准并创建岗位卡', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    render(<RecruitmentHifiApp />)

    await user.click(screen.getByRole('button', { name: '新建岗位' }))
    expect(screen.getByRole('heading', { name: '岗位需求澄清' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '上传现有 JD' })).not.toBeInTheDocument()
    expect(screen.getByPlaceholderText(/粘贴一段已有 JD/)).toBeInTheDocument()
    expect(screen.getByRole('log', { name: '岗位澄清对话记录' })).not.toContainElement(
      screen.getByLabelText('描述招聘需求')
    )

    await user.type(
      screen.getByLabelText('描述招聘需求'),
      '我要招一个能驻场、懂业务、能独立交付 AI 项目的 FDE'
    )
    await user.click(screen.getByRole('button', { name: '发送' }))

    expect(screen.getByText(/我先整理出一版「FDE 工程师」JD/)).toBeInTheDocument()
    expect(screen.getByText('岗位使命')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /确认 JD，生成评判标准/ }))

    expect(screen.getByRole('heading', { name: '候选人评判标准' })).toBeInTheDocument()
    expect(screen.getByText('复杂问题拆解')).toBeInTheDocument()
    expect(screen.getByText('端到端交付')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: '采用这套评判标准' }))

    const createButton = screen.getByRole('button', { name: /创建岗位卡/ })
    expect(createButton).toBeEnabled()
    await user.click(createButton)

    await waitFor(() =>
      expect(screen.getAllByRole('heading', { name: 'FDE 工程师' }).length).toBeGreaterThan(1)
    )
  })

  it('萃取机器人提示词可以在当前原型会话内更新版本', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    render(<RecruitmentHifiApp />)

    await user.click(screen.getByRole('button', { name: '新建岗位' }))
    await user.click(screen.getByRole('button', { name: /编辑提示词 · v7/ }))

    expect(screen.getByRole('heading', { name: '编辑萃取机器人提示词' })).toBeInTheDocument()
    const prompt = screen.getByLabelText('萃取机器人提示词')
    await user.type(prompt, ' 每次只问一个关键问题。')
    await user.click(screen.getByRole('button', { name: '保存为 v8' }))

    expect(screen.getByRole('button', { name: /编辑提示词 · v8/ })).toBeInTheDocument()
  })

  it('JD 形成后可以先保存岗位草稿并继续澄清', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    render(<RecruitmentHifiApp />)

    await user.click(screen.getByRole('button', { name: '新建岗位' }))
    await user.type(screen.getByLabelText('描述招聘需求'), '我要招一个企业 AI 项目 FDE')
    await user.click(screen.getByRole('button', { name: '发送' }))
    await user.click(screen.getByRole('button', { name: '保存草稿' }))

    expect(screen.getByText('草稿')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: '继续澄清' }))
    expect(screen.getByRole('heading', { name: '岗位需求澄清' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /确认 JD，生成评判标准/ })).toBeInTheDocument()
  })

  it('两个简历入口复用同一导入流程并生成 AI 分数和招呼话术', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    render(<RecruitmentHifiApp />)

    await openFdePipeline(user)
    await user.click(screen.getByRole('button', { name: '添加简历' }))

    expect(screen.getByRole('heading', { name: '导入候选人简历' })).toBeInTheDocument()
    const input = document.querySelector('input[type="file"]') as HTMLInputElement
    await user.upload(
      input,
      new File(['prototype'], '顾晨-FDE简历.pdf', { type: 'application/pdf' })
    )

    expect(await screen.findByText('简历已载入', {}, { timeout: 2000 })).toBeInTheDocument()
    expect(screen.getByText('AI 简历初筛')).toBeInTheDocument()
    expect(screen.getByText('4.2')).toBeInTheDocument()
    expect((screen.getByLabelText('建议招呼话术') as HTMLTextAreaElement).value).toContain(
      '你好顾晨'
    )

    const createButton = screen.getByRole('button', { name: '确认并创建初筛任务' })
    expect(createButton).toBeEnabled()
    await user.click(createButton)

    await waitFor(() => expect(screen.getByText('顾晨').closest('button')).toBeInTheDocument())
    expect(screen.getByText('建议 4.2 分')).toBeInTheDocument()
  })

  it('点击人物卡在右侧展示完整档案而不是离开看板', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    render(<RecruitmentHifiApp />)

    await openFdePipeline(user)
    const candidateButton = screen.getByText('林晓').closest('button')
    if (!candidateButton) throw new Error('林晓候选人卡不存在')
    await user.click(candidateButton)

    expect(screen.getByRole('heading', { name: '林晓' })).toBeInTheDocument()
    expect(screen.getByRole('dialog').className).toContain('sm:!w-[72vw]')
    expect(screen.getByRole('dialog').className).toContain('sm:!max-w-[720px]')
    expect(screen.getByRole('tab', { name: '完整档案' })).toBeInTheDocument()
    expect(screen.getByText('阶段交接与评价')).toBeInTheDocument()
    expect(screen.getByText('简历初筛通过')).toBeInTheDocument()
    expect(screen.getByText('招呼话术')).toBeInTheDocument()

    await user.click(screen.getByRole('tab', { name: '当前任务' }))
    expect(screen.getByRole('dialog')).toHaveClass('font-sans')
    expect(screen.getByRole('region', { name: '本轮录音（选填）' })).toBeInTheDocument()
    const scoreRegion = screen.getByRole('region', { name: '岗位评分（选填）' })
    expect(scoreRegion).toBeInTheDocument()
    expect(within(scoreRegion).getByLabelText('岗位评分项')).toHaveClass('font-sans')
    expect(screen.getByRole('region', { name: '提交本轮决定' })).toBeInTheDocument()
    expect(screen.getByLabelText('下一负责人')).toBeInTheDocument()

    await user.click(screen.getByRole('tab', { name: '简历' }))
    expect(screen.getByRole('tab', { name: /原文件/ })).toBeInTheDocument()
    expect(screen.getByRole('tab', { name: /文字解析/ })).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Close' }))
    expect(screen.getByRole('heading', { name: '候选人阶段看板' })).toBeInTheDocument()
  })

  it('完整档案中的历史录音可以直接回放', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    render(<RecruitmentHifiApp />)

    await openFdePipeline(user)
    const candidateButton = screen.getByText('周凯').closest('button')
    if (!candidateButton) throw new Error('周凯候选人卡不存在')
    await user.click(candidateButton)

    const recordingButton = screen.getByRole('button', { name: /周凯-HR一面.m4a.*回放/ })
    await user.click(recordingButton)
    expect(screen.getByRole('button', { name: /周凯-HR一面.m4a.*播放中/ })).toBeInTheDocument()
  })

  it('HR 一面提交后进入业务二面，并创建一个全新的当前任务', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    render(<RecruitmentHifiApp />)

    await openFdePipeline(user)
    const candidateButton = screen.getByText('林晓').closest('button')
    if (!candidateButton) throw new Error('林晓候选人卡不存在')
    await user.click(candidateButton)
    await user.click(screen.getByRole('tab', { name: '当前任务' }))

    const recordingInput = screen
      .getByRole('region', { name: '本轮录音（选填）' })
      .querySelector('input[type="file"]') as HTMLInputElement
    await user.upload(
      recordingInput,
      new File(['prototype-audio'], '林晓-HR一面.m4a', { type: 'audio/mp4' })
    )
    await user.click(screen.getByRole('button', { name: '提交并进入业务二面' }))

    const businessColumn = screen.getByRole('region', { name: '业务二面' })
    const movedCandidateButton = within(businessColumn).getByText('林晓').closest('button')
    if (!movedCandidateButton) throw new Error('林晓未进入业务二面')
    await user.click(movedCandidateButton)
    await user.click(screen.getByRole('tab', { name: '当前任务' }))

    expect(screen.getByText('尚未上传本轮录音')).toBeInTheDocument()
    const scoreRegion = screen.getByRole('region', { name: '岗位评分（选填）' })
    expect(within(scoreRegion).getByText('—')).toBeInTheDocument()
    expect(within(scoreRegion).queryAllByRole('button', { pressed: true })).toHaveLength(0)
  })
})
