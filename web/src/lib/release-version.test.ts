import { describe, expect, it, vi } from 'vitest'

import { checkForReleaseUpdate } from './release-version'

const BUILD_SHA = '1111111111111111111111111111111111111111'
const ACTIVE_SHA = '2222222222222222222222222222222222222222'

const createStorage = () => {
  const values = new Map<string, string>()
  return {
    getItem: vi.fn((key: string) => values.get(key) ?? null),
    setItem: vi.fn((key: string, value: string) => values.set(key, value)),
    removeItem: vi.fn((key: string) => values.delete(key)),
  }
}

describe('checkForReleaseUpdate', () => {
  it('does not request a marker outside a SHA-bound production build', async () => {
    const fetchImpl = vi.fn()

    await expect(
      checkForReleaseUpdate({
        buildSha: 'development',
        fetchImpl,
        reload: vi.fn(),
        storage: createStorage(),
      })
    ).resolves.toBe(false)

    expect(fetchImpl).not.toHaveBeenCalled()
  })

  it('reloads once when the active release differs from the loaded bundle', async () => {
    const fetchImpl = vi.fn().mockResolvedValue({
      ok: true,
      text: async () => `${ACTIVE_SHA}\n`,
    })
    const reload = vi.fn()
    const storage = createStorage()

    await expect(
      checkForReleaseUpdate({ buildSha: BUILD_SHA, fetchImpl, reload, storage, now: () => 123 })
    ).resolves.toBe(true)

    expect(fetchImpl).toHaveBeenCalledWith('/release-sha.txt?t=123', {
      cache: 'no-store',
      credentials: 'same-origin',
    })
    expect(storage.setItem).toHaveBeenCalledWith('nuwa:release-reload-target', ACTIVE_SHA)
    expect(reload).toHaveBeenCalledOnce()

    await expect(
      checkForReleaseUpdate({ buildSha: BUILD_SHA, fetchImpl, reload, storage, now: () => 124 })
    ).resolves.toBe(false)
    expect(reload).toHaveBeenCalledOnce()
  })

  it('does not reload when the active release matches the loaded bundle', async () => {
    const fetchImpl = vi.fn().mockResolvedValue({ ok: true, text: async () => BUILD_SHA })
    const reload = vi.fn()
    const storage = createStorage()

    await expect(
      checkForReleaseUpdate({ buildSha: BUILD_SHA, fetchImpl, reload, storage, now: () => 123 })
    ).resolves.toBe(false)

    expect(storage.removeItem).toHaveBeenCalledWith('nuwa:release-reload-target')
    expect(reload).not.toHaveBeenCalled()
  })

  it('keeps the current page when the release marker cannot be read', async () => {
    const fetchImpl = vi.fn().mockResolvedValue({ ok: false, status: 503 })
    const reload = vi.fn()
    const warn = vi.fn()

    await expect(
      checkForReleaseUpdate({
        buildSha: BUILD_SHA,
        fetchImpl,
        reload,
        storage: createStorage(),
        now: () => 123,
        warn,
      })
    ).resolves.toBe(false)

    expect(reload).not.toHaveBeenCalled()
    expect(warn).toHaveBeenCalledOnce()
  })
})
