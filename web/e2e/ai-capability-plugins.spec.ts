import { expect, test, type APIRequestContext, type Page } from '@playwright/test'

const webURL = process.env.NUWA_WEB_URL ?? 'http://127.0.0.1:3000'
const apiURL = process.env.NUWA_API_URL ?? 'http://127.0.0.1:8888'
const adminPassword = process.env.NUWA_ADMIN_PASSWORD
const modelBaseURL = 'https://api.muskloveai.com/v1'

let token = ''

test.skip(!adminPassword, 'Set NUWA_ADMIN_PASSWORD to run authenticated Nuwa E2E tests')

async function apiData<T>(
  request: APIRequestContext,
  path: string,
  options: Parameters<APIRequestContext['fetch']>[1] = {}
): Promise<T> {
  const response = await request.fetch(`${apiURL}${path}`, {
    ...options,
    headers: {
      ...(options.headers ?? {}),
      'x-token': token,
    },
  })
  expect(response.ok(), `${options.method ?? 'GET'} ${path}`).toBeTruthy()
  const body = (await response.json()) as {
    code: number
    data: T
    msg?: string
  }
  expect(body.code, body.msg ?? `${path} returned an application error`).toBe(0)
  return body.data
}

// Read only the credential flag. NUWA_ZHENGXIN_API_KEY belongs on the server.
async function getMuskLoveProvider(request: APIRequestContext) {
  const { list } = await apiData<{ list: Array<Record<string, unknown>> }>(
    request,
    '/MM/provider/list?page=1&pageSize=100'
  )
  const provider = list.find((item) => item.type === 'muskloveai' && item.isSystem === true)
  if (!provider) throw new Error('Missing MuskLove AI system provider')
  expect('apiKey' in provider || 'apiSecret' in provider).toBe(false)
  expect(provider.name).toBe('MuskLove AI')
  expect(provider.baseUrl).toBe(modelBaseURL)
  expect(typeof provider.hasApiKey).toBe('boolean')
  if (process.env.NUWA_ZHENGXIN_API_KEY?.trim()) {
    expect(provider.hasApiKey).toBe(true)
  }
  return provider
}

type ModelDefaults = Partial<Record<'llm' | 'fast' | 'vision' | 'embedding', {
  model?: { providerType: string; baseUrl: string; displayName: string }
}>>

async function injectAdminAuth(page: Page) {
  await page.addInitScript((value: string) => {
    localStorage.setItem('nuwa_auth_token', value)
    localStorage.setItem('sidebar_state', 'true')
    localStorage.setItem(
      'nuwa-auth-storage',
      JSON.stringify({
        state: {
          user: {
            ID: 1,
            id: 1,
            userName: 'admin',
            username: 'admin',
            nickName: '管理员',
            nickname: '管理员',
            authorityId: 888,
          },
          token: value,
          isAuthenticated: true,
        },
        version: 0,
      })
    )
    document.cookie = `x-token=${encodeURIComponent(value)}; path=/; SameSite=Lax`
  }, token)
  await page.context().addCookies([{ name: 'x-token', value: token, url: webURL }])
}

test.beforeAll(async ({ request }) => {
  const response = await request.post(`${apiURL}/base/login`, {
    data: {
      username: 'admin',
      password: adminPassword,
      captcha: '',
      // The base login validator requires a non-empty ID even while the
      // local anti-bruteforce threshold has not enabled captcha verification.
      captchaId: 'playwright-e2e',
    },
  })
  expect(response.ok()).toBeTruthy()
  const body = (await response.json()) as {
    code: number
    data?: { token?: string }
    msg?: string
  }
  expect(body.code, body.msg ?? 'admin login failed').toBe(0)
  expect(body.data?.token).toBeTruthy()
  token = body.data!.token!
})

test.beforeEach(async ({ page }) => {
  await injectAdminAuth(page)
})

test('admin opens MuskLove AI settings, knowledge base and Agent center', async ({ page, request }) => {
  const forbiddenResponses: string[] = []
  page.on('response', (response) => {
    if (
      response.url().includes('/api/') &&
      [401, 403, 500].includes(response.status())
    ) {
      forbiddenResponses.push(`${response.status()} ${response.url()}`)
    }
  })

  const provider = await getMuskLoveProvider(request)
  await page.goto('/modelManager/model')
  await expect(page).not.toHaveURL(/\/login|\/init/)
  await expect(page.getByRole('heading', { name: 'MuskLove AI', exact: true })).toBeVisible()
  await expect(page.getByText(`预览: ${modelBaseURL}/chat/completions`, { exact: true })).toBeVisible()
  const keyPlaceholder = provider.hasApiKey ? '已配置密钥，出于安全原因不回显' : '未配置 API 密钥'
  await expect(page.getByPlaceholder(keyPlaceholder)).toHaveValue('')
  await page.getByRole('button', { name: '默认配置' }).click()
  await expect(page.getByRole('heading', { name: '默认模型配置' })).toBeVisible()
  if (provider.hasApiKey) {
    await expect(page.getByText('GPT-5.4 Mini', { exact: true })).toBeVisible()
    await expect(page.getByText('GPT-4o Mini', { exact: true })).toBeVisible()
    await expect(page.getByText('GPT-4o Vision', { exact: true })).toBeVisible()
  } else {
    await expect(page.getByText('选择默认 LLM 模型', { exact: true })).toBeVisible()
    await expect(page.getByText('选择快速模型', { exact: true })).toBeVisible()
  }

  await page.goto('/knowledge/kb/list')
  await expect(page.getByRole('heading', { name: '文档知识库' })).toBeVisible()

  await page.goto('/agent/list')
  await expect(page.getByRole('heading', { name: 'Agent 中心' })).toBeVisible()

  expect(forbiddenResponses).toEqual([])
})

test('MuskLove AI keeps credentials private and seeds defaults only with a key', async ({ request }) => {
  const provider = await getMuskLoveProvider(request)
  const defaults = await apiData<ModelDefaults>(request, '/MM/default/list')
  expect(provider.status).toBe(provider.hasApiKey)
  const models = {
    llm: 'GPT-5.4 Mini',
    fast: 'GPT-4o Mini',
    vision: 'GPT-4o Vision',
    embedding: 'Text Embedding 3 Small',
  }
  for (const key of Object.keys(models) as Array<keyof typeof models>) {
    if (provider.hasApiKey) {
      expect(defaults[key]?.model).toMatchObject({
        providerType: 'muskloveai',
        baseUrl: modelBaseURL,
        displayName: models[key],
      })
    } else {
      expect(defaults[key]).toBeUndefined()
    }
  }
})

test('default Agent reaches MuskLove AI through the application chat stream', async ({ request }) => {
  // A real model request may incur charges. The other checks never invoke a model.
  test.skip(process.env.NUWA_E2E_LIVE_CHAT !== '1', 'Set NUWA_E2E_LIVE_CHAT=1 for paid chat')
  const provider = await getMuskLoveProvider(request)
  expect(provider.hasApiKey).toBe(true)
  const defaults = await apiData<ModelDefaults>(request, '/MM/default/list')
  expect(defaults.llm?.model?.providerType).toBe('muskloveai')
  const defaultAgent = await apiData<{ uuid: string }>(
    request,
    '/agent/getDefaultAgent'
  )
  expect(defaultAgent.uuid).toBeTruthy()

  const session = await apiData<{ sessionID: string }>(
    request,
    '/agent/session/createAgentSession',
    {
      method: 'POST',
      data: { agentUUID: defaultAgent.uuid },
    }
  )
  expect(session.sessionID).toBeTruthy()

  try {
    const response = await request.post(`${apiURL}/agent/chat`, {
      headers: {
        Accept: 'text/event-stream',
        'x-token': token,
      },
      data: {
        sessionID: session.sessionID,
        agentUUID: defaultAgent.uuid,
        content: [{ type: 'text', text: '只回复：MuskLove AI 链路正常' }],
        reasoningMode: 'off',
        webSearch: false,
        sandbox: false,
        browser: false,
      },
      timeout: 75_000,
    })
    expect(response.ok()).toBeTruthy()
    const stream = await response.text()
    expect(stream).not.toContain('event: error')
    const answer = stream
      .split('\n')
      .filter((line) => line.startsWith('data: {'))
      .map((line) => {
        const payload = JSON.parse(line.slice(6)) as { output?: string }
        return payload.output ?? ''
      })
      .join('')
    expect(answer).toContain('MuskLove AI 链路正常')
  } finally {
    await apiData<unknown>(request, '/agent/session/deleteAgentSession', {
      method: 'DELETE',
      data: { sessionID: session.sessionID },
    })
  }
})
