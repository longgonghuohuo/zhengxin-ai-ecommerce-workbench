import { useCallback, useEffect, useRef, useState } from 'react'

/** 现场录音上限：90 分钟（产品拍板），到点自动停止 */
export const MAX_RECORDING_SEC = 5400

/**
 * mime 优先级：mp4(AAC，火山 ASR 默认按 mp4 抽音轨) → webm/opus → webm。
 * Safari 只支持 mp4，Chrome 默认 webm。
 */
const MIME_CANDIDATES = ['audio/mp4', 'audio/webm;codecs=opus', 'audio/webm']

const pickMimeType = (): string | undefined => {
  if (typeof MediaRecorder === 'undefined') return undefined
  return MIME_CANDIDATES.find((m) => MediaRecorder.isTypeSupported(m))
}

const extForMime = (mime: string) => (mime.includes('mp4') ? '.m4a' : '.webm')

const pad = (n: number) => String(n).padStart(2, '0')

const recordingFileName = (ext: string) => {
  const d = new Date()
  return `meeting-recording-${d.getFullYear()}${pad(d.getMonth() + 1)}${pad(d.getDate())}-${pad(d.getHours())}${pad(d.getMinutes())}${pad(d.getSeconds())}${ext}`
}

export interface RecordingResult {
  file: File
  durationSec: number
}

export type RecorderStatus = 'idle' | 'recording' | 'stopped'

interface UseAudioRecorderOptions {
  /** 录音时长上限（秒），默认 5400（90 分钟） */
  maxDurationSec?: number
  /** 到达上限自动停止时回调一次（组件用于 toast 说明） */
  onLimitReached?: () => void
}

/**
 * MediaRecorder 封装：开始/停止/计时/到点自动停止，产出 File + 时长。
 * - `starting`：授权弹窗 pending 期间为 true（UI 据此给「等待授权」反馈）
 * - getUserMedia 被拒绝时给出明确错误文案（error state）
 * - 组件卸载 / cancel 时，pending 中的 start 会作废并立刻释放已到手的 stream，
 *   不会留下「页面已离开但麦克风常亮」的热麦克风
 */
export function useAudioRecorder(options?: UseAudioRecorderOptions) {
  const maxDurationSec = options?.maxDurationSec ?? MAX_RECORDING_SEC

  const [status, setStatus] = useState<RecorderStatus>('idle')
  const [starting, setStarting] = useState(false)
  const [elapsedSec, setElapsedSec] = useState(0)
  const [error, setError] = useState<string | null>(null)
  const [result, setResult] = useState<RecordingResult | null>(null)

  const recorderRef = useRef<MediaRecorder | null>(null)
  const streamRef = useRef<MediaStream | null>(null)
  const chunksRef = useRef<Blob[]>([])
  const timerRef = useRef<ReturnType<typeof setInterval> | null>(null)
  const startedAtRef = useRef(0)
  const startingRef = useRef(false)
  const cancelledRef = useRef(false)
  const disposedRef = useRef(false)
  const onLimitReachedRef = useRef(options?.onLimitReached)
  onLimitReachedRef.current = options?.onLimitReached

  const clearTimer = () => {
    if (timerRef.current) {
      clearInterval(timerRef.current)
      timerRef.current = null
    }
  }

  const releaseStream = () => {
    streamRef.current?.getTracks().forEach((track) => track.stop())
    streamRef.current = null
  }

  const finishStarting = () => {
    startingRef.current = false
    setStarting(false)
  }

  const stop = useCallback(() => {
    const recorder = recorderRef.current
    if (!recorder || recorder.state === 'inactive') return
    try {
      recorder.stop()
    } catch (e) {
      console.warn('[meeting-assistant] 停止录音失败:', e)
    }
  }, [])

  const start = useCallback(async () => {
    if (startingRef.current) return
    if (recorderRef.current && recorderRef.current.state !== 'inactive') return
    startingRef.current = true
    cancelledRef.current = false
    setStarting(true)
    setError(null)
    setResult(null)
    setElapsedSec(0)

    if (typeof MediaRecorder === 'undefined' || !navigator.mediaDevices?.getUserMedia) {
      finishStarting()
      setError('当前浏览器不支持录音，请改用「上传文件」提交录音文件')
      return
    }

    let stream: MediaStream
    try {
      stream = await navigator.mediaDevices.getUserMedia({ audio: true })
    } catch (e) {
      finishStarting()
      if (disposedRef.current) return
      const name = (e as DOMException)?.name
      console.warn('[meeting-assistant] 获取麦克风失败:', e)
      if (name === 'NotAllowedError' || name === 'PermissionDeniedError') {
        setError('麦克风权限被拒绝，请在浏览器地址栏允许使用麦克风后重试')
      } else if (name === 'NotFoundError' || name === 'DevicesNotFoundError') {
        setError('未检测到麦克风设备，请检查麦克风是否已连接')
      } else {
        setError('无法启动录音，请检查麦克风设置后重试')
      }
      return
    }

    // 授权弹窗 pending 期间组件已卸载或用户已取消：立刻放掉刚到手的麦克风，不留热 stream
    if (disposedRef.current || cancelledRef.current) {
      stream.getTracks().forEach((track) => track.stop())
      cancelledRef.current = false
      finishStarting()
      return
    }

    const mimeType = pickMimeType()
    let recorder: MediaRecorder
    try {
      recorder = mimeType ? new MediaRecorder(stream, { mimeType }) : new MediaRecorder(stream)
    } catch (e) {
      finishStarting()
      console.warn('[meeting-assistant] 创建 MediaRecorder 失败:', e)
      stream.getTracks().forEach((track) => track.stop())
      setError('无法启动录音，请改用「上传文件」提交录音文件')
      return
    }

    streamRef.current = stream
    recorderRef.current = recorder
    chunksRef.current = []
    startedAtRef.current = Date.now()

    recorder.ondataavailable = (event) => {
      if (event.data.size > 0) chunksRef.current.push(event.data)
    }
    recorder.onerror = (event) => {
      console.warn('[meeting-assistant] 录音出错:', event)
    }
    recorder.onstop = () => {
      clearTimer()
      releaseStream()
      // 主动取消：丢弃已录内容，直接回到待录制状态
      if (cancelledRef.current) {
        cancelledRef.current = false
        chunksRef.current = []
        setResult(null)
        setElapsedSec(0)
        setStatus('idle')
        return
      }
      const durationSec = Math.min(
        Math.round((Date.now() - startedAtRef.current) / 1000),
        maxDurationSec
      )
      const mime = recorder.mimeType || mimeType || 'audio/webm'
      const baseMime = mime.split(';')[0]
      const blob = new Blob(chunksRef.current, { type: baseMime })
      chunksRef.current = []
      const file = new File([blob], recordingFileName(extForMime(baseMime)), { type: baseMime })
      setResult({ file, durationSec })
      setElapsedSec(durationSec)
      setStatus('stopped')
    }

    // 1s 一片，长录音不至于把数据全憋在内存单块里
    recorder.start(1000)
    finishStarting()
    setStatus('recording')

    timerRef.current = setInterval(() => {
      const elapsed = Math.round((Date.now() - startedAtRef.current) / 1000)
      setElapsedSec(Math.min(elapsed, maxDurationSec))
      if (elapsed >= maxDurationSec) {
        clearTimer()
        onLimitReachedRef.current?.()
        stop()
      }
    }, 1000)
  }, [maxDurationSec, stop])

  /** 录音进行中（或授权 pending 中）主动取消：丢弃已录内容，不产出结果 */
  const cancel = useCallback(() => {
    // 授权弹窗还没回来：置位让 pending 的 start 作废（resolve 后立刻释放 stream）
    if (startingRef.current) {
      cancelledRef.current = true
      return
    }
    const recorder = recorderRef.current
    if (!recorder || recorder.state === 'inactive') return
    cancelledRef.current = true
    stop()
  }, [stop])

  /** 丢弃本次结果，回到待录制状态 */
  const reset = useCallback(() => {
    setResult(null)
    setElapsedSec(0)
    setError(null)
    setStatus('idle')
  }, [])

  // 卸载兜底：作废 pending 的 start、停止录音并释放麦克风。
  // StrictMode 会「装载→卸载→再装载」跑一遍 effect，setup 里必须把 disposed 复位。
  useEffect(() => {
    disposedRef.current = false
    return () => {
      disposedRef.current = true
      clearTimer()
      const recorder = recorderRef.current
      if (recorder && recorder.state !== 'inactive') {
        try {
          recorder.stop()
        } catch (e) {
          console.warn('[meeting-assistant] 卸载时停止录音失败:', e)
        }
      }
      streamRef.current?.getTracks().forEach((track) => track.stop())
      streamRef.current = null
    }
  }, [])

  return {
    status,
    starting,
    elapsedSec,
    error,
    result,
    maxDurationSec,
    start,
    stop,
    cancel,
    reset,
  }
}
