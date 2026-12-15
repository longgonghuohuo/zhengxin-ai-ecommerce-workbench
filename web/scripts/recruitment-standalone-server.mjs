import { spawn } from 'node:child_process'
import { createReadStream } from 'node:fs'
import { access, mkdtemp, readFile, rm, stat } from 'node:fs/promises'
import http from 'node:http'
import os from 'node:os'
import path from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'
import { buildJobCriteriaGenerationInput } from '../src/plugins/recruitment/formal/job-criteria-generator-prompt.ts'
import { parseJobCardAIResponse } from '../src/plugins/recruitment/job-definition/job-card-ai-schema.ts'

const scriptDirectory = path.dirname(fileURLToPath(import.meta.url))
const defaultWebDirectory = path.resolve(scriptDirectory, '../dist')
const codexOutputSchemaPath = path.resolve(
  scriptDirectory,
  'recruitment-job-card-output.schema.json'
)
const maxRequestBytes = 2 * 1024 * 1024
const maxTranscriptionBytes = 25 * 1024 * 1024

const contentTypes = {
  '.css': 'text/css; charset=utf-8',
  '.html': 'text/html; charset=utf-8',
  '.ico': 'image/x-icon',
  '.js': 'text/javascript; charset=utf-8',
  '.json': 'application/json; charset=utf-8',
  '.png': 'image/png',
  '.svg': 'image/svg+xml',
  '.woff': 'font/woff',
  '.woff2': 'font/woff2',
}

const writeJSON = (response, payload, status = 200) => {
  response.writeHead(status, {
    'content-type': 'application/json; charset=utf-8',
    'cache-control': 'no-store',
  })
  response.end(JSON.stringify(payload))
}

const readJSONBody = async (request) => {
  const chunks = []
  let size = 0
  for await (const chunk of request) {
    size += chunk.length
    if (size > maxRequestBytes) throw new Error('请求内容不能超过 2 MB')
    chunks.push(chunk)
  }
  try {
    return JSON.parse(Buffer.concat(chunks).toString('utf8'))
  } catch (error) {
    const reason = error instanceof Error ? error.message : '无法解析'
    throw new Error(`请求不是有效 JSON：${reason}`)
  }
}

const readBody = async (request, limit) => {
  const chunks = []
  let size = 0
  for await (const chunk of request) {
    size += chunk.length
    if (size > limit) throw new Error('转写录音不能超过 25MB')
    chunks.push(chunk)
  }
  return Buffer.concat(chunks)
}

const readTranscriptionForm = async (request) => {
  const contentType = request.headers['content-type'] || ''
  if (!contentType.startsWith('multipart/form-data')) throw new Error('转写请求必须包含录音文件')
  const body = await readBody(request, maxTranscriptionBytes + 1024 * 1024)
  const form = await new Request('http://127.0.0.1/transcribe', {
    method: 'POST',
    headers: { 'content-type': contentType },
    body,
  }).formData()
  const file = form.get('file')
  if (!(file instanceof File) || file.size <= 0 || file.size > maxTranscriptionBytes) {
    throw new Error('转写录音不能为空或超过 25MB')
  }
  if (form.get('authorized') !== 'true') throw new Error('转写前请确认已获得录音使用授权')
  if (form.get('billingConfirmed') !== 'true')
    throw new Error('转写会产生组织积分费用，请确认后再继续')
  const modelId = Number(form.get('modelId'))
  if (!Number.isInteger(modelId) || modelId <= 0) throw new Error('请选择语音转写模型')
  return { file, modelId }
}

export const createOpenAIRecordingTranscriber = ({
  apiKey = process.env.OPENAI_API_KEY,
  baseURL = process.env.OPENAI_BASE_URL || 'https://api.openai.com/v1',
  modelName = process.env.RECRUITMENT_TRANSCRIBE_MODEL || 'gpt-4o-mini-transcribe',
  fetchImpl = fetch,
} = {}) => {
  if (!apiKey) throw new Error('本地尚未配置 OPENAI_API_KEY，无法调用语音转写模型')
  return async (file, selectedModelId = 1) => {
    if (selectedModelId !== 1) throw new Error('本地未配置所选语音转写模型')
    const form = new FormData()
    form.append('file', file, file.name)
    form.append('model', modelName)
    form.append('response_format', 'json')
    form.append('chunking_strategy', 'auto')
    const response = await fetchImpl(
      `${String(baseURL).replace(/\/+$/, '')}/audio/transcriptions`,
      {
        method: 'POST',
        headers: { authorization: `Bearer ${apiKey}` },
        body: form,
      }
    )
    const payload = await response.json().catch(() => ({}))
    if (!response.ok)
      throw new Error(payload?.error?.message || `语音模型返回 HTTP ${response.status}`)
    const transcript = String(payload?.text || '').trim()
    if (!transcript) throw new Error('语音识别模型返回空文字')
    return { transcript, modelId: selectedModelId, modelName: payload?.model || modelName }
  }
}

const requireGenerationInput = (value) => {
  if (!value || typeof value !== 'object') throw new Error('岗位卡生成输入不能为空')
  for (const key of ['title', 'department', 'jdText']) {
    if (typeof value[key] !== 'string' || !value[key].trim()) {
      throw new Error(`${key} 不能为空`)
    }
  }
  if (!value.clarification || !value.owners || !value.prompt) {
    throw new Error('JD、招聘需求澄清、负责人和提示词必须一起提交')
  }
  if (typeof value.prompt.version !== 'number' || typeof value.prompt.content !== 'string') {
    throw new Error('提示词版本或内容无效')
  }
  for (const key of ['hr', 'business', 'final']) {
    if (!value.owners[key]?.id || !value.owners[key]?.name) {
      throw new Error(`${key} 环节负责人不能为空`)
    }
  }
  return value
}

const recruitmentUserPrompt = (input) =>
  buildJobCriteriaGenerationInput({
    jobDescription: input.jdText,
    interviewStages: [
      { id: 'hr', goal: '核验动机、基础经历和不合适情况', owner: input.owners.hr.name },
      {
        id: 'business',
        goal: '核验岗位专业能力、关键场景判断和结果交付',
        owner: input.owners.business.name,
      },
      { id: 'final', goal: '核验长期潜力、学习复盘和关键风险', owner: input.owners.final.name },
    ],
    clarification: input.clarification,
  })

const anthropicMessagesURL = (baseURL) =>
  `${String(baseURL).trim().replace(/\/+$/, '').replace(/\/v1$/i, '')}/v1/messages`

export const createAnthropicModelGenerator = ({
  apiKey,
  baseURL,
  modelName,
  fetchImpl = fetch,
}) => {
  if (!apiKey) throw new Error('缺少 ANTHROPIC_AUTH_TOKEN')
  if (!baseURL) throw new Error('缺少 ANTHROPIC_BASE_URL')
  if (!modelName) throw new Error('缺少 ANTHROPIC_MODEL')

  return async ({ systemPrompt, userPrompt }) => {
    const controller = new AbortController()
    const timeout = setTimeout(() => controller.abort(), 120_000)
    let response
    try {
      response = await fetchImpl(anthropicMessagesURL(baseURL), {
        method: 'POST',
        headers: {
          'content-type': 'application/json',
          'anthropic-version': '2023-06-01',
          'x-api-key': apiKey,
          authorization: `Bearer ${apiKey}`,
        },
        body: JSON.stringify({
          model: modelName,
          max_tokens: 16_000,
          system: systemPrompt,
          messages: [{ role: 'user', content: userPrompt }],
          thinking: { type: 'adaptive' },
          output_config: { effort: 'high' },
        }),
        signal: controller.signal,
      })
    } catch (error) {
      if (error instanceof Error && error.name === 'AbortError') {
        throw new Error('模型分析超过 120 秒，请重试')
      }
      const reason = error instanceof Error ? error.message : '网络请求失败'
      throw new Error(`模型请求失败：${reason}`)
    } finally {
      clearTimeout(timeout)
    }

    let payload
    try {
      payload = await response.json()
    } catch {
      throw new Error(`模型服务返回了无法解析的响应（HTTP ${response.status}）`)
    }
    if (!response.ok) {
      const message = payload?.error?.message || payload?.message || `HTTP ${response.status}`
      throw new Error(`模型服务拒绝请求：${message}`)
    }
    const text = Array.isArray(payload?.content)
      ? payload.content
          .filter((block) => block?.type === 'text' && typeof block.text === 'string')
          .map((block) => block.text)
          .join('\n')
          .trim()
      : ''
    if (!text) throw new Error('模型完成了分析，但没有返回岗位卡 JSON')
    return { text, modelName: payload.model || modelName }
  }
}

const runCodex = ({ command, args, cwd, input, timeoutMs = 180_000 }) =>
  new Promise((resolve, reject) => {
    const child = spawn(command, args, {
      cwd,
      env: process.env,
      stdio: ['pipe', 'pipe', 'pipe'],
    })
    let stdout = ''
    let stderr = ''
    let settled = false
    const finish = (callback) => {
      if (settled) return
      settled = true
      clearTimeout(timeout)
      callback()
    }
    const append = (current, chunk) => `${current}${chunk}`.slice(-200_000)
    const timeout = setTimeout(() => {
      child.kill('SIGTERM')
      finish(() => reject(new Error('模型分析超过 180 秒，请重试')))
    }, timeoutMs)

    child.stdout.on('data', (chunk) => {
      stdout = append(stdout, chunk.toString())
    })
    child.stderr.on('data', (chunk) => {
      stderr = append(stderr, chunk.toString())
    })
    child.once('error', (error) => {
      finish(() => reject(new Error(`无法启动本地 Codex 模型：${error.message}`)))
    })
    child.once('close', (code) => {
      finish(() => {
        if (code === 0) {
          resolve({ stdout, stderr })
          return
        }
        const reason = stderr.trim().split('\n').slice(-4).join(' ') || `退出码 ${code}`
        reject(new Error(`本地 Codex 模型调用失败：${reason}`))
      })
    })
    child.stdin.end(input)
  })

export const createCodexModelGenerator = ({
  command = process.env.RECRUITMENT_CODEX_PATH || 'codex',
  modelName = process.env.RECRUITMENT_CODEX_MODEL || 'gpt-5.6-sol',
  run = runCodex,
} = {}) => {
  if (!modelName.trim()) throw new Error('缺少 RECRUITMENT_CODEX_MODEL')

  return async ({ systemPrompt, userPrompt }) => {
    const temporaryDirectory = await mkdtemp(path.join(os.tmpdir(), 'recruitment-model-'))
    const outputPath = path.join(temporaryDirectory, 'job-card.json')
    try {
      const prompt = `${systemPrompt.trim()}\n\n# 本次岗位输入\n\n${userPrompt.trim()}\n\n严格按照上面的 JSON Schema 输出最终结果。不得访问文件、运行命令或补充 JSON 以外的文字。`
      await run({
        command,
        cwd: temporaryDirectory,
        input: prompt,
        timeoutMs: 180_000,
        args: [
          'exec',
          '--ephemeral',
          '--ignore-rules',
          '--skip-git-repo-check',
          '--sandbox',
          'read-only',
          '--color',
          'never',
          '--model',
          modelName,
          '-c',
          'model_reasoning_effort="high"',
          '--output-schema',
          codexOutputSchemaPath,
          '--output-last-message',
          outputPath,
          '-',
        ],
      })
      const text = (await readFile(outputPath, 'utf8')).trim()
      if (!text) throw new Error('本地 Codex 模型没有返回岗位卡 JSON')
      return { text, modelName }
    } finally {
      await rm(temporaryDirectory, { recursive: true, force: true })
    }
  }
}

const createConfiguredModelGenerator = () => {
  const provider = (process.env.RECRUITMENT_MODEL_PROVIDER || 'codex').trim().toLowerCase()
  if (provider === 'codex') return createCodexModelGenerator()
  if (provider === 'anthropic') {
    return createAnthropicModelGenerator({
      apiKey: process.env.ANTHROPIC_AUTH_TOKEN,
      baseURL: process.env.ANTHROPIC_BASE_URL,
      modelName: process.env.ANTHROPIC_MODEL,
    })
  }
  throw new Error(`不支持的模型提供方：${provider}`)
}

const safeStaticPath = (webDir, requestPath) => {
  const pathname = requestPath === '/' ? '/recruitment-clarification-preview.html' : requestPath
  const decoded = decodeURIComponent(pathname.split('?')[0])
  const relative = decoded.replace(/^\/+/, '')
  const resolved = path.resolve(webDir, relative)
  const root = path.resolve(webDir)
  if (resolved !== root && !resolved.startsWith(`${root}${path.sep}`)) return null
  return resolved
}

const serveStaticFile = async (request, response, webDir) => {
  const filePath = safeStaticPath(webDir, request.url || '/')
  if (!filePath) {
    response.writeHead(403)
    response.end('Forbidden')
    return
  }
  try {
    await access(filePath)
    const info = await stat(filePath)
    if (!info.isFile()) throw new Error('not a file')
  } catch {
    response.writeHead(404, { 'content-type': 'text/plain; charset=utf-8' })
    response.end('Not found')
    return
  }
  const extension = path.extname(filePath).toLowerCase()
  response.writeHead(200, {
    'content-type': contentTypes[extension] || 'application/octet-stream',
    'cache-control': extension === '.html' ? 'no-store' : 'public, max-age=31536000, immutable',
  })
  createReadStream(filePath)
    .on('error', (error) => {
      console.warn('[recruitment-standalone] 静态文件读取失败:', error.message)
      if (!response.headersSent) response.writeHead(500)
      response.end()
    })
    .pipe(response)
}

export const createRecruitmentStandaloneServer = (options = {}) => {
  const webDir = path.resolve(options.webDir || defaultWebDirectory)
  const host = options.host || '127.0.0.1'
  const port = Number.isFinite(options.port)
    ? options.port
    : Number(process.env.RECRUITMENT_PORT || 4181)
  const generateModelText = options.generateModelText || createConfiguredModelGenerator()
  const transcribeRecording = options.transcribeRecording
  const transcriptionModels =
    options.transcriptionModels ||
    [
      {
        modelId: 1,
        name: process.env.RECRUITMENT_TRANSCRIBE_MODEL || 'gpt-4o-mini-transcribe',
        displayName: process.env.RECRUITMENT_TRANSCRIBE_MODEL_NAME || 'OpenAI Mini 语音转写',
        providerName: '本地验收配置',
        pointsPerHour: Number(process.env.RECRUITMENT_TRANSCRIBE_POINTS_PER_HOUR || 0),
      },
    ].map((item) => {
      const available = Boolean(process.env.OPENAI_API_KEY) && item.pointsPerHour > 0
      return {
        ...item,
        available,
        unavailableReason: available
          ? undefined
          : '本地需配置 OPENAI_API_KEY 和 RECRUITMENT_TRANSCRIBE_POINTS_PER_HOUR',
      }
    })

  const server = http.createServer(async (request, response) => {
    if (request.url === '/healthz') {
      writeJSON(response, { code: 0, data: { status: 'ok' }, msg: 'ok' })
      return
    }
    if (request.url === '/api/recruitment/getTranscriptionModels') {
      if (request.method !== 'GET') {
        writeJSON(response, { code: 7, msg: '只支持 GET 请求' })
        return
      }
      writeJSON(response, { code: 0, data: transcriptionModels, msg: '语音转写模型已加载' })
      return
    }
    if (request.url === '/api/recruitment/generateJobCard') {
      if (request.method !== 'POST') {
        writeJSON(response, { code: 7, msg: '只支持 POST 请求' })
        return
      }
      try {
        const generationInput = requireGenerationInput(await readJSONBody(request))
        const userPrompt = recruitmentUserPrompt(generationInput)
        const generated = await generateModelText({
          systemPrompt: generationInput.prompt.content.trim(),
          userPrompt,
        })
        const card = parseJobCardAIResponse({
          rawText: generated.text,
          generationInput,
          modelName: generated.modelName,
        })
        writeJSON(response, { code: 0, data: card, msg: '岗位卡已生成' })
      } catch (error) {
        const message = error instanceof Error ? error.message : '岗位卡生成失败'
        console.warn('[recruitment-standalone] 岗位卡生成失败:', message)
        writeJSON(response, { code: 7, msg: message })
      }
      return
    }
    if (request.url === '/api/recruitment/transcribeRecording') {
      if (request.method !== 'POST') {
        writeJSON(response, { code: 7, msg: '只支持 POST 请求' })
        return
      }
      try {
        const { file, modelId } = await readTranscriptionForm(request)
        const selected = transcriptionModels.find((item) => item.modelId === modelId)
        if (!selected?.available)
          throw new Error(selected?.unavailableReason || '所选语音转写模型不可用')
        const handler = transcribeRecording || createOpenAIRecordingTranscriber()
        const result = await handler(file, modelId)
        writeJSON(response, { code: 0, data: result, msg: '录音已转为文字' })
      } catch (error) {
        const message = error instanceof Error ? error.message : '录音转写失败'
        console.warn('[recruitment-standalone] 录音转写失败:', message)
        writeJSON(response, { code: 7, msg: message })
      }
      return
    }
    await serveStaticFile(request, response, webDir)
  })

  return {
    listen: () =>
      new Promise((resolve, reject) => {
        server.once('error', reject)
        server.listen(port, host, () => {
          server.off('error', reject)
          const address = server.address()
          const boundPort = typeof address === 'object' && address ? address.port : port
          resolve(`http://${host}:${boundPort}`)
        })
      }),
    close: () =>
      new Promise((resolve, reject) => {
        if (!server.listening) {
          resolve()
          return
        }
        server.close((error) => (error ? reject(error) : resolve()))
      }),
  }
}

const isMain =
  process.argv[1] && import.meta.url === pathToFileURL(path.resolve(process.argv[1])).href
if (isMain) {
  const app = createRecruitmentStandaloneServer()
  app
    .listen()
    .then((address) => {
      console.log(`招聘岗位定义工作台已启动：${address}/recruitment-clarification-preview.html`)
    })
    .catch((error) => {
      console.error('招聘岗位定义工作台启动失败：', error instanceof Error ? error.message : error)
      process.exitCode = 1
    })
}
