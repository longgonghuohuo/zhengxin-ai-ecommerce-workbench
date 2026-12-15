import { useEffect, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import dayjs from 'dayjs'
import {
  AlertCircle,
  BookPlus,
  Check,
  FileText,
  Loader2,
  Pencil,
  RefreshCw,
  Wand2,
  X,
} from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Textarea } from '@/components/ui/textarea'
import { markdownCodeComponents } from '@/plugins/agent/components/markdown-code-block'
import { getMeetingAgent } from '../api'
import {
  useGenerateMeetingMinutes,
  useKnowledgeBaseOptions,
  useMeetingMinutesDetail,
  useRetryTranscribeMeeting,
  useUpdateMeetingMinutes,
} from '../hooks'
import type { MeetingSourceType } from '../types'
import { ImportToKbDialog } from './import-to-kb-dialog'

const SOURCE_LABEL: Record<MeetingSourceType, string> = {
  paste: '粘贴文本',
  file: '上传文稿',
  recording: '现场录音',
}

const formatDuration = (sec: number) => {
  const m = Math.floor(sec / 60)
  const s = sec % 60
  return m > 0 ? `${m} 分 ${s} 秒` : `${s} 秒`
}

interface MeetingMinutesViewProps {
  id: number
}

/**
 * 右侧工作区（详情形态）：状态条 + 纪要/转写稿 Tabs + 标题行内编辑 + 操作区。
 * 页面用 key={id} 挂载本组件，切换记录时内部编辑态自动重置。
 */
export const MeetingMinutesView = ({ id }: MeetingMinutesViewProps) => {
  const navigate = useNavigate()
  const { data: detail, isLoading, isError, error, refetch } = useMeetingMinutesDetail(id)
  const updateMutation = useUpdateMeetingMinutes()
  const generateMutation = useGenerateMeetingMinutes()
  const retryMutation = useRetryTranscribeMeeting()

  // 标题行内编辑
  const [titleEditing, setTitleEditing] = useState(false)
  const [titleDraft, setTitleDraft] = useState('')

  // 纪要编辑
  const [minutesEditing, setMinutesEditing] = useState(false)
  const [minutesDraft, setMinutesDraft] = useState('')

  // 转写稿编辑（未改动时跟随轮询结果同步）
  const [transcriptDraft, setTranscriptDraft] = useState('')
  const [transcriptDirty, setTranscriptDirty] = useState(false)
  // transcribed 状态下后端会自动串生成；只有用户改过转写稿后才提供「重新生成」入口
  const [hasSavedTranscriptEdit, setHasSavedTranscriptEdit] = useState(false)

  const [importOpen, setImportOpen] = useState(false)
  const [agentLoading, setAgentLoading] = useState(false)

  const detailTranscript = detail?.transcript ?? ''
  useEffect(() => {
    if (!transcriptDirty) setTranscriptDraft(detailTranscript)
  }, [detailTranscript, transcriptDirty])

  // Tab 选择：录音来源且纪要未生成时默认看「原始转写稿」（一键录音的预期是现场看到转出的文字）；
  // 纪要生成完成（minutesMd 从空变有）时自动切回「会议纪要」。
  const [activeTab, setActiveTab] = useState<'minutes' | 'transcript'>('minutes')
  const tabInitializedRef = useRef(false)
  useEffect(() => {
    if (!detail || tabInitializedRef.current) return
    tabInitializedRef.current = true
    if (detail.sourceType === 'recording' && !detail.minutesMd) setActiveTab('transcript')
  }, [detail])

  const hasMinutes = Boolean(detail?.minutesMd)
  const prevHasMinutesRef = useRef(hasMinutes)
  useEffect(() => {
    if (!prevHasMinutesRef.current && hasMinutes && tabInitializedRef.current) {
      setActiveTab('minutes')
    }
    prevHasMinutesRef.current = hasMinutes
  }, [hasMinutes])

  // 已导入时反查知识库名称（与导入 Dialog 共用缓存）
  const kbOptionsQuery = useKnowledgeBaseOptions(Boolean(detail?.knowledgeBaseId))
  const importedKbName = detail?.knowledgeBaseId
    ? kbOptionsQuery.data?.find((kb) => kb.ID === detail.knowledgeBaseId)?.name ??
      `知识库 #${detail.knowledgeBaseId}`
    : ''

  if (isLoading) {
    return (
      <div className="space-y-4 p-4">
        <Skeleton className="h-8 w-1/3" />
        <Skeleton className="h-4 w-1/4" />
        <Skeleton className="h-64 w-full" />
      </div>
    )
  }

  if (isError || !detail) {
    return (
      <div className="py-20 text-center">
        <AlertCircle className="mx-auto h-8 w-8 text-destructive/60" />
        <p className="mt-3 text-sm font-medium">加载失败</p>
        <p className="mt-1 text-sm text-muted-foreground">
          {error instanceof Error ? error.message : '会议记录加载失败，请稍后重试'}
        </p>
        <Button variant="outline" size="sm" className="mt-4" onClick={() => refetch()}>
          重试
        </Button>
      </div>
    )
  }

  const { status } = detail
  const busy = status === 'transcribing' || status === 'generating'
  // transcribed 也放开：后端自动串生成存在失败/未入队的可能，不能让记录死在这个状态没有出口
  const canGenerate = status === 'completed' || status === 'imported' || status === 'transcribed'
  const canImport = (status === 'completed' || status === 'imported') && Boolean(detail.minutesMd)

  const handleTitleSave = async () => {
    const title = titleDraft.trim()
    if (!title || title === detail.title) {
      setTitleEditing(false)
      return
    }
    try {
      await updateMutation.mutateAsync({ id, title })
      setTitleEditing(false)
    } catch (e) {
      console.warn('[meeting-assistant] 保存标题失败:', e)
    }
  }

  const handleMinutesSave = async () => {
    try {
      await updateMutation.mutateAsync({ id, minutesMd: minutesDraft })
      setMinutesEditing(false)
    } catch (e) {
      console.warn('[meeting-assistant] 保存纪要失败:', e)
    }
  }

  const handleTranscriptSave = async () => {
    try {
      await updateMutation.mutateAsync({ id, transcript: transcriptDraft })
      setTranscriptDirty(false)
      setHasSavedTranscriptEdit(true)
    } catch (e) {
      console.warn('[meeting-assistant] 保存转写稿失败:', e)
    }
  }

  const handleOptimizePrompt = async () => {
    setAgentLoading(true)
    try {
      const agent = await getMeetingAgent()
      navigate(`/agent/edit?id=${agent.uuid}`)
    } catch (e) {
      // 接口错误 toast 已由 axios 拦截器统一弹出
      console.warn('[meeting-assistant] 获取会议助理 agent 失败:', e)
    } finally {
      setAgentLoading(false)
    }
  }

  return (
    <div className="flex h-full min-h-0 flex-col">
      {/* 标题 + 操作区 */}
      <header className="space-y-2 border-b px-4 py-3">
        <div className="flex flex-wrap items-center justify-between gap-2">
          {titleEditing ? (
            <div className="flex min-w-0 flex-1 items-center gap-1.5">
              <Input
                value={titleDraft}
                onChange={(e) => setTitleDraft(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') void handleTitleSave()
                  if (e.key === 'Escape') setTitleEditing(false)
                }}
                className="h-8 max-w-md"
                autoFocus
              />
              <Button
                variant="ghost"
                size="icon"
                aria-label="保存标题"
                className="h-8 w-8"
                disabled={updateMutation.isPending}
                onClick={handleTitleSave}
              >
                <Check className="h-4 w-4" />
              </Button>
              <Button
                variant="ghost"
                size="icon"
                aria-label="取消编辑标题"
                className="h-8 w-8"
                onClick={() => setTitleEditing(false)}
              >
                <X className="h-4 w-4" />
              </Button>
            </div>
          ) : (
            <div className="group flex min-w-0 items-center gap-1.5">
              <h2 className="truncate font-medium">{detail.title || '未命名会议'}</h2>
              <Button
                variant="ghost"
                size="icon"
                aria-label="编辑标题"
                className="h-7 w-7 shrink-0 text-muted-foreground opacity-0 transition-opacity group-hover:opacity-100"
                onClick={() => {
                  setTitleDraft(detail.title)
                  setTitleEditing(true)
                }}
              >
                <Pencil className="h-3.5 w-3.5" />
              </Button>
            </div>
          )}

          <div className="flex shrink-0 items-center gap-2">
            {canGenerate && (
              <Button
                variant="outline"
                size="sm"
                disabled={generateMutation.isPending || busy}
                onClick={() => generateMutation.mutate({ id })}
              >
                <RefreshCw className="mr-1.5 h-3.5 w-3.5" />
                {detail.minutesMd ? '重新生成' : '生成纪要'}
              </Button>
            )}
            <Button size="sm" disabled={!canImport} onClick={() => setImportOpen(true)}>
              <BookPlus className="mr-1.5 h-3.5 w-3.5" />
              导入知识库
            </Button>
            <Button
              variant="ghost"
              size="sm"
              disabled={agentLoading}
              onClick={handleOptimizePrompt}
            >
              {agentLoading ? (
                <Loader2 className="mr-1.5 h-3.5 w-3.5 animate-spin" />
              ) : (
                <Wand2 className="mr-1.5 h-3.5 w-3.5" />
              )}
              优化提示词
            </Button>
          </div>
        </div>

        <p className="text-xs text-muted-foreground">
          {SOURCE_LABEL[detail.sourceType] ?? detail.sourceType}
          {detail.sourceType === 'recording' && detail.audioDurationSec > 0 && (
            <> · 录音 {formatDuration(detail.audioDurationSec)}</>
          )}
          <> · 创建于 {dayjs(detail.CreatedAt).format('YYYY-MM-DD HH:mm')}</>
        </p>

        {status === 'imported' && detail.knowledgeBaseId != null && (
          <p className="text-xs text-muted-foreground">
            已导入「{importedKbName}」 · 文档标题：{detail.importedDocTitle || '-'}
          </p>
        )}
      </header>

      {/* 状态条：进行中 / 失败 */}
      {busy && (
        <div className="flex items-center gap-2 border-b bg-muted/50 px-4 py-2.5 text-sm text-muted-foreground">
          <Loader2 className="h-4 w-4 animate-spin" />
          {status === 'transcribing'
            ? detail.sourceType === 'recording'
              ? '录音转写中，完成后将自动生成纪要…'
              : '文件解析中，完成后将自动生成纪要…'
            : 'AI 正在生成会议纪要…'}
        </div>
      )}
      {(status === 'transcribe_failed' || status === 'generate_failed') && (
        <div className="flex flex-wrap items-center gap-2 border-b border-destructive/20 bg-destructive/5 px-4 py-2.5 text-sm">
          <AlertCircle className="h-4 w-4 shrink-0 text-destructive" />
          <span className="font-medium text-destructive">
            {status === 'transcribe_failed' ? '转写失败' : '纪要生成失败'}
          </span>
          {detail.errorMessage && (
            <span className="min-w-0 flex-1 break-all text-muted-foreground">
              {detail.errorMessage}
            </span>
          )}
          <Button
            variant="outline"
            size="sm"
            className="h-7"
            disabled={retryMutation.isPending || generateMutation.isPending}
            onClick={() =>
              status === 'transcribe_failed'
                ? retryMutation.mutate({ id })
                : generateMutation.mutate({ id })
            }
          >
            <RefreshCw className="mr-1.5 h-3.5 w-3.5" />
            重试
          </Button>
        </div>
      )}

      {/* 纪要 / 转写稿 */}
      <Tabs
        value={activeTab}
        onValueChange={(v) => setActiveTab(v as 'minutes' | 'transcript')}
        className="flex min-h-0 flex-1 flex-col"
      >
        <div className="border-b px-4 pt-2">
          <TabsList>
            <TabsTrigger value="minutes">会议纪要</TabsTrigger>
            <TabsTrigger value="transcript">原始转写稿</TabsTrigger>
          </TabsList>
        </div>

        <TabsContent value="minutes" className="mt-0 min-h-0 flex-1 overflow-y-auto">
          {minutesEditing ? (
            <div className="flex h-full min-h-0 flex-col gap-3 p-4">
              <Textarea
                value={minutesDraft}
                onChange={(e) => setMinutesDraft(e.target.value)}
                className="min-h-0 flex-1 resize-none font-mono text-sm leading-relaxed"
              />
              <div className="flex justify-end gap-2">
                <Button variant="outline" size="sm" onClick={() => setMinutesEditing(false)}>
                  取消
                </Button>
                <Button size="sm" disabled={updateMutation.isPending} onClick={handleMinutesSave}>
                  保存纪要
                </Button>
              </div>
            </div>
          ) : detail.minutesMd ? (
            <div className="relative p-4">
              <Button
                variant="ghost"
                size="sm"
                className="absolute right-3 top-3 text-muted-foreground"
                onClick={() => {
                  setMinutesDraft(detail.minutesMd)
                  setMinutesEditing(true)
                }}
              >
                <Pencil className="mr-1.5 h-3.5 w-3.5" />
                编辑
              </Button>
              <div className="prose prose-sm dark:prose-invert max-w-none break-words pr-16 leading-relaxed">
                <ReactMarkdown remarkPlugins={[remarkGfm]} components={markdownCodeComponents}>
                  {detail.minutesMd}
                </ReactMarkdown>
              </div>
            </div>
          ) : status === 'generating' ? (
            <div className="space-y-3 p-4">
              <Skeleton className="h-5 w-1/3" />
              <Skeleton className="h-4 w-full" />
              <Skeleton className="h-4 w-5/6" />
              <Skeleton className="h-4 w-2/3" />
            </div>
          ) : (
            <div className="flex flex-col items-center gap-2 py-20 text-center">
              <FileText className="h-8 w-8 text-muted-foreground/50" />
              <p className="text-sm text-muted-foreground">纪要尚未生成</p>
            </div>
          )}
        </TabsContent>

        <TabsContent value="transcript" className="mt-0 min-h-0 flex-1 overflow-y-auto">
          <div className="flex h-full min-h-0 flex-col gap-3 p-4">
            <Textarea
              value={transcriptDraft}
              onChange={(e) => {
                setTranscriptDraft(e.target.value)
                setTranscriptDirty(true)
              }}
              placeholder={busy ? '转写完成后将在此展示原始转写稿…' : '暂无转写稿'}
              disabled={busy}
              className="min-h-0 flex-1 resize-none text-sm leading-relaxed"
            />
            <div className="flex items-center justify-between gap-2">
              <span className="text-xs text-muted-foreground">
                {hasSavedTranscriptEdit && !transcriptDirty
                  ? '转写稿已更新，可点击「重新生成」产出新纪要'
                  : '修改转写稿后保存，再重新生成纪要'}
              </span>
              <Button
                size="sm"
                variant="outline"
                disabled={!transcriptDirty || updateMutation.isPending}
                onClick={handleTranscriptSave}
              >
                保存转写稿
              </Button>
            </div>
          </div>
        </TabsContent>
      </Tabs>

      <ImportToKbDialog open={importOpen} onOpenChange={setImportOpen} record={detail} />
    </div>
  )
}
