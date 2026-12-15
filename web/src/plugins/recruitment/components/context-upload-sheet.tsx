import { FormEvent, useEffect, useMemo, useState } from 'react'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Sheet, SheetContent, SheetDescription, SheetFooter, SheetHeader, SheetTitle } from '@/components/ui/sheet'
import type { ApplicationStage, ContextAssetType, UploadContextInput } from '../types'

interface ContextUploadSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  applicationId: number
  stage: ApplicationStage
  uploading: boolean
  onUpload: (input: UploadContextInput) => void
}

const acceptByType: Record<ContextAssetType, string> = {
  resume: '.pdf,.doc,.docx',
  recording: '.mp3,.m4a,.wav,audio/*',
  replay: '.mp4,.mov,.webm,video/*',
  other: '.pdf,.doc,.docx,.mp3,.m4a,.wav,.mp4,.mov,.webm,audio/*,video/*',
}

export const ContextUploadSheet = ({
  open,
  onOpenChange,
  applicationId,
  stage,
  uploading,
  onUpload,
}: ContextUploadSheetProps) => {
  const [type, setType] = useState<ContextAssetType>('recording')
  const [round, setRound] = useState<ApplicationStage>(stage)
  const [authorized, setAuthorized] = useState(false)
  const [file, setFile] = useState<File | null>(null)
  const accept = useMemo(() => acceptByType[type], [type])

  useEffect(() => {
    if (!open) return
    setType('recording')
    setRound(stage)
    setAuthorized(false)
    setFile(null)
  }, [open, stage])

  const submit = (event: FormEvent) => {
    event.preventDefault()
    if (!file || !authorized) return
    onUpload({ applicationId, type, round, authorized, file })
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-full overflow-y-auto sm:max-w-[520px]">
        <SheetHeader>
          <SheetTitle>上传候选人上下文</SheetTitle>
          <SheetDescription>保存原始简历、面试录音或回放；V1 不自动转写，也不自动进入通用知识库。</SheetDescription>
        </SheetHeader>
        <form className="space-y-5 px-4 pb-6" onSubmit={submit}>
          <div className="space-y-2">
            <Label>材料类型</Label>
            <Select value={type} onValueChange={(value) => { setType(value as ContextAssetType); setFile(null) }}>
              <SelectTrigger><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="recording">面试录音</SelectItem>
                <SelectItem value="replay">视频回放</SelectItem>
                <SelectItem value="resume">简历</SelectItem>
                <SelectItem value="other">其他招聘材料</SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div className="space-y-2">
            <Label>绑定阶段</Label>
            <Select value={round} onValueChange={(value) => setRound(value as ApplicationStage)}>
              <SelectTrigger><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="resume_screening">简历初筛</SelectItem>
                <SelectItem value="hr_interview">HR 一面</SelectItem>
                <SelectItem value="business_interview">业务二面</SelectItem>
                <SelectItem value="final_interview">终面</SelectItem>
                <SelectItem value="final_decision">最终决定</SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div className="space-y-2">
            <Label htmlFor="candidate-context-file">选择文件</Label>
            <Input
              key={type}
              id="candidate-context-file"
              type="file"
              accept={accept}
              onChange={(event) => setFile(event.target.files?.[0] ?? null)}
            />
            <p className="text-xs text-muted-foreground">单文件不超过 200MB。</p>
          </div>
          <label className="flex items-start gap-2 rounded-lg border p-3 text-sm">
            <Checkbox className="mt-0.5" checked={authorized} onCheckedChange={(checked) => setAuthorized(checked === true)} />
            <span>我确认该材料已获得招聘场景使用授权，并了解它会成为本次候选人任务的内部上下文。</span>
          </label>
          <SheetFooter className="px-0">
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>取消</Button>
            <Button type="submit" disabled={!file || !authorized || uploading}>
              {uploading ? '正在上传…' : '上传并保存'}
            </Button>
          </SheetFooter>
        </form>
      </SheetContent>
    </Sheet>
  )
}
