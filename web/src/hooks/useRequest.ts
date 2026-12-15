import { useState, useCallback, useRef } from 'react'

export interface UseRequestOptions<T, P extends any[]> {
  manual?: boolean
  onSuccess?: (data: T, params: P) => void
  onError?: (error: Error, params: P) => void
}

export interface UseRequestResult<T, P extends any[]> {
  data?: T
  loading: boolean
  error?: Error
  run: (...params: P) => Promise<T>
  runAsync: (...params: P) => Promise<T>
  cancel: () => void
}

export function useRequest<T, P extends any[]>(
  service: (...params: P) => Promise<T>,
  options: UseRequestOptions<T, P> = {}
): UseRequestResult<T, P> {
  const { manual = false, onSuccess, onError } = options

  const [data, setData] = useState<T>()
  const [loading, setLoading] = useState(!manual)
  const [error, setError] = useState<Error>()

  const cancelRef = useRef<boolean>(false)

  const runAsync = useCallback(
    async (...params: P): Promise<T> => {
      setLoading(true)
      setError(undefined)
      cancelRef.current = false

      try {
        const result = await service(...params)

        if (!cancelRef.current) {
          setData(result)
          onSuccess?.(result, params)
        }

        return result
      } catch (err) {
        const error = err instanceof Error ? err : new Error(String(err))

        if (!cancelRef.current) {
          setError(error)
          onError?.(error, params)
        }

        throw error
      } finally {
        if (!cancelRef.current) {
          setLoading(false)
        }
      }
    },
    [service, onSuccess, onError]
  )

  const run = useCallback(
    async (...params: P): Promise<T> => {
      try {
        return await runAsync(...params)
      } catch (error) {
        // run 方法不抛出错误，错误通过 error 状态暴露
        throw error
      }
    },
    [runAsync]
  )

  const cancel = useCallback(() => {
    cancelRef.current = true
    setLoading(false)
  }, [])

  return {
    data,
    loading,
    error,
    run,
    runAsync,
    cancel,
  }
}
