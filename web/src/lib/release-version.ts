const RELEASE_SHA_PATTERN = /^[0-9a-f]{40}$/
const RELEASE_RELOAD_TARGET_KEY = 'nuwa:release-reload-target'

type ReleaseResponse = Pick<Response, 'ok' | 'status' | 'text'>
type ReleaseFetch = (input: string, init?: RequestInit) => Promise<ReleaseResponse>
type ReleaseStorage = Pick<Storage, 'getItem' | 'setItem' | 'removeItem'>

interface CheckForReleaseUpdateOptions {
  buildSha: string
  fetchImpl?: ReleaseFetch
  reload?: () => void
  storage?: ReleaseStorage
  now?: () => number
  warn?: (...data: unknown[]) => void
}

interface StartReleaseVersionMonitorOptions
  extends Omit<CheckForReleaseUpdateOptions, 'buildSha'> {
  buildSha?: string
  windowTarget?: Pick<Window, 'addEventListener' | 'removeEventListener'>
  documentTarget?: Pick<Document, 'addEventListener' | 'removeEventListener' | 'visibilityState'>
}

const resolveEmbeddedBuildSha = () =>
  typeof __NUWA_BUILD_SHA__ === 'string' ? __NUWA_BUILD_SHA__.trim().toLowerCase() : ''

const normalizeReleaseSha = (value: string) => value.trim().toLowerCase()

export const checkForReleaseUpdate = async ({
  buildSha,
  fetchImpl = window.fetch.bind(window),
  reload = () => window.location.reload(),
  storage = window.sessionStorage,
  now = Date.now,
  warn = console.warn,
}: CheckForReleaseUpdateOptions): Promise<boolean> => {
  const normalizedBuildSha = normalizeReleaseSha(buildSha)
  if (!RELEASE_SHA_PATTERN.test(normalizedBuildSha)) return false

  try {
    const response = await fetchImpl(`/release-sha.txt?t=${now()}`, {
      cache: 'no-store',
      credentials: 'same-origin',
    })
    if (!response.ok) {
      throw new Error(`release marker request failed with status ${response.status}`)
    }

    const activeSha = normalizeReleaseSha(await response.text())
    if (!RELEASE_SHA_PATTERN.test(activeSha)) {
      throw new Error('release marker did not contain a valid Git SHA')
    }
    if (activeSha === normalizedBuildSha) {
      storage.removeItem(RELEASE_RELOAD_TARGET_KEY)
      return false
    }
    if (storage.getItem(RELEASE_RELOAD_TARGET_KEY) === activeSha) return false

    storage.setItem(RELEASE_RELOAD_TARGET_KEY, activeSha)
    console.info('[bootstrap] 检测到新版本，自动刷新页面:', {
      loaded: normalizedBuildSha,
      active: activeSha,
    })
    reload()
    return true
  } catch (error) {
    warn('[bootstrap] 检查前端版本失败，保留当前页面:', error)
    return false
  }
}

export const startReleaseVersionMonitor = ({
  buildSha = resolveEmbeddedBuildSha(),
  windowTarget = window,
  documentTarget = document,
  ...checkOptions
}: StartReleaseVersionMonitorOptions = {}) => {
  if (!RELEASE_SHA_PATTERN.test(normalizeReleaseSha(buildSha))) return () => {}

  let checking = false
  const check = async () => {
    if (checking) return
    checking = true
    try {
      await checkForReleaseUpdate({ buildSha, ...checkOptions })
    } finally {
      checking = false
    }
  }
  const handleFocus = () => void check()
  const handleVisibilityChange = () => {
    if (documentTarget.visibilityState === 'visible') void check()
  }

  windowTarget.addEventListener('focus', handleFocus)
  documentTarget.addEventListener('visibilitychange', handleVisibilityChange)
  void check()

  return () => {
    windowTarget.removeEventListener('focus', handleFocus)
    documentTarget.removeEventListener('visibilitychange', handleVisibilityChange)
  }
}
