import { describe, expect, it } from 'vitest'

import { sanitizeInternalRedirect } from './redirect'

describe('sanitizeInternalRedirect', () => {
  it('accepts an internal path and rejects an absolute external URL', () => {
    expect(sanitizeInternalRedirect('/agent/list?tab=mine#recent')).toBe(
      '/agent/list?tab=mine#recent'
    )
    expect(sanitizeInternalRedirect('https://evil.example/phishing')).toBeNull()
  })

  it.each([
    ['protocol-relative URL', '//evil.example/phishing'],
    ['backslash authority bypass', '/\\evil.example/phishing'],
    ['script scheme', 'javascript:alert(1)'],
    ['relative path', 'dashboard'],
    ['leading whitespace', ' /dashboard'],
    ['control character', '/dashboard\nhttps://evil.example'],
    ['empty value', ''],
  ])('rejects %s', (_name, candidate) => {
    expect(sanitizeInternalRedirect(candidate)).toBeNull()
  })

  it('rejects missing values', () => {
    expect(sanitizeInternalRedirect(null)).toBeNull()
    expect(sanitizeInternalRedirect(undefined)).toBeNull()
  })
})
