import { describe, expect, it } from 'vitest'
import {
  ApiBusinessError,
  TEAM_BALANCE_ERROR_MESSAGE,
  getErrorMessage,
  parseFailedResponse,
  toApiBusinessError,
} from './http-error'

describe('HTTP 错误提示', () => {
  it.each([
    new Response(JSON.stringify({ code: 7, msg: '组织积分已用完，请充值后再使用 AI 功能' }), {
      status: 402,
      headers: { 'Content-Type': 'application/json' },
    }),
    new Response(JSON.stringify({ error: '组织积分已用完，请充值后再使用 AI 功能' }), {
      status: 402,
      headers: { 'Content-Type': 'application/json' },
    }),
    new Response(null, { status: 402 }),
  ])('将所有 402 响应统一为团队余额提示', async (response) => {
    const error = await parseFailedResponse(response)

    expect(error.status).toBe(402)
    expect(error.message).toBe(TEAM_BALANCE_ERROR_MESSAGE)
    expect(getErrorMessage(error)).toBe(TEAM_BALANCE_ERROR_MESSAGE)
  })

  it('保留非余额错误的后端消息', async () => {
    const response = new Response(JSON.stringify({ msg: '模型服务暂时不可用' }), {
      status: 503,
      headers: { 'Content-Type': 'application/json' },
    })

    await expect(parseFailedResponse(response)).resolves.toMatchObject({
      status: 503,
      message: '模型服务暂时不可用',
    })
  })

  it('不把 Nginx 502 HTML 原文显示给用户', async () => {
    const html = '<html><head><title>502 Bad Gateway</title></head><body>nginx</body></html>'
    const response = new Response(html, {
      status: 502,
      headers: { 'Content-Type': 'text/html' },
    })

    await expect(parseFailedResponse(response)).resolves.toMatchObject({
      status: 502,
      message: '服务暂时不可用，可能正在启动或发布，请稍后重试。',
    })
    expect(getErrorMessage({ response: { status: 502, data: html } })).toBe(
      '服务暂时不可用，可能正在启动或发布，请稍后重试。'
    )
  })

  it('识别 Axios 402 错误与余额错误文案', () => {
    expect(getErrorMessage({ response: { status: 402, data: {} } })).toBe(
      TEAM_BALANCE_ERROR_MESSAGE
    )
    expect(getErrorMessage(new Error('组织积分不足'))).toBe(TEAM_BALANCE_ERROR_MESSAGE)
  })

  it('将结构化业务失败转换成可读 Error 并保留业务字段', () => {
    const data = { knowledgeBaseID: 2 }
    const error = toApiBusinessError({ code: 7, msg: '无权限访问知识库', data })

    expect(error).toBeInstanceOf(Error)
    expect(error).toBeInstanceOf(ApiBusinessError)
    expect(error.message).toBe('无权限访问知识库')
    expect(error.code).toBe(7)
    expect(error.data).toEqual(data)
    expect(String(error)).not.toContain('[object Object]')
  })
})
