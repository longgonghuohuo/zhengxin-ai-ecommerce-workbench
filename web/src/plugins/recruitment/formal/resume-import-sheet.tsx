import { useEffect, useRef, useState } from 'react'
import {
  Download,
  FileText,
  LoaderCircle,
  RefreshCw,
  Settings2,
  Sparkles,
  Upload,
} from 'lucide-react'
import { toast } from 'sonner'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Sheet, SheetContent, SheetFooter, SheetHeader, SheetTitle } from '@/components/ui/sheet'
import { Textarea } from '@/components/ui/textarea'
import {
  confirmRecruitmentResumeIntake,
  downloadRecruitmentAsset,
  getRecruitmentResumeIntake,
  getRecruitmentAIModels,
  getRecruitmentPromptVersion,
  createRecruitmentPromptVersion,
  importRecruitmentResume,
  retryRecruitmentResumeAnalysis,
} from '../api'
import type {
  CandidateDossier,
  JobOpening,
  RecruitmentAIModelOption,
  RecruitmentPromptVersion,
  ResumeIntake,
} from '../types'

interface ResumeImportSheetProps {
  open: boolean
  job: JobOpening | null
  onOpenChange: (open: boolean) => void
  onConfirmed: (dossier: CandidateDossier) => void
}

export const ResumeImportSheet = ({
  open,
  job,
  onOpenChange,
  onConfirmed,
}: ResumeImportSheetProps) => {
  const inputRef = useRef<HTMLInputElement>(null)
  const [file, setFile] = useState<File | null>(null)
  const [authorized, setAuthorized] = useState(false)
  const [parseAuthorized, setParseAuthorized] = useState(true)
  const [intake, setIntake] = useState<ResumeIntake | null>(null)
  const [busy, setBusy] = useState(false)
  const [candidateName, setCandidateName] = useState('')
  const [currentCompany, setCurrentCompany] = useState('')
  const [currentTitle, setCurrentTitle] = useState('')
  const [greeting, setGreeting] = useState('')
  const [previewURL, setPreviewURL] = useState('')
  const [models, setModels] = useState<RecruitmentAIModelOption[]>([])
  const [modelId, setModelId] = useState('')
  const [prompt, setPrompt] = useState<RecruitmentPromptVersion | null>(null)
  const [promptDraft, setPromptDraft] = useState('')
  const [promptOpen, setPromptOpen] = useState(false)

  useEffect(() => {
    if (!open) return
    setFile(null)
    setAuthorized(false)
    setParseAuthorized(true)
    setIntake(null)
    setCandidateName('')
    setCurrentCompany('')
    setCurrentTitle('')
    setGreeting('')
    setPreviewURL('')
    void Promise.all([
      getRecruitmentAIModels('resume_screening'),
      getRecruitmentPromptVersion('resume_screening'),
    ])
      .then(([modelOptions, activePrompt]) => {
        setModels(modelOptions)
        const selected = modelOptions.find((item) => item.recommended) ?? modelOptions[0]
        setModelId(selected ? String(selected.modelId) : '')
        setPrompt(activePrompt)
        setPromptDraft(activePrompt.content)
      })
      .catch(() => {
        setModels([])
        setModelId('')
      })
  }, [open, job?.ID])

  useEffect(() => {
    if (!intake || !['uploaded', 'processing'].includes(intake.status) || !intake.parseAuthorized)
      return
    const timer = window.setInterval(async () => {
      try {
        const refreshed = await getRecruitmentResumeIntake(intake.id)
        setIntake(refreshed)
        if (refreshed.status === 'ready') {
          setCandidateName(refreshed.candidateName)
          setCurrentCompany(refreshed.currentCompany)
          setCurrentTitle(refreshed.currentTitle)
          setGreeting(refreshed.greeting)
        }
      } catch {
        // 轮询失败不覆盖最后一次可读状态，下一轮继续。
      }
    }, 1800)
    return () => window.clearInterval(timer)
  }, [intake])

  useEffect(
    () => () => {
      if (previewURL) URL.revokeObjectURL(previewURL)
    },
    [previewURL]
  )

  if (!job) return null

  const importFile = async () => {
    if (!file || !authorized || (parseAuthorized && !modelId)) {
      toast.error('请选择简历并确认已获得招聘使用授权')
      return
    }
    setBusy(true)
    try {
      const created = await importRecruitmentResume({
        jobId: job.ID,
        modelId: parseAuthorized ? Number(modelId) : undefined,
        authorized,
        parseAuthorized,
        file,
      })
      setIntake(created)
      if (!parseAuthorized) {
        setCandidateName('')
      }
      toast.success('简历原件已保存')
    } finally {
      setBusy(false)
    }
  }

  const openOriginal = async () => {
    if (!intake) return
    setBusy(true)
    try {
      const blob = await downloadRecruitmentAsset('resume', intake.id)
      if (previewURL) URL.revokeObjectURL(previewURL)
      const url = URL.createObjectURL(blob)
      setPreviewURL(url)
      if (intake.mimeType !== 'application/pdf') {
        const anchor = document.createElement('a')
        anchor.href = url
        anchor.download = intake.name
        anchor.click()
      }
    } finally {
      setBusy(false)
    }
  }

  const retry = async () => {
    if (!intake || !modelId) {
      toast.error('请先选择 AI 初筛模型')
      return
    }
    setBusy(true)
    try {
      const refreshed = await retryRecruitmentResumeAnalysis(intake.id, Number(modelId))
      setIntake(refreshed)
      setCandidateName(refreshed.candidateName)
      setCurrentCompany(refreshed.currentCompany)
      setCurrentTitle(refreshed.currentTitle)
      setGreeting(refreshed.greeting)
    } finally {
      setBusy(false)
    }
  }

  const confirm = async () => {
    if (!intake || !candidateName.trim()) {
      toast.error('请先确认候选人姓名')
      return
    }
    setBusy(true)
    try {
      const dossier = await confirmRecruitmentResumeIntake({
        intakeId: intake.id,
        candidateName: candidateName.trim(),
        currentCompany: currentCompany.trim(),
        currentTitle: currentTitle.trim(),
        source: '简历导入',
        greeting: greeting.trim(),
      })
      toast.success(`${candidateName.trim()} 已进入简历初筛`)
      onConfirmed(dossier)
      onOpenChange(false)
    } finally {
      setBusy(false)
    }
  }

  const processing = intake?.status === 'uploaded' || intake?.status === 'processing'
  const canConfirm =
    intake?.status === 'ready' || (intake?.status === 'uploaded' && !intake.parseAuthorized)

  const savePrompt = async () => {
    if (!promptDraft.trim()) return
    setBusy(true)
    try {
      const saved = await createRecruitmentPromptVersion({
        scene: 'resume_screening',
        content: promptDraft.trim(),
      })
      setPrompt(saved)
      setPromptDraft(saved.content)
      setPromptOpen(false)
      toast.success('简历初筛提示词已更新')
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <Sheet open={open} onOpenChange={onOpenChange}>
        <SheetContent
          overlayClassName="bg-black/15"
          className="!inset-y-3 !right-3 !h-[calc(100%_-_24px)] !w-[calc(100vw_-_32px)] !max-w-[calc(100vw_-_32px)] overflow-y-auto rounded-2xl border font-sans sm:!w-[620px] sm:!max-w-[620px]"
        >
          <SheetHeader className="border-b px-5 py-4">
            <SheetTitle>导入简历 · {job.title}</SheetTitle>
          </SheetHeader>

          <div className="space-y-5 px-5">
            {!intake && (
              <section className="space-y-4 rounded-xl border bg-card p-4">
                <input
                  ref={inputRef}
                  type="file"
                  accept=".pdf,.doc,.docx"
                  className="hidden"
                  onChange={(event) => setFile(event.target.files?.[0] ?? null)}
                />
                <button
                  type="button"
                  className="flex w-full items-center gap-3 rounded-xl border border-dashed p-4 text-left hover:bg-muted/30"
                  onClick={() => inputRef.current?.click()}
                >
                  <span className="flex size-10 items-center justify-center rounded-lg border bg-muted/40">
                    <FileText className="size-5" />
                  </span>
                  <span className="min-w-0">
                    <span className="block truncate font-medium">
                      {file?.name ?? '选择 PDF、DOC 或 DOCX 简历'}
                    </span>
                    {file && (
                      <span className="text-xs text-muted-foreground">
                        {(file.size / 1024 / 1024).toFixed(2)} MB
                      </span>
                    )}
                  </span>
                </button>
                <Label className="flex items-start gap-2 font-normal">
                  <Checkbox
                    checked={authorized}
                    onCheckedChange={(value) => setAuthorized(Boolean(value))}
                  />
                  <span>已获得候选人授权，可用于本次招聘</span>
                </Label>
                <Label className="flex items-start gap-2 font-normal">
                  <Checkbox
                    checked={parseAuthorized}
                    onCheckedChange={(value) => setParseAuthorized(Boolean(value))}
                  />
                  <span>允许调用已配置的文档解析和 AI 模型进行初筛</span>
                </Label>
                {parseAuthorized && (
                  <div className="rounded-xl border bg-muted/20 p-3">
                    <div className="flex items-center justify-between gap-3">
                      <Label htmlFor="resume-ai-model">AI 初筛模型</Label>
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        onClick={() => setPromptOpen(true)}
                      >
                        <Settings2 className="mr-1.5 size-4" />
                        提示词 · v{prompt?.version ?? '—'}
                      </Button>
                    </div>
                    <Select value={modelId} onValueChange={setModelId}>
                      <SelectTrigger id="resume-ai-model" className="mt-2 w-full bg-background">
                        <SelectValue placeholder="选择可用模型" />
                      </SelectTrigger>
                      <SelectContent>
                        {models.map((item) => (
                          <SelectItem key={item.modelId} value={String(item.modelId)}>
                            {item.displayName || item.name}
                            {item.recommended ? ' · 推荐' : ''}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  </div>
                )}
                <Button
                  className="w-full"
                  disabled={!file || !authorized || (parseAuthorized && !modelId) || busy}
                  onClick={importFile}
                >
                  {busy ? (
                    <LoaderCircle className="mr-2 size-4 animate-spin" />
                  ) : (
                    <Upload className="mr-2 size-4" />
                  )}
                  导入并初筛
                </Button>
              </section>
            )}

            {intake && (
              <>
                <section className="rounded-xl border bg-card">
                  <div className="flex items-center gap-3 border-b p-4">
                    <FileText className="size-5" />
                    <div className="min-w-0 flex-1">
                      <p className="truncate font-medium">{intake.name}</p>
                      <p className="text-xs text-muted-foreground">简历原件</p>
                    </div>
                    <Button variant="outline" size="sm" onClick={openOriginal} disabled={busy}>
                      <Download className="mr-2 size-4" />
                      查看原件
                    </Button>
                  </div>
                  {previewURL && intake.mimeType === 'application/pdf' && (
                    <iframe title="简历原件" src={previewURL} className="h-72 w-full border-0" />
                  )}
                </section>

                {processing && (
                  <div className="flex items-center gap-3 rounded-xl border bg-muted/30 p-4 text-sm">
                    <LoaderCircle className="size-5 animate-spin" />
                    正在解析简历并生成初筛建议…
                  </div>
                )}

                {intake.status === 'failed' && (
                  <div className="flex items-center gap-3 rounded-xl border border-destructive/30 bg-destructive/5 p-4">
                    <p className="min-w-0 flex-1 text-sm">{intake.errorMessage}</p>
                    <Button variant="outline" size="sm" onClick={retry} disabled={busy}>
                      <RefreshCw className="mr-2 size-4" />
                      重试
                    </Button>
                  </div>
                )}

                {(intake.status === 'ready' || !intake.parseAuthorized) && (
                  <section className="space-y-4 rounded-xl border bg-card p-4">
                    {intake.status === 'ready' && (
                      <div className="rounded-xl border bg-muted/30 p-4">
                        <div className="flex items-center gap-2">
                          <Sparkles className="size-4" />
                          <span className="font-medium">AI 初筛建议</span>
                          <Badge className="ml-auto" variant="secondary">
                            {intake.aiOverallScore?.toFixed(1)} / 5
                          </Badge>
                        </div>
                        <p className="mt-3 text-sm leading-6">{intake.aiSummary}</p>
                      </div>
                    )}
                    <div className="grid gap-3 sm:grid-cols-2">
                      <div>
                        <Label htmlFor="resume-name">候选人姓名</Label>
                        <Input
                          id="resume-name"
                          className="mt-1.5"
                          value={candidateName}
                          onChange={(event) => setCandidateName(event.target.value)}
                        />
                      </div>
                      <div>
                        <Label htmlFor="resume-company">当前公司</Label>
                        <Input
                          id="resume-company"
                          className="mt-1.5"
                          value={currentCompany}
                          onChange={(event) => setCurrentCompany(event.target.value)}
                        />
                      </div>
                      <div className="sm:col-span-2">
                        <Label htmlFor="resume-title">当前职位</Label>
                        <Input
                          id="resume-title"
                          className="mt-1.5"
                          value={currentTitle}
                          onChange={(event) => setCurrentTitle(event.target.value)}
                        />
                      </div>
                    </div>
                    {intake.parsedText && (
                      <div>
                        <Label>简历文字解析</Label>
                        <div className="mt-1.5 max-h-52 overflow-y-auto whitespace-pre-wrap rounded-xl border bg-muted/20 p-3 text-sm leading-6">
                          {intake.parsedText}
                        </div>
                      </div>
                    )}
                    {intake.parseAuthorized && (
                      <div>
                        <Label htmlFor="resume-greeting">打招呼话术</Label>
                        <Textarea
                          id="resume-greeting"
                          className="mt-1.5 min-h-24"
                          value={greeting}
                          onChange={(event) => setGreeting(event.target.value)}
                        />
                        <p className="mt-1 text-right text-xs text-muted-foreground">
                          {greeting.length} 字
                        </p>
                      </div>
                    )}
                  </section>
                )}
              </>
            )}
          </div>

          {intake && (
            <SheetFooter className="border-t px-5 py-4 sm:flex-row sm:justify-end">
              <Button variant="outline" onClick={() => onOpenChange(false)}>
                取消
              </Button>
              <Button
                disabled={
                  !canConfirm ||
                  !candidateName.trim() ||
                  (intake.parseAuthorized && (greeting.length < 50 || greeting.length > 100)) ||
                  busy
                }
                onClick={confirm}
              >
                确认并创建候选人档案
              </Button>
            </SheetFooter>
          )}
        </SheetContent>
      </Sheet>
      <Dialog open={promptOpen} onOpenChange={setPromptOpen}>
        <DialogContent className="flex max-h-[80dvh] max-w-2xl flex-col">
          <DialogHeader>
            <DialogTitle>简历初筛提示词 · v{prompt?.version ?? '—'}</DialogTitle>
          </DialogHeader>
          <Textarea
            aria-label="简历初筛提示词"
            value={promptDraft}
            onChange={(event) => setPromptDraft(event.target.value)}
            className="min-h-80 flex-1 resize-none overflow-y-auto font-mono text-xs leading-5"
          />
          <DialogFooter>
            <Button variant="outline" onClick={() => setPromptOpen(false)}>
              取消
            </Button>
            <Button disabled={busy || !promptDraft.trim()} onClick={() => void savePrompt()}>
              保存新版本
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  )
}
