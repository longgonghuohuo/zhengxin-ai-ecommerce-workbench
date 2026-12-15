import { describe, expect, it } from 'vitest'
import { ApiBusinessError } from '@/lib/http-error'
import { getLoginErrorMessage } from './auth.store'

describe('getLoginErrorMessage', () => {
  it('preserves backend business errors converted by the axios interceptor', () => {
    expect(
      getLoginErrorMessage(new ApiBusinessError('验证码错误', 7, undefined, { code: 7 }))
    ).toBe('验证码错误')
  })

  it('distinguishes an HTTP 5xx response from a connection failure', () => {
    expect(
      getLoginErrorMessage({ isAxiosError: true, response: { status: 503 } } as never)
    ).toBe('服务暂时不可用，请稍后重试')
  })

  it('only reports an unreachable backend when Axios received no response', () => {
    expect(getLoginErrorMessage({ isAxiosError: true } as never)).toBe(
      '无法连接到后端服务，请检查服务器是否正常运行'
    )
  })

  it.each([
    [401, '用户名或密码错误'],
    [403, '账户被禁用或权限不足'],
  ])('maps HTTP %i to the correct login guidance', (status, expected) => {
    expect(getLoginErrorMessage({ isAxiosError: true, response: { status } } as never)).toBe(
      expected
    )
  })
})
