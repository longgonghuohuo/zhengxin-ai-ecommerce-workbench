import { FormEvent, useEffect, useState } from 'react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Sheet, SheetContent, SheetDescription, SheetFooter, SheetHeader, SheetTitle } from '@/components/ui/sheet'
import { useCreateCandidateApplication } from '../hooks'
import type { JobSummary } from '../types'

interface CandidateCreateSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  jobs: JobSummary[]
  defaultJobId?: number
  onCreated: (applicationId: number) => void
}

export const CandidateCreateSheet = ({
  open,
  onOpenChange,
  jobs,
  defaultJobId,
  onCreated,
}: CandidateCreateSheetProps) => {
  const create = useCreateCandidateApplication()
  const [jobId, setJobId] = useState('')
  const [candidateName, setCandidateName] = useState('')
  const [currentCompany, setCurrentCompany] = useState('')
  const [currentTitle, setCurrentTitle] = useState('')
  const [source, setSource] = useState('')
  const [ownerName, setOwnerName] = useState('')
  const [dueAt, setDueAt] = useState('')

  useEffect(() => {
    if (!open) return
    setJobId(defaultJobId ? String(defaultJobId) : jobs[0] ? String(jobs[0].id) : '')
    setCandidateName('')
    setCurrentCompany('')
    setCurrentTitle('')
    setSource('')
    setOwnerName('')
    setDueAt('')
  }, [defaultJobId, jobs, open])

  const submit = (event: FormEvent) => {
    event.preventDefault()
    if (!jobId || !candidateName.trim()) return
    create.mutate(
      {
        jobId: Number(jobId),
        candidateName: candidateName.trim(),
        phoneMasked: '',
        emailMasked: '',
        currentCompany: currentCompany.trim(),
        currentTitle: currentTitle.trim(),
        source: source.trim(),
        ownerName: ownerName.trim(),
        dueAt: dueAt ? new Date(`${dueAt}T18:00:00+08:00`).toISOString() : null,
      },
      {
        onSuccess: (task) => {
          onOpenChange(false)
          onCreated(task.application.ID)
        },
      }
    )
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-full overflow-y-auto sm:max-w-[560px]">
        <SheetHeader>
          <SheetTitle>新增候选人任务</SheetTitle>
          <SheetDescription>候选人是主体；简历、录音和回放在创建后作为材料上传。</SheetDescription>
        </SheetHeader>
        <form className="space-y-5 px-4 pb-6" onSubmit={submit}>
          <div className="space-y-2">
            <Label>应聘岗位</Label>
            <Select value={jobId} onValueChange={setJobId}>
              <SelectTrigger><SelectValue placeholder="选择招聘中的岗位" /></SelectTrigger>
              <SelectContent>
                {jobs.filter((job) => job.status === 'recruiting').map((job) => (
                  <SelectItem key={job.id} value={String(job.id)}>{job.title}</SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
          <div className="space-y-2">
            <Label htmlFor="candidate-name">候选人姓名</Label>
            <Input id="candidate-name" value={candidateName} onChange={(event) => setCandidateName(event.target.value)} autoFocus />
          </div>
          <div className="grid gap-4 sm:grid-cols-2">
            <div className="space-y-2">
              <Label htmlFor="candidate-company">当前公司</Label>
              <Input id="candidate-company" value={currentCompany} onChange={(event) => setCurrentCompany(event.target.value)} />
            </div>
            <div className="space-y-2">
              <Label htmlFor="candidate-title">当前职位</Label>
              <Input id="candidate-title" value={currentTitle} onChange={(event) => setCurrentTitle(event.target.value)} />
            </div>
            <div className="space-y-2">
              <Label htmlFor="candidate-source">来源</Label>
              <Input id="candidate-source" value={source} onChange={(event) => setSource(event.target.value)} placeholder="例如：HR 推荐" />
            </div>
            <div className="space-y-2">
              <Label htmlFor="candidate-owner">当前责任人</Label>
              <Input id="candidate-owner" value={ownerName} onChange={(event) => setOwnerName(event.target.value)} />
            </div>
          </div>
          <div className="space-y-2">
            <Label htmlFor="candidate-due">初筛截止</Label>
            <Input id="candidate-due" type="date" value={dueAt} onChange={(event) => setDueAt(event.target.value)} />
          </div>
          <SheetFooter className="px-0">
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>取消</Button>
            <Button type="submit" disabled={create.isPending || !jobId || !candidateName.trim()}>
              {create.isPending ? '正在创建…' : '创建候选人任务'}
            </Button>
          </SheetFooter>
        </form>
      </SheetContent>
    </Sheet>
  )
}
