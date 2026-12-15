import { FormEvent, useEffect, useState } from 'react'
import { Minus, Plus } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Sheet, SheetContent, SheetDescription, SheetFooter, SheetHeader, SheetTitle } from '@/components/ui/sheet'
import { Textarea } from '@/components/ui/textarea'
import { useCreateRecruitmentJob } from '../hooks'
import type { CriterionInput, CriterionType } from '../types'

interface JobCreateSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
}

const blankCriterion = (): CriterionInput => ({
  type: 'required',
  label: '',
  verificationQuestion: '',
})

export const JobCreateSheet = ({ open, onOpenChange }: JobCreateSheetProps) => {
  const create = useCreateRecruitmentJob()
  const [title, setTitle] = useState('')
  const [department, setDepartment] = useState('')
  const [rawJd, setRawJd] = useState('')
  const [hiringManager, setHiringManager] = useState('')
  const [recruiterName, setRecruiterName] = useState('')
  const [targetHeadcount, setTargetHeadcount] = useState('1')
  const [priority, setPriority] = useState('normal')
  const [hasFinalInterview, setHasFinalInterview] = useState(false)
  const [criteria, setCriteria] = useState<CriterionInput[]>([blankCriterion()])

  useEffect(() => {
    if (!open) return
    setTitle('')
    setDepartment('')
    setRawJd('')
    setHiringManager('')
    setRecruiterName('')
    setTargetHeadcount('1')
    setPriority('normal')
    setHasFinalInterview(false)
    setCriteria([blankCriterion()])
  }, [open])

  const updateCriterion = (index: number, patch: Partial<CriterionInput>) => {
    setCriteria((current) =>
      current.map((criterion, itemIndex) =>
        itemIndex === index ? { ...criterion, ...patch } : criterion
      )
    )
  }

  const submit = (event: FormEvent) => {
    event.preventDefault()
    const normalized = criteria
      .map((criterion) => ({
        ...criterion,
        label: criterion.label.trim(),
        verificationQuestion: criterion.verificationQuestion.trim(),
      }))
      .filter((criterion) => criterion.label)
    if (!title.trim() || !rawJd.trim() || normalized.length === 0) return
    create.mutate(
      {
        title: title.trim(),
        department: department.trim(),
        rawJd: rawJd.trim(),
        hiringManager: hiringManager.trim(),
        recruiterName: recruiterName.trim(),
        targetHeadcount: Math.max(1, Number(targetHeadcount) || 1),
        priority,
        hasFinalInterview,
        criteriaSummary: '由招聘 HR 与用人经理确认的首版标准',
        criteria: normalized,
      },
      { onSuccess: () => onOpenChange(false) }
    )
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-full overflow-y-auto sm:max-w-[680px]">
        <SheetHeader>
          <SheetTitle>新建岗位主任务</SheetTitle>
          <SheetDescription>录入 JD，并把最关键的判断标准冻结为 v1。</SheetDescription>
        </SheetHeader>
        <form className="space-y-5 px-4 pb-6" onSubmit={submit}>
          <div className="grid gap-4 sm:grid-cols-2">
            <div className="space-y-2">
              <Label htmlFor="job-title">岗位名称</Label>
              <Input id="job-title" value={title} onChange={(event) => setTitle(event.target.value)} placeholder="例如：AI 产品经理" autoFocus />
            </div>
            <div className="space-y-2">
              <Label htmlFor="job-department">部门</Label>
              <Input id="job-department" value={department} onChange={(event) => setDepartment(event.target.value)} placeholder="例如：产品部" />
            </div>
          </div>
          <div className="space-y-2">
            <Label htmlFor="job-jd">原始 JD</Label>
            <Textarea id="job-jd" value={rawJd} onChange={(event) => setRawJd(event.target.value)} rows={7} placeholder="粘贴或录入已确认的岗位职责和要求" />
          </div>
          <div className="grid gap-4 sm:grid-cols-2">
            <div className="space-y-2">
              <Label htmlFor="job-hiring-manager">用人经理</Label>
              <Input id="job-hiring-manager" value={hiringManager} onChange={(event) => setHiringManager(event.target.value)} />
            </div>
            <div className="space-y-2">
              <Label htmlFor="job-recruiter">招聘负责人</Label>
              <Input id="job-recruiter" value={recruiterName} onChange={(event) => setRecruiterName(event.target.value)} />
            </div>
            <div className="space-y-2">
              <Label htmlFor="job-headcount">招聘人数</Label>
              <Input id="job-headcount" type="number" min={1} value={targetHeadcount} onChange={(event) => setTargetHeadcount(event.target.value)} />
            </div>
            <div className="space-y-2">
              <Label>优先级</Label>
              <Select value={priority} onValueChange={setPriority}>
                <SelectTrigger><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="normal">普通</SelectItem>
                  <SelectItem value="high">高</SelectItem>
                  <SelectItem value="urgent">紧急</SelectItem>
                  <SelectItem value="low">低</SelectItem>
                </SelectContent>
              </Select>
            </div>
          </div>
          <label className="flex items-center gap-2 text-sm">
            <Checkbox checked={hasFinalInterview} onCheckedChange={(checked) => setHasFinalInterview(checked === true)} />
            该岗位需要终面
          </label>

          <div className="space-y-3">
            <div className="flex items-center justify-between">
              <div>
                <Label>岗位判断标准</Label>
                <p className="text-xs text-muted-foreground">先写真正影响筛选的标准，后续可以发布新版本。</p>
              </div>
              <Button type="button" size="sm" variant="outline" onClick={() => setCriteria((current) => [...current, blankCriterion()])}>
                <Plus className="mr-1 h-4 w-4" />添加
              </Button>
            </div>
            {criteria.map((criterion, index) => (
              <div key={index} className="space-y-3 rounded-lg border p-3">
                <div className="flex gap-2">
                  <Select value={criterion.type} onValueChange={(value) => updateCriterion(index, { type: value as CriterionType })}>
                    <SelectTrigger className="w-36"><SelectValue /></SelectTrigger>
                    <SelectContent>
                      <SelectItem value="required">必须项</SelectItem>
                      <SelectItem value="preferred">加分项</SelectItem>
                      <SelectItem value="trainable">可培养项</SelectItem>
                      <SelectItem value="disqualifier">否决项</SelectItem>
                    </SelectContent>
                  </Select>
                  <Input
                    aria-label={`标准 ${index + 1}`}
                    value={criterion.label}
                    onChange={(event) => updateCriterion(index, { label: event.target.value })}
                    placeholder="例如：独立负责复杂产品"
                  />
                  {criteria.length > 1 && (
                    <Button type="button" size="icon" variant="ghost" aria-label={`删除标准 ${index + 1}`} onClick={() => setCriteria((current) => current.filter((_, itemIndex) => itemIndex !== index))}>
                      <Minus className="h-4 w-4" />
                    </Button>
                  )}
                </div>
                <Input
                  value={criterion.verificationQuestion}
                  onChange={(event) => updateCriterion(index, { verificationQuestion: event.target.value })}
                  placeholder="面试验证问题（选填）"
                />
              </div>
            ))}
          </div>
          <SheetFooter className="px-0">
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>取消</Button>
            <Button type="submit" disabled={create.isPending || !title.trim() || !rawJd.trim() || !criteria.some((item) => item.label.trim())}>
              {create.isPending ? '正在创建…' : '创建岗位与标准 v1'}
            </Button>
          </SheetFooter>
        </form>
      </SheetContent>
    </Sheet>
  )
}
