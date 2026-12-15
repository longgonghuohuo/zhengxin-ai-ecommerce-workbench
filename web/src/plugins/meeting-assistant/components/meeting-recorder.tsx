import { useEffect, useMemo, useRef, useState } from 'react'
import { AlertCircle, Loader2, Mic, Square, Trash2, UploadCloud, X } from 'lucide-react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { Progress } from '@/components/ui/progress'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'
import { useAudioRecorder } from '../hooks'

const formatClock = (sec: number) => {
  const h = Math.floor(sec / 3600)
  const m = Math.floor((sec % 3600) / 60)
  const s = sec % 60
  const pad = (n: number) => String(n).padStart(2, '0')
  return h > 0 ? `${h}:${pad(m)}:${pad(s)}` : `${pad(m)}:${pad(s)}`
}

interface MeetingRecorderProps {
  uploading: boolean
  uploadProgress: number
  /** 提交录音（上传+创建记录），resolve 是否成功；失败时保留录音供手动重试 */
  onSubmit: (file: File, durationSec: number) => Promise<boolean>
  /** 变化且 >0 时自动开始录音（「一键录音」入口），同一 token 只触发一次 */
  autoStartToken?: number
  /** 录音占用中（录制/待上传/重试）变化回调：父级据此阻止切换 Tab 导致录音丢失 */
  onBusyChange?: (busy: boolean) => void
}

/**
 * 现场录音：开始/停止 + 实时计时 + 90 分钟自动停止。
 * 停止（含到点自动停止）后自动上传并转写，无需再点按钮；
 * 上传/创建失败时保留录音文件，可手动重传或丢弃。
 */
export const MeetingRecorder = ({
  uploading,
  uploadProgress,
  onSubmit,
  autoStartToken,
  onBusyChange,
}: MeetingRecorderProps) => {
  const { confirm, ConfirmDialog } = useConfirmDialog()
  const recorder = useAudioRecorder({
    onLimitReached: () =>
      toast.warning('已达到 90 分钟录音上限，录音已自动停止', {
        description: '正在自动上传转写；更长的会议请分段录制',
      }),
  })
  const { status, starting, elapsedSec, error, result, maxDurationSec } = recorder

  // 授权弹窗 pending 超过 15s：提示去浏览器地址栏处理权限
  useEffect(() => {
    if (!starting) return
    const timer = setTimeout(() => {
      toast.info('仍在等待麦克风授权', {
        description: '请检查浏览器地址栏的权限提示，允许使用麦克风后自动开始录音',
      })
    }, 15000)
    return () => clearTimeout(timer)
  }, [starting])

  // 录音占用状态上报（非 idle 即占用），卸载时归零
  const onBusyChangeRef = useRef(onBusyChange)
  onBusyChangeRef.current = onBusyChange
  useEffect(() => {
    onBusyChangeRef.current?.(status !== 'idle')
    return () => onBusyChangeRef.current?.(false)
  }, [status])

  // 「一键录音」：token 变化时自动开始（同 token 只触发一次，防 StrictMode 双跑）
  const startedTokenRef = useRef(0)
  useEffect(() => {
    if (!autoStartToken || autoStartToken === startedTokenRef.current) return
    startedTokenRef.current = autoStartToken
    void recorder.start()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [autoStartToken])

  // 停止后自动提交：同一份录音只自动提交一次；失败落到可重试 UI
  const [submitFailed, setSubmitFailed] = useState(false)
  const submittedFileRef = useRef<File | null>(null)
  useEffect(() => {
    if (!result || submittedFileRef.current === result.file) return
    submittedFileRef.current = result.file
    setSubmitFailed(false)
    void (async () => {
      const ok = await onSubmit(result.file, result.durationSec)
      if (!ok) setSubmitFailed(true)
    })()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [result])

  const handleRetry = async () => {
    if (!result) return
    setSubmitFailed(false)
    const ok = await onSubmit(result.file, result.durationSec)
    if (!ok) setSubmitFailed(true)
  }

  const handleCancelRecording = async () => {
    const ok = await confirm({
      title: '确认取消录音',
      description: `已录制 ${formatClock(elapsedSec)}，取消后本次录音内容将被丢弃，确定继续？`,
      variant: 'destructive',
      confirmText: '丢弃录音',
      cancelText: '继续录制',
    })
    if (ok) recorder.cancel()
  }

  const handleDiscardResult = async () => {
    if (!result) return
    const ok = await confirm({
      title: '确认丢弃录音',
      description: `丢弃这段 ${formatClock(result.durationSec)} 的录音后无法找回，确定继续？`,
      variant: 'destructive',
      confirmText: '丢弃',
    })
    if (ok) {
      submittedFileRef.current = null
      setSubmitFailed(false)
      recorder.reset()
    }
  }

  // 试听用的对象 URL，随结果变化创建/释放
  const [previewUrl, setPreviewUrl] = useState<string | null>(null)
  useEffect(() => {
    if (!result) {
      setPreviewUrl(null)
      return
    }
    const url = URL.createObjectURL(result.file)
    setPreviewUrl(url)
    return () => URL.revokeObjectURL(url)
  }, [result])

  const remainingSec = Math.max(0, maxDurationSec - elapsedSec)
  const nearLimit = status === 'recording' && remainingSec <= 300

  const sizeText = useMemo(() => {
    if (!result) return ''
    const mb = result.file.size / 1024 / 1024
    return mb >= 1 ? `${mb.toFixed(1)} MB` : `${Math.max(1, Math.round(result.file.size / 1024))} KB`
  }, [result])

  return (
    <div className="flex flex-col items-center gap-5 py-8">
      <p className="text-xs text-muted-foreground">
        录音期间请勿刷新或离开页面，否则当前录音将丢失
      </p>

      {status === 'idle' && (
        <>
          <Button
            type="button"
            size="lg"
            className="h-20 w-20 rounded-full"
            disabled={starting}
            onClick={() => {
              void recorder.start()
            }}
            aria-label="开始录音"
          >
            {starting ? <Loader2 className="size-8 animate-spin" /> : <Mic className="size-8" />}
          </Button>
          <div className="text-center">
            <p className="text-sm font-medium">{starting ? '等待麦克风授权…' : '开始录音'}</p>
            <p className="mt-1 text-xs text-muted-foreground">
              {starting
                ? '请在浏览器弹出的提示中允许使用麦克风'
                : '最长可录制 90 分钟，停止后自动上传转写'}
            </p>
          </div>
          {error && (
            <div className="flex max-w-sm items-start gap-2 rounded-md border border-destructive/30 bg-destructive/5 px-3 py-2 text-sm text-destructive">
              <AlertCircle className="mt-0.5 h-4 w-4 shrink-0" />
              <span>{error}</span>
            </div>
          )}
        </>
      )}

      {status === 'recording' && (
        <>
          <div className="flex items-center gap-3">
            <span className="relative flex h-3 w-3">
              <span className="absolute inline-flex h-full w-full animate-ping rounded-full bg-destructive/60" />
              <span className="relative inline-flex h-3 w-3 rounded-full bg-destructive" />
            </span>
            <span className="font-mono text-4xl tabular-nums tracking-tight">
              {formatClock(elapsedSec)}
            </span>
          </div>
          <p className={nearLimit ? 'text-xs text-destructive' : 'text-xs text-muted-foreground'}>
            剩余 {formatClock(remainingSec)}（上限 90 分钟）
          </p>
          <div className="flex gap-2">
            <Button type="button" size="lg" onClick={recorder.stop}>
              <Square className="mr-2 h-4 w-4 fill-current" />
              停止并转写
            </Button>
            <Button type="button" variant="ghost" size="lg" onClick={handleCancelRecording}>
              <X className="mr-2 h-4 w-4" />
              取消
            </Button>
          </div>
        </>
      )}

      {status === 'stopped' && result && (
        <>
          <div className="text-center">
            <p className="text-sm font-medium">
              {submitFailed ? '上传失败，录音已保留' : '录音完成'}
            </p>
            <p className="mt-1 text-xs text-muted-foreground">
              时长 {formatClock(result.durationSec)} · {sizeText}
            </p>
          </div>
          {previewUrl && (
            <audio controls src={previewUrl} className="w-full max-w-sm">
              您的浏览器不支持音频播放
            </audio>
          )}
          {uploading ? (
            <div className="w-full max-w-sm space-y-2">
              <div className="flex justify-between text-xs text-muted-foreground">
                <span>正在上传录音，完成后自动转写…</span>
                <span>{Math.round(uploadProgress)}%</span>
              </div>
              <Progress value={uploadProgress} className="h-2" />
            </div>
          ) : submitFailed ? (
            <div className="flex gap-2">
              <Button type="button" onClick={handleRetry}>
                <UploadCloud className="mr-2 h-4 w-4" />
                重新上传
              </Button>
              <Button type="button" variant="ghost" onClick={handleDiscardResult}>
                <Trash2 className="mr-2 h-4 w-4" />
                丢弃录音
              </Button>
            </div>
          ) : (
            <p className="flex items-center gap-2 text-sm text-muted-foreground">
              <Loader2 className="h-4 w-4 animate-spin" />
              正在准备上传…
            </p>
          )}
        </>
      )}

      <ConfirmDialog />
    </div>
  )
}
