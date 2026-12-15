import { useEffect, useRef, useState, type DragEvent } from 'react'
import { ClipboardPaste, FileAudio, FileText, FileUp, Mic, Sparkles, UploadCloud, X } from 'lucide-react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { Progress } from '@/components/ui/progress'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Textarea } from '@/components/ui/textarea'
import { uploadFileDirectlyToQiniu } from '@/lib/upload'
import { cn } from '@/lib/utils'
import { useCreateMeetingMinutes, useGenerateMeetingMinutes } from '../hooks'
import type { MeetingMinutes, MeetingSourceType } from '../types'
import { MeetingRecorder } from './meeting-recorder'

/** 七牛上传目录 */
const UPLOAD_PREFIX = 'meeting-assistant'

const DOC_EXTS = ['.txt', '.md', '.docx', '.pdf']
const AUDIO_EXTS = ['.mp3', '.m4a', '.wav', '.aac']
const ACCEPT = [...DOC_EXTS, ...AUDIO_EXTS].join(',')

const extOf = (name: string) => {
  const idx = name.lastIndexOf('.')
  return idx === -1 ? '' : name.slice(idx).toLowerCase()
}

const baseNameOf = (name: string) => {
  const idx = name.lastIndexOf('.')
  return idx === -1 ? name : name.slice(0, idx)
}

const formatSize = (bytes: number) => {
  const mb = bytes / 1024 / 1024
  return mb >= 1 ? `${mb.toFixed(1)} MB` : `${Math.max(1, Math.round(bytes / 1024))} KB`
}

/** 读取音频文件时长（秒）；读不到按 0 处理（契约允许） */
const readAudioDurationSec = (file: File): Promise<number> =>
  new Promise((resolve) => {
    const audio = document.createElement('audio')
    const url = URL.createObjectURL(file)
    audio.preload = 'metadata'
    audio.onloadedmetadata = () => {
      URL.revokeObjectURL(url)
      resolve(Number.isFinite(audio.duration) ? Math.round(audio.duration) : 0)
    }
    audio.onerror = () => {
      URL.revokeObjectURL(url)
      console.warn('[meeting-assistant] 读取音频时长失败:', file.name)
      resolve(0)
    }
    audio.src = url
  })

type InputTab = 'paste' | 'file' | 'record'

interface MeetingInputPanelProps {
  onCreated: (record: MeetingMinutes) => void
  /** 变化且 >0 时切到「现场录音」Tab 并自动开始录音（首页「一键录音」入口） */
  autoRecordToken?: number
  /** 录音占用状态上提到页面层：页面据此在切换视图前弹确认，防静默丢录音 */
  onRecorderBusyChange?: (busy: boolean) => void
}

/** 右侧工作区（新建形态）：粘贴文本 / 上传文件 / 现场录音 三种输入方式 */
export const MeetingInputPanel = ({
  onCreated,
  autoRecordToken,
  onRecorderBusyChange,
}: MeetingInputPanelProps) => {
  const createMutation = useCreateMeetingMinutes()
  const generateMutation = useGenerateMeetingMinutes()

  const [tab, setTab] = useState<InputTab>(autoRecordToken ? 'record' : 'paste')
  useEffect(() => {
    if (autoRecordToken) setTab('record')
  }, [autoRecordToken])

  // 录音占用中（录制/待上传/重试）切走 Tab 会卸载录音组件导致录音丢失，先拦下；
  // 同时上提到页面层，让「点历史记录」这类跨视图切换也能确认后再走
  const [recorderBusy, setRecorderBusy] = useState(false)
  const handleRecorderBusyChange = (busy: boolean) => {
    setRecorderBusy(busy)
    onRecorderBusyChange?.(busy)
  }
  const handleTabChange = (next: string) => {
    if (tab === 'record' && next !== 'record' && recorderBusy) {
      toast.warning('录音进行中', { description: '请先停止（自动上传）或取消录音，再切换输入方式' })
      return
    }
    setTab(next as InputTab)
  }

  // ---------- 粘贴文本 ----------
  const [transcript, setTranscript] = useState('')

  const handlePasteSubmit = async () => {
    const text = transcript.trim()
    if (!text) return
    let record: MeetingMinutes
    try {
      record = await createMutation.mutateAsync({ sourceType: 'paste', transcript: text })
    } catch (e) {
      // 失败 toast 已由 mutation onError 弹出；留在新建页，重点保住用户粘贴的文本
      console.warn('[meeting-assistant] 粘贴文本创建失败:', e)
      return
    }
    // 记录已落库：无论生成触发成败都进详情页，避免再点一次「生成纪要」重复建记录
    setTranscript('')
    onCreated(record)
    try {
      await generateMutation.mutateAsync({ id: record.ID })
    } catch (e) {
      console.warn('[meeting-assistant] 自动触发生成失败:', e)
      toast.info('可在详情页点击「生成纪要」重试')
    }
  }

  // ---------- 上传（文件 Tab 与录音 Tab 共用） ----------
  const [uploading, setUploading] = useState(false)
  const [uploadProgress, setUploadProgress] = useState(0)

  /** 上传 + 创建记录，返回是否成功（录音自动链路据此决定是否落到重试 UI） */
  const uploadAndCreate = async (
    file: File,
    sourceType: MeetingSourceType,
    audioDurationSec: number,
    title: string
  ): Promise<boolean> => {
    setUploading(true)
    setUploadProgress(0)
    let sourceFileUrl: string
    try {
      sourceFileUrl = await uploadFileDirectlyToQiniu(file, UPLOAD_PREFIX, setUploadProgress)
    } catch (e) {
      console.warn('[meeting-assistant] 文件上传失败:', e)
      toast.error('文件上传失败，请重试')
      setUploading(false)
      return false
    }
    try {
      const record = await createMutation.mutateAsync({
        title,
        sourceType,
        sourceFileUrl,
        audioDurationSec,
      })
      setSelectedFile(null)
      onCreated(record)
      return true
    } catch (e) {
      // 失败 toast 已由 mutation onError 弹出
      console.warn('[meeting-assistant] 创建会议记录失败:', e)
      return false
    } finally {
      setUploading(false)
    }
  }

  // ---------- 上传文件 Tab ----------
  const fileInputRef = useRef<HTMLInputElement>(null)
  const [selectedFile, setSelectedFile] = useState<File | null>(null)
  const [dragging, setDragging] = useState(false)

  const acceptFile = (file: File) => {
    const ext = extOf(file.name)
    if (!DOC_EXTS.includes(ext) && !AUDIO_EXTS.includes(ext)) {
      toast.error(`不支持的文件类型 ${ext || file.name}`, {
        description: `支持文稿 ${DOC_EXTS.join(' / ')} 与录音 ${AUDIO_EXTS.join(' / ')}`,
      })
      return
    }
    setSelectedFile(file)
  }

  const handleDrop = (e: DragEvent<HTMLDivElement>) => {
    e.preventDefault()
    setDragging(false)
    if (uploading) return
    const file = e.dataTransfer.files?.[0]
    if (file) acceptFile(file)
  }

  const handleFileSubmit = async () => {
    if (!selectedFile) return
    const isAudio = AUDIO_EXTS.includes(extOf(selectedFile.name))
    const durationSec = isAudio ? await readAudioDurationSec(selectedFile) : 0
    await uploadAndCreate(
      selectedFile,
      isAudio ? 'recording' : 'file',
      durationSec,
      baseNameOf(selectedFile.name)
    )
  }

  // ---------- 现场录音 Tab ----------
  const handleRecordingSubmit = (file: File, durationSec: number): Promise<boolean> =>
    // 标题留空，由生成结果首行回填
    uploadAndCreate(file, 'recording', durationSec, '')

  const selectedIsAudio = selectedFile ? AUDIO_EXTS.includes(extOf(selectedFile.name)) : false
  const submitting = createMutation.isPending || generateMutation.isPending

  return (
    <div className="flex h-full min-h-0 flex-col">
      <header className="border-b px-4 py-3">
        <h2 className="font-medium">新建会议纪要</h2>
        <p className="mt-0.5 text-xs text-muted-foreground">
          粘贴转写稿、上传文稿或录音文件、或直接现场录音，自动生成结构化会议纪要
        </p>
      </header>

      <div className="min-h-0 flex-1 overflow-y-auto p-4">
        <Tabs value={tab} onValueChange={handleTabChange}>
          <TabsList>
            <TabsTrigger value="paste">
              <ClipboardPaste className="mr-1.5 h-4 w-4" />
              粘贴文本
            </TabsTrigger>
            <TabsTrigger value="file">
              <FileUp className="mr-1.5 h-4 w-4" />
              上传文件
            </TabsTrigger>
            <TabsTrigger value="record">
              <Mic className="mr-1.5 h-4 w-4" />
              现场录音
            </TabsTrigger>
          </TabsList>

          <TabsContent value="paste" className="mt-4 space-y-3">
            <Textarea
              value={transcript}
              onChange={(e) => setTranscript(e.target.value)}
              placeholder="粘贴会议转写稿或纪要草稿（如飞书妙记导出的文字记录）…"
              className="min-h-72 leading-relaxed"
              disabled={submitting}
            />
            <div className="flex items-center justify-between">
              <span className="text-xs text-muted-foreground">
                {transcript.trim() ? `${transcript.trim().length} 字` : '支持任意格式的会议文字记录'}
              </span>
              <Button onClick={handlePasteSubmit} disabled={!transcript.trim() || submitting}>
                <Sparkles className="mr-2 h-4 w-4" />
                {submitting ? '正在提交…' : '生成纪要'}
              </Button>
            </div>
          </TabsContent>

          <TabsContent value="file" className="mt-4 space-y-4">
            {!selectedFile && !uploading && (
              <div
                role="button"
                tabIndex={0}
                onClick={() => fileInputRef.current?.click()}
                onKeyDown={(e) => {
                  if (e.key === 'Enter' || e.key === ' ') fileInputRef.current?.click()
                }}
                onDragOver={(e) => {
                  e.preventDefault()
                  setDragging(true)
                }}
                onDragLeave={() => setDragging(false)}
                onDrop={handleDrop}
                className={cn(
                  'flex cursor-pointer flex-col items-center gap-2 rounded-lg border-2 border-dashed px-4 py-14 text-center transition-colors',
                  dragging ? 'border-primary bg-muted' : 'border-border hover:bg-muted/50'
                )}
              >
                <UploadCloud className="h-8 w-8 text-muted-foreground/60" />
                <p className="text-sm font-medium">拖拽文件到这里，或点击选择</p>
                <p className="text-xs leading-relaxed text-muted-foreground">
                  文稿：{DOC_EXTS.join(' / ')}（直接提取文本）
                  <br />
                  录音：{AUDIO_EXTS.join(' / ')}（自动转写后生成）
                </p>
              </div>
            )}
            <input
              ref={fileInputRef}
              type="file"
              accept={ACCEPT}
              className="hidden"
              onChange={(e) => {
                const file = e.target.files?.[0]
                if (file) acceptFile(file)
                e.target.value = ''
              }}
            />

            {selectedFile && (
              <div className="flex items-center gap-3 rounded-lg border bg-muted/50 px-3 py-2.5">
                {selectedIsAudio ? (
                  <FileAudio className="h-5 w-5 shrink-0 text-muted-foreground" />
                ) : (
                  <FileText className="h-5 w-5 shrink-0 text-muted-foreground" />
                )}
                <div className="min-w-0 flex-1">
                  <p className="truncate text-sm font-medium">{selectedFile.name}</p>
                  <p className="mt-0.5 text-xs text-muted-foreground">
                    {formatSize(selectedFile.size)} · {selectedIsAudio ? '录音文件，将自动转写' : '文稿文件，直接提取文本'}
                  </p>
                </div>
                {!uploading && (
                  <Button
                    variant="ghost"
                    size="icon"
                    aria-label="移除文件"
                    className="h-7 w-7 shrink-0 text-muted-foreground"
                    onClick={() => setSelectedFile(null)}
                  >
                    <X className="h-4 w-4" />
                  </Button>
                )}
              </div>
            )}

            {uploading && (
              <div className="space-y-2">
                <div className="flex justify-between text-xs text-muted-foreground">
                  <span>正在上传…</span>
                  <span>{Math.round(uploadProgress)}%</span>
                </div>
                <Progress value={uploadProgress} className="h-2" />
              </div>
            )}

            {selectedFile && !uploading && (
              <div className="flex justify-end">
                <Button onClick={handleFileSubmit} disabled={submitting}>
                  <UploadCloud className="mr-2 h-4 w-4" />
                  上传并生成纪要
                </Button>
              </div>
            )}
          </TabsContent>

          <TabsContent value="record" className="mt-4">
            <MeetingRecorder
              uploading={uploading}
              uploadProgress={uploadProgress}
              onSubmit={handleRecordingSubmit}
              autoStartToken={autoRecordToken}
              onBusyChange={handleRecorderBusyChange}
            />
          </TabsContent>
        </Tabs>
      </div>
    </div>
  )
}
