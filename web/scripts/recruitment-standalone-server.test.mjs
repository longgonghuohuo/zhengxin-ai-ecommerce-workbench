import assert from 'node:assert/strict'
import { mkdtemp, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'
import test from 'node:test'
import {
  createCodexModelGenerator,
  createRecruitmentStandaloneServer,
} from './recruitment-standalone-server.mjs'

const criterion = (index, weight) => ({
  label: `标准 ${index}`,
  type: index === 5 ? 'trainable' : 'required',
  description: `标准 ${index} 与岗位结果的关系。`,
  supporting_jd_evidence: [`JD 依据 ${index}`],
  supporting_clarification_evidence: [`澄清依据 ${index}`],
  source_status: 'confirmed',
  weight,
  primary_stage: index === 4 ? 'hr' : index === 5 ? 'final' : 'business',
  verification_question: `请讲标准 ${index} 的真实经历。`,
  follow_up_questions: ['你的关键判断是什么？', '如何确认结果有效？'],
  evidence_to_capture: ['个人责任', '结果证据'],
  anchor_1: '没有提供有效证据。',
  anchor_3: '能说明行动和结果。',
  anchor_5: '能在复杂场景稳定复现。',
  bias_warning: '不要用表达流畅度代替事实证据。',
})

const modelJSON = JSON.stringify({
  assistant_summary: '围绕入职结果形成 5 项可复核标准。',
  prompt_version: 3,
  role_analysis: {
    mission: '把模糊的企业 AI 需求转成可验收结果。',
    ninety_day_outcome: '独立主导一个项目上线并完成验收。',
    key_success_conditions: ['需求澄清', '复杂项目交付'],
    main_failure_risks: ['只会演示模型，不能完成业务交付'],
    criteria_design_logic: '标准覆盖结果交付、专业判断、协作和学习复盘。',
  },
  input_usage: {
    job_description: 'used',
    recruitment_clarification: 'used',
    company_context_fields_used: [],
    interview_stages_used: ['hr', 'business', 'final'],
    missing_context: ['company_context'],
  },
  needs_confirmation: [],
  criteria: [
    criterion(1, 25),
    criterion(2, 20),
    criterion(3, 20),
    criterion(4, 20),
    criterion(5, 15),
  ],
  coverage_check: {
    covered_jd_requirements: ['需求澄清', '项目交付'],
    uncovered_jd_requirements: [],
    weight_total: 100,
  },
})

const requestBody = {
  title: 'FDE 工程师',
  department: '解决方案部',
  jdText: '负责企业 AI 项目的需求澄清、方案设计和落地交付。',
  clarification: {
    hiringReason: '缺少能独立交付的人',
    ninetyDayOutcome: '90 天内主导一个项目上线',
    keyScenario: '客户需求模糊且多方目标不一致',
    mustHave: '复杂 B 端交付与跨团队推进',
    trainableAndBonus: 'AI 工具经验是加分项',
    disqualifiers: '无法说清个人贡献',
  },
  owners: {
    hr: { id: '1', name: '传忻 · HRBP' },
    business: { id: '2', name: '林然 · FDE 负责人' },
    final: { id: '3', name: '周嘉 · 业务负责人' },
  },
  prompt: { version: 3, content: '只输出严格 JSON' },
}

test('Codex 本地模型接收提示词并通过 JSON Schema 输出文件返回结果', async () => {
  let invocation
  const generator = createCodexModelGenerator({
    command: '/Applications/ChatGPT.app/Contents/Resources/codex',
    modelName: 'gpt-5.6-sol',
    run: async (input) => {
      invocation = input
      const outputArgument = input.args.indexOf('--output-last-message')
      await writeFile(input.args[outputArgument + 1], modelJSON)
      return { stdout: '', stderr: '' }
    },
  })

  const generated = await generator({
    systemPrompt: '只输出严格 JSON',
    userPrompt: '<job_description>负责企业 AI 项目交付</job_description>',
  })

  assert.equal(generated.modelName, 'gpt-5.6-sol')
  assert.equal(generated.text, modelJSON)
  assert.equal(invocation.command, '/Applications/ChatGPT.app/Contents/Resources/codex')
  assert.ok(invocation.args.includes('--output-schema'))
  assert.match(invocation.input, /负责企业 AI 项目交付/)
  assert.match(invocation.input, /不得访问文件、运行命令/)
})

test('本地服务同时提供静态页面和真实模型岗位卡接口', async (t) => {
  const webDir = await mkdtemp(path.join(tmpdir(), 'recruitment-standalone-'))
  await writeFile(
    path.join(webDir, 'recruitment-clarification-preview.html'),
    '<h1>招聘岗位定义</h1>'
  )
  t.after(() => rm(webDir, { recursive: true, force: true }))

  let received
  const app = createRecruitmentStandaloneServer({
    webDir,
    host: '127.0.0.1',
    port: 0,
    generateModelText: async (input) => {
      received = input
      return { text: modelJSON, modelName: 'claude-opus-4-7' }
    },
  })
  const address = await app.listen()
  t.after(() => app.close())

  const page = await fetch(`${address}/recruitment-clarification-preview.html`)
  assert.equal(page.status, 200)
  assert.match(await page.text(), /招聘岗位定义/)

  const response = await fetch(`${address}/api/recruitment/generateJobCard`, {
    method: 'POST',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify(requestBody),
  })
  const payload = await response.json()

  assert.equal(response.status, 200)
  assert.equal(payload.code, 0)
  assert.equal(payload.data.modelName, 'claude-opus-4-7')
  assert.equal(payload.data.criteria.length, 5)
  assert.equal(received.systemPrompt, '只输出严格 JSON')
  assert.match(received.userPrompt, /负责企业 AI 项目/)
  assert.match(received.userPrompt, /90 天内主导一个项目上线/)
  assert.match(received.userPrompt, /传忻 · HRBP/)
})

test('模型返回非 JSON 时返回明确错误且没有岗位卡数据', async (t) => {
  const webDir = await mkdtemp(path.join(tmpdir(), 'recruitment-standalone-invalid-'))
  t.after(() => rm(webDir, { recursive: true, force: true }))
  const app = createRecruitmentStandaloneServer({
    webDir,
    host: '127.0.0.1',
    port: 0,
    generateModelText: async () => ({ text: '这不是 JSON', modelName: 'claude-opus-4-7' }),
  })
  const address = await app.listen()
  t.after(() => app.close())

  const response = await fetch(`${address}/api/recruitment/generateJobCard`, {
    method: 'POST',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify(requestBody),
  })
  const payload = await response.json()

  assert.equal(response.status, 200)
  assert.notEqual(payload.code, 0)
  assert.match(payload.msg, /严格 JSON/)
  assert.equal('data' in payload, false)
})

test('本地服务把已授权录音交给真实转写接口', async (t) => {
  const webDir = await mkdtemp(path.join(tmpdir(), 'recruitment-standalone-transcribe-'))
  t.after(() => rm(webDir, { recursive: true, force: true }))
  let received
  const app = createRecruitmentStandaloneServer({
    webDir,
    host: '127.0.0.1',
    port: 0,
    generateModelText: async () => ({ text: modelJSON, modelName: 'test' }),
    transcriptionModels: [
      {
        modelId: 9,
        name: 'test-asr',
        displayName: '测试转写模型',
        providerName: '测试服务商',
        pointsPerHour: 120,
        available: true,
      },
    ],
    transcribeRecording: async (file, modelId) => {
      received = { file, modelId }
      return { transcript: '候选人说明了项目责任和验收结果。', modelName: 'gpt-4o-mini-transcribe' }
    },
  })
  const address = await app.listen()
  t.after(() => app.close())

  const form = new FormData()
  form.append('authorized', 'true')
  form.append('billingConfirmed', 'true')
  form.append('modelId', '9')
  form.append('file', new File([Buffer.from('RIFF fake wav')], 'HR一面.wav', { type: 'audio/wav' }))
  const response = await fetch(`${address}/api/recruitment/transcribeRecording`, {
    method: 'POST',
    body: form,
  })
  const payload = await response.json()

  assert.equal(payload.code, 0)
  assert.equal(payload.data.transcript, '候选人说明了项目责任和验收结果。')
  assert.equal(received.file.name, 'HR一面.wav')
  assert.equal(received.modelId, 9)
})

test('本地服务公开模型价格但不公开凭证', async (t) => {
  const webDir = await mkdtemp(path.join(tmpdir(), 'recruitment-standalone-models-'))
  t.after(() => rm(webDir, { recursive: true, force: true }))
  const app = createRecruitmentStandaloneServer({
    webDir,
    host: '127.0.0.1',
    port: 0,
    transcriptionModels: [
      {
        modelId: 12,
        name: 'seed-asr',
        displayName: '豆包语音识别',
        providerName: '火山引擎',
        pointsPerHour: 200,
        available: true,
      },
    ],
  })
  const address = await app.listen()
  t.after(() => app.close())

  const response = await fetch(`${address}/api/recruitment/getTranscriptionModels`)
  const payload = await response.json()
  assert.equal(payload.code, 0)
  assert.equal(payload.data[0].modelId, 12)
  assert.equal(payload.data[0].pointsPerHour, 200)
  assert.equal('apiKey' in payload.data[0], false)
})
