import { useEffect, useState } from 'react'
import dayjs from 'dayjs'
import { Loader2 } from 'lucide-react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { uploadFileDirectlyToQiniu } from '@/lib/upload'
import { uploadDocument } from '@/plugins/knowledge/api'
import { useKnowledgeBaseOptions, useMarkMeetingMinutesImported } from '../hooks'
import type { MeetingMinutes } from '../types'

/** 七牛上传目录（与输入面板一致） */
const UPLOAD_PREFIX = 'meeting-assistant'

/** 文件名里替换掉路径/查询类特殊字符，避免七牛 key 出现伪目录 */
const sanitizeFileName = (name: string) => name.replace(/[\\/?#%:*"<>|]/g, '-')

interface ImportToKbDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  record: MeetingMinutes
}

/**
 * 导入知识库：选库 + 定文档标题 → 纪要 md 转文件直传七牛 →
 * 调知识库 uploadDocument（markdown 按标题切块）→ 回写导入状态。
 * 只导入结构化纪要 minutesMd，不带原始转写全文。
 */
export const ImportToKbDialog = ({ open, onOpenChange, record }: ImportToKbDialogProps) => {
  const { data: kbOptions, isLoading: kbLoading } = useKnowledgeBaseOptions(open)
  const markImportedMutation = useMarkMeetingMinutesImported()

  const [kbId, setKbId] = useState('')
  const [title, setTitle] = useState('')
  const [importing, setImporting] = useState(false)

  // 分步进度缓存：重试时跳过已成功的步骤，避免同一份纪要重复入库。
  // key = 知识库 + 标题；两者任一变化视为新的导入意图，缓存作废。
  const [stepProgress, setStepProgress] = useState<{
    key: string
    fileUrl?: string
    docUploaded?: boolean
  }>({ key: '' })

  // 每次打开重置为默认值，避免上一次的残留
  useEffect(() => {
    if (!open) return
    setTitle(`会议纪要：${record.title || '未命名会议'}`)
    setKbId(record.knowledgeBaseId != null ? String(record.knowledgeBaseId) : '')
    setImporting(false)
    setStepProgress({ key: '' })
  }, [open, record])

  const handleConfirm = async () => {
    const docTitle = title.trim()
    if (!kbId || !docTitle) return
    setImporting(true)
    try {
      const stepKey = `${kbId}|${docTitle}`
      let progress = stepProgress.key === stepKey ? stepProgress : { key: stepKey }

      // 步骤 1：纪要 md 直传七牛（重试且已传过则复用 URL）
      if (!progress.fileUrl) {
        // 末尾追加来源行；架构（标题骨架）与信息分离，按 markdown 标题切块
        const md = `${record.minutesMd}\n\n> 来源：会议助理 · ${dayjs(record.CreatedAt).format('YYYY-MM-DD HH:mm')}`
        const file = new File(
          [new Blob([md], { type: 'text/markdown' })],
          `${sanitizeFileName(docTitle)}.md`,
          { type: 'text/markdown' }
        )
        try {
          const fileUrl = await uploadFileDirectlyToQiniu(file, UPLOAD_PREFIX)
          progress = { ...progress, fileUrl }
          setStepProgress(progress)
        } catch (e) {
          console.warn('[meeting-assistant] 纪要文件上传失败:', e)
          toast.error('纪要文件上传失败，请重试')
          return
        }
      }

      // 步骤 2：入库（重试且已入库则跳过，防重复文档）
      if (!progress.docUploaded) {
        // 接口失败 toast 由 axios 拦截器统一弹出
        await uploadDocument({
          fileUrls: [progress.fileUrl!],
          knowledgeBaseID: Number(kbId),
          splitterConfig: { type: 'markdown' },
        })
        progress = { ...progress, docUploaded: true }
        setStepProgress(progress)
      }

      // 步骤 3：导入状态回写（失败时文档其实已入库，重试只补这一步）
      try {
        await markImportedMutation.mutateAsync({
          id: record.ID,
          knowledgeBaseID: Number(kbId),
          documentTitle: docTitle,
        })
      } catch (e) {
        console.warn('[meeting-assistant] 导入状态回写失败:', e)
        toast.warning('文档已入库，仅导入状态回写失败', {
          description: '再点一次「确认导入」只会补状态，不会重复入库',
        })
        return
      }
      onOpenChange(false)
    } catch (e) {
      console.warn('[meeting-assistant] 导入知识库失败:', e)
    } finally {
      setImporting(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={(next) => !importing && onOpenChange(next)}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>导入知识库</DialogTitle>
          <DialogDescription>
            将结构化纪要按 Markdown 标题切块存入所选知识库（不含原始转写稿）
          </DialogDescription>
        </DialogHeader>

        <div className="space-y-4 py-2">
          <div className="space-y-2">
            <Label>目标知识库</Label>
            <Select value={kbId || undefined} onValueChange={setKbId} disabled={importing}>
              <SelectTrigger className="w-full">
                <SelectValue placeholder={kbLoading ? '加载中…' : '选择知识库'} />
              </SelectTrigger>
              <SelectContent>
                {(kbOptions ?? []).map((kb) => (
                  <SelectItem key={kb.ID} value={String(kb.ID)}>
                    {kb.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            {!kbLoading && (kbOptions ?? []).length === 0 && (
              <p className="text-xs text-muted-foreground">
                暂无可用的知识库，请先到「知识库」模块创建
              </p>
            )}
          </div>

          <div className="space-y-2">
            <Label htmlFor="import-doc-title">文档标题</Label>
            <Input
              id="import-doc-title"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="知识库中展示的文档标题"
              disabled={importing}
            />
          </div>
        </div>

        <DialogFooter>
          <Button variant="outline" disabled={importing} onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button disabled={!kbId || !title.trim() || importing} onClick={handleConfirm}>
            {importing && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
            确认导入
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
