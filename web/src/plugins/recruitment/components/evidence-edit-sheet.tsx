import { FormEvent, useEffect, useState } from 'react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Sheet, SheetContent, SheetDescription, SheetFooter, SheetHeader, SheetTitle } from '@/components/ui/sheet'
import { Textarea } from '@/components/ui/textarea'
import type {
  CriterionAssessment,
  EvidenceStatus,
  SaveCriterionEvidenceInput,
} from '../types'

interface EvidenceEditSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  applicationId: number
  assessment: CriterionAssessment | null
  saving: boolean
  onSave: (input: SaveCriterionEvidenceInput) => void
}

const secondsToTimecode = (seconds?: number) => {
  if (seconds === undefined) return ''
  return `${String(Math.floor(seconds / 60)).padStart(2, '0')}:${String(seconds % 60).padStart(2, '0')}`
}

const timecodeToSeconds = (value: string): number | undefined => {
  const normalized = value.trim()
  if (!normalized) return undefined
  const match = normalized.match(/^(\d+):([0-5]\d)$/)
  if (!match) return undefined
  return Number(match[1]) * 60 + Number(match[2])
}

export const EvidenceEditSheet = ({
  open,
  onOpenChange,
  applicationId,
  assessment,
  saving,
  onSave,
}: EvidenceEditSheetProps) => {
  const [status, setStatus] = useState<EvidenceStatus>('unknown')
  const [evidenceText, setEvidenceText] = useState('')
  const [sourceLabel, setSourceLabel] = useState('')
  const [timecodeStart, setTimecodeStart] = useState('')
  const [timecodeEnd, setTimecodeEnd] = useState('')

  useEffect(() => {
    if (!open || !assessment) return
    setStatus(assessment.status)
    setEvidenceText(assessment.evidence?.evidenceText ?? '')
    setSourceLabel(assessment.evidence?.sourceLabel ?? '')
    setTimecodeStart(secondsToTimecode(assessment.evidence?.timecodeStart))
    setTimecodeEnd(secondsToTimecode(assessment.evidence?.timecodeEnd))
  }, [assessment, open])

  const submit = (event: FormEvent) => {
    event.preventDefault()
    if (!assessment || (status !== 'unknown' && !evidenceText.trim())) return
    onSave({
      applicationId,
      criterionId: assessment.criterion.ID,
      status,
      evidenceText: evidenceText.trim(),
      sourceLabel: sourceLabel.trim(),
      timecodeStart: timecodeToSeconds(timecodeStart),
      timecodeEnd: timecodeToSeconds(timecodeEnd),
    })
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-full overflow-y-auto sm:max-w-[520px]">
        <SheetHeader>
          <SheetTitle>记录判断证据</SheetTitle>
          <SheetDescription>{assessment?.criterion.label ?? '岗位标准'}</SheetDescription>
        </SheetHeader>
        <form className="space-y-5 px-4 pb-6" onSubmit={submit}>
          <div className="space-y-2">
            <Label>结论</Label>
            <Select value={status} onValueChange={(value) => setStatus(value as EvidenceStatus)}>
              <SelectTrigger><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="verified">已验证</SelectItem>
                <SelectItem value="unknown">仍需验证</SelectItem>
                <SelectItem value="mismatch">不符合</SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div className="space-y-2">
            <Label htmlFor="criterion-evidence-text">事实证据</Label>
            <Textarea
              id="criterion-evidence-text"
              rows={6}
              value={evidenceText}
              onChange={(event) => setEvidenceText(event.target.value)}
              placeholder="记录候选人说过什么、做过什么；不要只写主观评价"
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="criterion-source-label">来源</Label>
            <Input
              id="criterion-source-label"
              value={sourceLabel}
              onChange={(event) => setSourceLabel(event.target.value)}
              placeholder="例如：HR 一面录音"
            />
          </div>
          <div className="grid grid-cols-2 gap-3">
            <div className="space-y-2">
              <Label htmlFor="criterion-timecode-start">开始时间码</Label>
              <Input
                id="criterion-timecode-start"
                value={timecodeStart}
                onChange={(event) => setTimecodeStart(event.target.value)}
                placeholder="02:12"
                pattern="[0-9]+:[0-5][0-9]"
                title="请使用 分钟:秒 格式，例如 02:12"
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="criterion-timecode-end">结束时间码</Label>
              <Input
                id="criterion-timecode-end"
                value={timecodeEnd}
                onChange={(event) => setTimecodeEnd(event.target.value)}
                placeholder="02:48"
                pattern="[0-9]+:[0-5][0-9]"
                title="请使用 分钟:秒 格式，例如 02:48"
              />
            </div>
          </div>
          <SheetFooter className="px-0">
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>取消</Button>
            <Button type="submit" disabled={saving || (status !== 'unknown' && !evidenceText.trim())}>
              {saving ? '正在保存…' : '保存证据'}
            </Button>
          </SheetFooter>
        </form>
      </SheetContent>
    </Sheet>
  )
}
