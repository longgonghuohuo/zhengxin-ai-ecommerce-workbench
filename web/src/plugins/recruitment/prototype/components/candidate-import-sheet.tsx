import { useEffect, useRef, useState, type ChangeEvent, type DragEvent } from 'react'
import {
  CheckCircle2,
  FileUp,
  LoaderCircle,
  MessageSquareText,
  Sparkles,
  Upload,
} from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Textarea } from '@/components/ui/textarea'
import type {
  PrototypeCandidate,
  PrototypeJob,
  PrototypeMember,
  PrototypeResume,
} from '../prototype-types'
import { MemberSelect } from './member-select'
import { ResumeViewer } from './resume-viewer'

interface CandidateImportSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  job: PrototypeJob | null
  members: PrototypeMember[]
  onCreate: (candidate: PrototypeCandidate) => void
}

const parsedText = (name: string, company: string, title: string) =>
  `${name}\n${title}\n\n工作经历\n2023.02—至今  ${company}  ${title}\n负责企业级 AI 应用交付，覆盖需求澄清、技术方案、上线验证与客户复盘。\n\n代表项目\n参与客户知识工作台建设，建立评测样本和人工复核流程，推动项目从演示进入真实使用。\n\n技能\nReact、TypeScript、Node.js、Go、LLM 应用、客户沟通。`

export const CandidateImportSheet = ({
  open,
  onOpenChange,
  job,
  members,
  onCreate,
}: CandidateImportSheetProps) => {
  const inputRef = useRef<HTMLInputElement>(null)
  const parseTimerRef = useRef<number | null>(null)
  const [file, setFile] = useState<File | null>(null)
  const [objectUrl, setObjectUrl] = useState('')
  const [parsing, setParsing] = useState(false)
  const [candidateName, setCandidateName] = useState('')
  const [company, setCompany] = useState('')
  const [title, setTitle] = useState('')
  const [source, setSource] = useState('BOSS 直聘')
  const [ownerId, setOwnerId] = useState('')
  const [dueAt, setDueAt] = useState('2026-08-27')
  const [greeting, setGreeting] = useState('')

  useEffect(() => {
    if (parseTimerRef.current !== null) {
      window.clearTimeout(parseTimerRef.current)
      parseTimerRef.current = null
    }
    if (!open) return
    setFile(null)
    setObjectUrl('')
    setParsing(false)
    setCandidateName('')
    setCompany('')
    setTitle('')
    setSource('BOSS 直聘')
    setOwnerId(job?.stageOwners.hr ?? '')
    setDueAt('2026-08-27')
    setGreeting('')
  }, [job, open])

  useEffect(
    () => () => {
      if (objectUrl) URL.revokeObjectURL(objectUrl)
    },
    [objectUrl]
  )

  useEffect(
    () => () => {
      if (parseTimerRef.current !== null) window.clearTimeout(parseTimerRef.current)
    },
    []
  )

  if (!job) return null

  const acceptFile = (nextFile?: File) => {
    if (!nextFile) return
    const nextUrl = URL.createObjectURL(nextFile)
    const nameFromFile = nextFile.name
      .replace(/\.[^.]+$/, '')
      .split(/[-_—]/)[0]
      ?.trim()
    setFile(nextFile)
    setObjectUrl(nextUrl)
    setParsing(true)
    if (parseTimerRef.current !== null) window.clearTimeout(parseTimerRef.current)
    parseTimerRef.current = window.setTimeout(() => {
      setCandidateName(nameFromFile && nameFromFile.length <= 12 ? nameFromFile : '顾晨')
      setCompany('深海科技')
      setTitle('全栈工程师')
      setGreeting(
        `你好${nameFromFile && nameFromFile.length <= 12 ? nameFromFile : '顾晨'}，我是正心 AI 招聘负责人。看到你有企业 AI 项目全栈交付经历，与我们${job.title}比较匹配，想了解你在客户现场推进项目和结果回读中的角色与成果，近期方便聊聊吗？`
      )
      setParsing(false)
      parseTimerRef.current = null
    }, 650)
  }

  const handleFileChange = (event: ChangeEvent<HTMLInputElement>) =>
    acceptFile(event.target.files?.[0])

  const handleDrop = (event: DragEvent<HTMLDivElement>) => {
    event.preventDefault()
    acceptFile(event.dataTransfer.files?.[0])
  }

  const resume: PrototypeResume | null = file
    ? {
        name: file.name,
        mimeType: file.type || 'application/octet-stream',
        sizeLabel: `${Math.max(1, file.size / 1024 / 1024).toFixed(1)} MB`,
        parsedText: parsedText(
          candidateName || '候选人',
          company || '公司待确认',
          title || '职位待确认'
        ),
        parsedSummary: [
          company && title ? `现任${company}${title}` : '当前经历待核对',
          '有企业级 AI 应用交付经历',
          '需核验个人贡献与结果证据',
        ],
        objectUrl,
      }
    : null

  const aiCriteriaNotes = job.criteria.map((criterion, index) => ({
    criterionId: criterion.id,
    score: [4, 5, 4, 3][index] ?? 4,
    note:
      index === 0
        ? '简历中有复杂项目拆解和验证流程的直接证据。'
        : index === 1
          ? '经历覆盖需求、实施、上线与结果回读。'
          : index === 2
            ? '有跨团队协作经历，客户现场深度仍需核验。'
            : '技术跨度较完整，复盘沉淀证据需要补充。',
  }))

  const aiScore = job.title.includes('产品') ? 4.0 : 4.2

  const create = () => {
    if (!resume || !candidateName.trim() || !ownerId || !dueAt) return
    onCreate({
      id: `candidate-${Date.now()}`,
      jobId: job.id,
      name: candidateName.trim(),
      currentCompany: company.trim(),
      currentTitle: title.trim(),
      source: source.trim(),
      stage: 'resume',
      ownerId,
      dueAt,
      score: aiScore,
      scores: Object.fromEntries(
        aiCriteriaNotes.map((item) => [
          item.criterionId,
          { score: item.score, note: `AI 初筛：${item.note}` },
        ])
      ),
      resume,
      aiScreening: {
        overallScore: aiScore,
        summary:
          '端到端交付经历与岗位较匹配；客户现场主导范围和复杂问题中的个人贡献需要在一面核验。',
        greeting: greeting.trim(),
        criteriaNotes: aiCriteriaNotes,
      },
      history: [
        {
          id: `history-${Date.now()}`,
          title: '导入简历',
          detail: `原文件、解析文字和 AI 初筛建议 ${aiScore.toFixed(1)} 分已核对`,
          at: '刚刚',
        },
      ],
      stageRecords: [
        {
          id: `record-${Date.now()}`,
          stage: 'resume',
          title: 'AI 初筛完成，待 HR 确认',
          at: '刚刚',
          ownerName: members.find((member) => member.id === ownerId)?.name ?? '待分配',
          score: aiScore,
          evaluation:
            '端到端交付经历与岗位较匹配；客户现场主导范围和复杂问题中的个人贡献需要在一面核验。',
          materials: [
            { type: 'resume', label: resume.name },
            { type: 'score', label: `AI 初筛建议 ${aiScore.toFixed(1)} 分` },
          ],
        },
      ],
    })
    onOpenChange(false)
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-full overflow-y-auto sm:w-[820px] sm:max-w-[820px]">
        <SheetHeader className="border-b">
          <SheetTitle>导入候选人简历</SheetTitle>
          <SheetDescription>
            {job.title} · 载入后自动解析简历、初筛并生成招呼话术。
          </SheetDescription>
        </SheetHeader>

        <div className="space-y-5 px-4 pb-5">
          {!file ? (
            <div
              className="flex min-h-52 flex-col items-center justify-center rounded-xl border border-dashed p-6 text-center transition-colors hover:bg-muted/40"
              onDragOver={(event) => event.preventDefault()}
              onDrop={handleDrop}
            >
              <div className="flex size-12 items-center justify-center rounded-xl bg-muted">
                <FileUp className="size-5" />
              </div>
              <p className="mt-4 font-medium">拖入简历，或从电脑选择</p>
              <p className="mt-1 text-sm text-muted-foreground">PDF、DOC、DOCX</p>
              <Button className="mt-4" variant="outline" onClick={() => inputRef.current?.click()}>
                <Upload className="mr-2 size-4" />
                选择简历
              </Button>
              <input
                ref={inputRef}
                type="file"
                className="hidden"
                accept=".pdf,.doc,.docx,application/pdf,application/msword,application/vnd.openxmlformats-officedocument.wordprocessingml.document"
                onChange={handleFileChange}
              />
            </div>
          ) : parsing || !resume ? (
            <div className="flex min-h-52 flex-col items-center justify-center rounded-xl border">
              <LoaderCircle className="size-6 animate-spin text-muted-foreground" />
              <p className="mt-3 text-sm font-medium">正在生成演示解析结果</p>
              <p className="mt-1 text-xs text-muted-foreground">原型不会上传或保存本地文件</p>
            </div>
          ) : (
            <>
              <div className="flex flex-wrap items-center gap-2">
                <CheckCircle2 className="size-4" />
                <span className="text-sm font-medium">简历已载入</span>
                <Badge variant="outline">演示解析</Badge>
                <Button
                  variant="ghost"
                  size="sm"
                  className="ml-auto"
                  onClick={() => inputRef.current?.click()}
                >
                  重新选择
                </Button>
                <input
                  ref={inputRef}
                  type="file"
                  className="hidden"
                  accept=".pdf,.doc,.docx,application/pdf,application/msword,application/vnd.openxmlformats-officedocument.wordprocessingml.document"
                  onChange={handleFileChange}
                />
              </div>
              <ResumeViewer resume={resume} compact />
            </>
          )}

          {file && !parsing && (
            <section className="space-y-4 rounded-xl border p-4">
              <div>
                <h3 className="font-medium">核对候选人信息</h3>
                <p className="text-sm text-muted-foreground">
                  解析结果只用于预填，创建前由 HR 确认。
                </p>
              </div>
              <div className="grid gap-4 sm:grid-cols-2">
                <div className="space-y-2">
                  <Label htmlFor="prototype-candidate-name">候选人姓名</Label>
                  <Input
                    id="prototype-candidate-name"
                    value={candidateName}
                    onChange={(event) => setCandidateName(event.target.value)}
                  />
                </div>
                <div className="space-y-2">
                  <Label htmlFor="prototype-candidate-company">当前公司</Label>
                  <Input
                    id="prototype-candidate-company"
                    value={company}
                    onChange={(event) => setCompany(event.target.value)}
                  />
                </div>
                <div className="space-y-2">
                  <Label htmlFor="prototype-candidate-title">当前职位</Label>
                  <Input
                    id="prototype-candidate-title"
                    value={title}
                    onChange={(event) => setTitle(event.target.value)}
                  />
                </div>
                <div className="space-y-2">
                  <Label htmlFor="prototype-candidate-source">来源</Label>
                  <Input
                    id="prototype-candidate-source"
                    value={source}
                    onChange={(event) => setSource(event.target.value)}
                  />
                </div>
                <div className="space-y-2">
                  <Label htmlFor="prototype-candidate-owner">初筛负责人</Label>
                  <MemberSelect
                    id="prototype-candidate-owner"
                    members={members}
                    value={ownerId}
                    onValueChange={setOwnerId}
                  />
                </div>
                <div className="space-y-2">
                  <Label htmlFor="prototype-candidate-due">初筛截止</Label>
                  <Input
                    id="prototype-candidate-due"
                    type="date"
                    value={dueAt}
                    onChange={(event) => setDueAt(event.target.value)}
                  />
                </div>
              </div>
            </section>
          )}

          {file && !parsing && resume && (
            <section className="space-y-4 rounded-xl border bg-muted/20 p-4">
              <div className="flex flex-wrap items-center gap-3">
                <span className="flex size-9 items-center justify-center rounded-xl bg-foreground text-background">
                  <Sparkles className="size-4" />
                </span>
                <div>
                  <div className="flex items-center gap-2">
                    <h3 className="font-medium">AI 简历初筛</h3>
                    <Badge variant="secondary">建议，待 HR 确认</Badge>
                  </div>
                  <p className="mt-0.5 text-sm text-muted-foreground">
                    依据 {job.title} · 评分标准 v{job.criteriaVersion}
                  </p>
                </div>
                <div className="ml-auto text-right">
                  <p className="text-3xl font-semibold tabular-nums">{aiScore.toFixed(1)}</p>
                  <p className="text-xs text-muted-foreground">建议分 / 5</p>
                </div>
              </div>

              <p className="rounded-lg bg-background p-3 text-sm leading-6">
                端到端交付经历与岗位较匹配；客户现场主导范围和复杂问题中的个人贡献需要在一面核验。
              </p>

              <div className="grid gap-2 sm:grid-cols-2">
                {aiCriteriaNotes.map((item) => {
                  const criterion = job.criteria.find((entry) => entry.id === item.criterionId)
                  return (
                    <div key={item.criterionId} className="rounded-lg border bg-background p-3">
                      <div className="flex items-center gap-2 text-sm font-medium">
                        <span>{criterion?.label}</span>
                        <Badge variant="outline" className="ml-auto font-normal">
                          {item.score} 分
                        </Badge>
                      </div>
                      <p className="mt-1.5 text-xs leading-5 text-muted-foreground">{item.note}</p>
                    </div>
                  )
                })}
              </div>

              <div className="space-y-2 border-t pt-4">
                <div className="flex items-center gap-2">
                  <MessageSquareText className="size-4" />
                  <Label htmlFor="prototype-candidate-greeting">建议招呼话术</Label>
                  <span
                    className={`ml-auto text-xs ${
                      greeting.trim().length >= 50 && greeting.trim().length <= 100
                        ? 'text-muted-foreground'
                        : 'text-destructive'
                    }`}
                  >
                    50–100 字 · 当前 {greeting.trim().length} 字
                  </span>
                </div>
                <Textarea
                  id="prototype-candidate-greeting"
                  value={greeting}
                  onChange={(event) => setGreeting(event.target.value)}
                  rows={4}
                />
              </div>
            </section>
          )}
        </div>

        <SheetFooter className="border-t sm:flex-row sm:justify-end">
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button
            disabled={
              !resume ||
              parsing ||
              !candidateName.trim() ||
              !ownerId ||
              !dueAt ||
              greeting.trim().length < 50 ||
              greeting.trim().length > 100
            }
            onClick={create}
          >
            确认并创建初筛任务
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  )
}
