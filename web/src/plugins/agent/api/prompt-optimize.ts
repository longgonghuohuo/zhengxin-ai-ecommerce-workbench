import service from '@/lib/axios'
import { getErrorMessage, parseFailedResponse } from '@/lib/http-error'
import type {
  OptimizePromptRequest,
  OptimizePromptResponse,
  IteratePromptRequest,
  CompareTestRequest,
  CompareTestResponse,
  PromptOptimizeTemplate,
  OptimizeTemplateListResponse,
  OptimizeTemplateSearch,
  CreateOptimizeTemplateRequest,
  UpdateOptimizeTemplateRequest,
  PromptOptimizeFavorite,
  CreateOptimizeFavoriteRequest,
} from '../types'

// ===== 流式优化 / 迭代（SSE over fetch POST）=====

const getApiBase = () => import.meta.env.VITE_BASE_API || '/api'

const getAuthHeaders = async (): Promise<Record<string, string>> => {
  const headers: Record<string, string> = {}
  try {
    const { useAuthStore } = await import('@/store/auth.store')
    const s = useAuthStore.getState()
    if (s.token) headers['x-token'] = s.token
    if (s.user?.ID) headers['x-user-id'] = String(s.user.ID)
  } catch (error) {
    console.warn('读取提示词优化鉴权信息失败:', error)
  }
  if (!headers['x-token']) {
    const t =
      localStorage.getItem(import.meta.env.VITE_AUTH_STORAGE_KEY || 'nuwa_auth_token') ||
      localStorage.getItem('nuwa_auth_token')
    if (t) headers['x-token'] = t
  }
  return headers
}

export interface StreamCallbacks {
  onDelta: (delta: string) => void
  onDone: (full: string) => void
  onError: (msg: string) => void
}

// 通用 SSE-over-POST：逐帧解析 event/data，回调 onEvent(event, parsedData)
const streamRaw = (
  path: string,
  payload: unknown,
  onEvent: (event: string, data: Record<string, unknown>) => void,
  onError: (msg: string) => void
): { close: () => void } => {
  const controller = new AbortController()
  ;(async () => {
    try {
      const headers = await getAuthHeaders()
      const resp = await fetch(`${getApiBase()}${path}`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', Accept: 'text/event-stream', ...headers },
        body: JSON.stringify(payload),
        signal: controller.signal,
      })
      if (!resp.ok) {
        onError(getErrorMessage(await parseFailedResponse(resp)))
        return
      }
      if (!resp.body) {
        onError('响应内容为空')
        return
      }
      const reader = resp.body.getReader()
      const decoder = new TextDecoder()
      let buffer = ''
      for (;;) {
        const { done, value } = await reader.read()
        if (done) break
        buffer += decoder.decode(value, { stream: true })
        let idx
        while ((idx = buffer.indexOf('\n\n')) >= 0) {
          const block = buffer.slice(0, idx)
          buffer = buffer.slice(idx + 2)
          let event = '',
            data = ''
          for (let line of block.split('\n')) {
            line = line.trim()
            if (line.startsWith('event:')) event = line.slice(6).trim()
            else if (line.startsWith('data:')) data += line.slice(5).trim()
          }
          if (!data) continue
          let parsed: Record<string, unknown> = {}
          try {
            parsed = JSON.parse(data)
          } catch (error) {
            console.warn('解析提示词优化 SSE 数据失败:', error)
          }
          onEvent(event, parsed)
        }
      }
    } catch (e) {
      if ((e as Error).name !== 'AbortError') onError((e as Error).message)
    }
  })()
  return { close: () => controller.abort() }
}

const singleResultStream = (path: string, payload: unknown, cb: StreamCallbacks) =>
  streamRaw(
    path,
    payload,
    (event, d) => {
      if (event === 'delta') cb.onDelta(String(d.delta ?? ''))
      else if (event === 'done') cb.onDone(String(d.optimizedPrompt ?? ''))
      else if (event === 'error') cb.onError(String(d.error ?? '生成失败'))
    },
    cb.onError
  )

export const optimizePromptStream = (req: OptimizePromptRequest, cb: StreamCallbacks) =>
  singleResultStream('/agent/promptOptimize/optimizeStream', req, cb)

export const iteratePromptStream = (req: IteratePromptRequest, cb: StreamCallbacks) =>
  singleResultStream('/agent/promptOptimize/iterateStream', req, cb)

export type CompareSide = 'original' | 'optimized'
export interface CompareStreamCallbacks {
  onDelta: (side: CompareSide, delta: string) => void
  onSideDone: (side: CompareSide, output: string) => void
  onDone: () => void
  onError: (msg: string) => void
}

export const compareTestStream = (req: CompareTestRequest, cb: CompareStreamCallbacks) =>
  streamRaw(
    '/agent/promptOptimize/compareTestStream',
    req,
    (event, d) => {
      if (event === 'delta') cb.onDelta(d.side as CompareSide, String(d.delta ?? ''))
      else if (event === 'sideDone') cb.onSideDone(d.side as CompareSide, String(d.output ?? ''))
      else if (event === 'done') cb.onDone()
      else if (event === 'error') cb.onError(String(d.error ?? '测试失败'))
    },
    cb.onError
  )

export const optimizePrompt = async (
  data: OptimizePromptRequest
): Promise<OptimizePromptResponse> => {
  return service.post('/agent/promptOptimize/optimize', data)
}

export const iteratePrompt = async (
  data: IteratePromptRequest
): Promise<OptimizePromptResponse> => {
  return service.post('/agent/promptOptimize/iterate', data)
}

export const compareTestPrompt = async (
  data: CompareTestRequest
): Promise<CompareTestResponse> => {
  return service.post('/agent/promptOptimize/compareTest', data)
}

export const getOptimizeTemplateList = async (
  params: OptimizeTemplateSearch
): Promise<OptimizeTemplateListResponse> => {
  return service.get('/agent/promptOptimize/templateList', { params })
}

export const getEnabledOptimizeTemplates = async (): Promise<PromptOptimizeTemplate[]> => {
  return service.get('/agent/promptOptimize/enabledTemplates')
}

export const createOptimizeTemplate = async (
  data: CreateOptimizeTemplateRequest
): Promise<PromptOptimizeTemplate> => {
  return service.post('/agent/promptOptimize/createTemplate', data)
}

export const updateOptimizeTemplate = async (
  data: UpdateOptimizeTemplateRequest
): Promise<void> => {
  await service.put('/agent/promptOptimize/updateTemplate', data)
}

export const deleteOptimizeTemplate = async (id: number): Promise<void> => {
  await service.delete('/agent/promptOptimize/deleteTemplate', { params: { id } })
}

export const createOptimizeFavorite = async (
  data: CreateOptimizeFavoriteRequest
): Promise<PromptOptimizeFavorite> => {
  return service.post('/agent/promptOptimize/createFavorite', data)
}

export const getOptimizeFavoriteList = async (): Promise<PromptOptimizeFavorite[]> => {
  return service.get('/agent/promptOptimize/favoriteList')
}

export const deleteOptimizeFavorite = async (id: number): Promise<void> => {
  await service.delete('/agent/promptOptimize/deleteFavorite', { params: { id } })
}
