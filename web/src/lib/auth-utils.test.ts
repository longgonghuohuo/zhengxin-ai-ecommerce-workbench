import { afterEach, describe, expect, it, vi } from 'vitest'
import { handleAuthRedirect } from './auth-utils'

describe('独立免登录构建的认证失败处理', () => {
  afterEach(() => {
    vi.unstubAllEnvs()
  })

  it('清理本地认证但不跳往登录页', () => {
    vi.stubEnv('VITE_STANDALONE_NO_LOGIN', 'true')
    localStorage.setItem('nuwa_token', 'expired')
    const received: string[] = []
    const listener: EventListener = (event) => {
      received.push((event as CustomEvent<{ reason: string }>).detail.reason)
    }
    window.addEventListener('nuwa:standalone-auth-failed', listener, { once: true })

    handleAuthRedirect('测试身份过期', '/nuwa-recruitment/')

    expect(localStorage.getItem('nuwa_token')).toBeNull()
    expect(received).toEqual(['测试身份过期'])
    expect(window.location.pathname).not.toBe('/login')
  })
})
