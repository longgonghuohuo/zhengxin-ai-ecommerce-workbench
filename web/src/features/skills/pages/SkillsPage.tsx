import { useEffect, useMemo, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  AlertCircle,
  BookCopy,
  Boxes,
  Download,
  FileCode2,
  FileJson2,
  FileText,
  Package,
  PencilLine,
  Plus,
  RefreshCw,
  Save,
  Search,
  Trash2,
} from 'lucide-react'
import { toast } from 'sonner'
import { PageContainer } from '@/components/layout'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Checkbox } from '@/components/ui/checkbox'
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
import { ScrollArea } from '@/components/ui/scroll-area'
import { Skeleton } from '@/components/ui/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Textarea } from '@/components/ui/textarea'
import {
  createSkillReference,
  createSkillResource,
  createSkillScript,
  createSkillTemplate,
  deleteSkill,
  getGlobalConstraint,
  getSkillDetail,
  getSkillList,
  getSkillReference,
  getSkillResource,
  getSkillScript,
  getSkillTemplate,
  getSkillTools,
  packageSkill,
  saveGlobalConstraint,
  saveSkill,
  saveSkillReference,
  saveSkillResource,
  saveSkillScript,
  saveSkillTemplate,
} from '../api'
import type {
  SkillDetail,
  SkillFileCreateResponse,
  SkillFileKind,
  SkillGlobalConstraintResponse,
  SkillTool,
} from '../types'

const FALLBACK_TOOLS: SkillTool[] = [
  { key: 'copilot', label: 'Copilot' },
  { key: 'claude', label: 'Claude' },
  { key: 'cursor', label: 'Cursor' },
  { key: 'trae', label: 'Trae' },
  { key: 'codex', label: 'Codex' },
]

const TOOL_DIR_MAP: Record<string, string> = {
  copilot: '.aone_copilot',
  claude: '.claude',
  cursor: '.cursor',
  trae: '.trae',
  codex: '.codex',
}

const QUICK_BLOCKS = [
  { label: '标题', content: '\n# Skill Title\n' },
  { label: 'Instructions', content: '\n## Instructions\n- 描述技能要做什么、如何做。\n' },
  { label: 'Examples', content: '\n## Examples\n- 输入: ...\n- 输出: ...\n' },
  { label: 'Guidelines', content: '\n## Guidelines\n- 约束、质量标准与注意事项。\n' },
  { label: 'Output', content: '\n## Output Format\n1. ...\n2. ...\n' },
  { label: '模板引用', content: '\n需要结构时参考 templates/your-template.md。\n' },
  { label: '参考引用', content: '\n如需规范/术语，参考 references/your-reference.md。\n' },
  { label: '脚本调用', content: '\n如需自动化，执行 scripts/your-script.py "{输入}"。\n' },
]

const FULL_TEMPLATE = `# Skill Title

## Instructions
- 说明目标、输入、输出与步骤。

## Examples
- 输入: ...
- 输出: ...

## Guidelines
- 约束、格式与质量标准。
`


const FILE_KIND_CONFIG: Record<
  SkillFileKind,
  {
    label: string
    icon: typeof FileCode2
    tabLabel: string
    pathLabel: string
    defaultSnippet: (fileName: string) => string
  }
> = {
  script: {
    label: '脚本',
    icon: FileCode2,
    tabLabel: '脚本',
    pathLabel: 'scripts/',
    defaultSnippet: (fileName) => `\n如需自动化执行，请调用 scripts/${fileName}。\n`,
  },
  resource: {
    label: '资源',
    icon: BookCopy,
    tabLabel: '资源',
    pathLabel: 'resources/',
    defaultSnippet: (fileName) => `\n补充背景资料可参考 resources/${fileName}。\n`,
  },
  reference: {
    label: '参考',
    icon: FileText,
    tabLabel: '参考',
    pathLabel: 'references/',
    defaultSnippet: (fileName) => `\n执行时请遵循 references/${fileName}。\n`,
  },
  template: {
    label: '模板',
    icon: FileJson2,
    tabLabel: '模板',
    pathLabel: 'templates/',
    defaultSnippet: (fileName) => `\n输出格式请遵循 templates/${fileName}。\n`,
  },
}

interface SkillFormState {
  name: string
  description: string
  allowedTools: string
  context: string
  agent: string
  markdown: string
}

interface CreateSkillState {
  name: string
  description: string
}

interface CreateFileState {
  fileName: string
  scriptType: 'py' | 'js' | 'sh'
}

interface FileEditorState {
  open: boolean
  kind: SkillFileKind
  fileName: string
  content: string
  loading: boolean
}

interface GlobalConstraintState {
  open: boolean
  content: string
  exists: boolean
  syncTools: string[]
}

const createEmptySkillForm = (): SkillFormState => ({
  name: '',
  description: '',
  allowedTools: '',
  context: '',
  agent: '',
  markdown: '',
})

const getErrorMessage = (error: unknown, fallback: string) => {
  if (error instanceof Error && error.message) {
    return error.message
  }
  return fallback
}

const normalizeSkillForm = (detail: SkillDetail): SkillFormState => ({
  name: detail.meta.name || detail.skill,
  description: detail.meta.description || '',
  allowedTools: detail.meta.allowedTools || '',
  context: detail.meta.context || '',
  agent: detail.meta.agent || '',
  markdown: detail.markdown || '',
})

const appendBlock = (source: string, block: string) => {
  if (!source.trim()) {
    return block.trimStart()
  }
  return `${source.trimEnd()}\n${block.trimStart()}`
}

const parseFilenameFromDisposition = (header?: string | null) => {
  if (!header) {
    return ''
  }
  const match = header.match(/filename="?([^"]+)"?/)
  return match?.[1] || ''
}

export function SkillsPage() {
  const queryClient = useQueryClient()

  const [activeTool, setActiveTool] = useState('')
  const [activeSkill, setActiveSkill] = useState('')
  const [skillFilter, setSkillFilter] = useState('')
  const [activeTab, setActiveTab] = useState<SkillFileKind | 'config'>('config')
  const [syncSkillTools, setSyncSkillTools] = useState<string[]>([])
  const [skillForm, setSkillForm] = useState<SkillFormState>(createEmptySkillForm())
  const [createSkillOpen, setCreateSkillOpen] = useState(false)
  const [createSkillState, setCreateSkillState] = useState<CreateSkillState>({
    name: '',
    description: '',
  })
  const [createFileKind, setCreateFileKind] = useState<SkillFileKind>('script')
  const [createFileOpen, setCreateFileOpen] = useState(false)
  const [createFileState, setCreateFileState] = useState<CreateFileState>({
    fileName: '',
    scriptType: 'py',
  })
  const [editorState, setEditorState] = useState<FileEditorState>({
    open: false,
    kind: 'script',
    fileName: '',
    content: '',
    loading: false,
  })
  const [deleteOpen, setDeleteOpen] = useState(false)
  const [globalConstraintState, setGlobalConstraintState] = useState<GlobalConstraintState>({
    open: false,
    content: '',
    exists: false,
    syncTools: [],
  })

  const toolsQuery = useQuery({
    queryKey: ['skills', 'tools'],
    queryFn: getSkillTools,
    staleTime: 5 * 60 * 1000,
  })

  const tools = toolsQuery.data?.length ? toolsQuery.data : FALLBACK_TOOLS

  useEffect(() => {
    if (activeTool) {
      return
    }
    if (!tools.length) {
      return
    }
    const preferred = tools.find((item) => item.key === 'claude')
    setActiveTool(preferred?.key || tools[0].key)
  }, [activeTool, tools])

  const skillListQuery = useQuery({
    queryKey: ['skills', 'list', activeTool],
    queryFn: () => getSkillList(activeTool),
    enabled: Boolean(activeTool),
  })

  const filteredSkills = useMemo(() => {
    const keyword = skillFilter.trim().toLowerCase()
    const source = skillListQuery.data || []
    if (!keyword) {
      return source
    }
    return source.filter((item) => item.toLowerCase().includes(keyword))
  }, [skillFilter, skillListQuery.data])

  useEffect(() => {
    const currentSkills = skillListQuery.data || []
    if (currentSkills.length === 0) {
      setActiveSkill('')
      setSkillForm(createEmptySkillForm())
      return
    }
    if (!activeSkill || !currentSkills.includes(activeSkill)) {
      setActiveSkill(currentSkills[0])
    }
  }, [activeSkill, skillListQuery.data])

  const skillDetailQuery = useQuery({
    queryKey: ['skills', 'detail', activeTool, activeSkill],
    queryFn: () => getSkillDetail(activeTool, activeSkill),
    enabled: Boolean(activeTool && activeSkill),
  })

  useEffect(() => {
    if (!skillDetailQuery.data) {
      return
    }
    setSkillForm(normalizeSkillForm(skillDetailQuery.data))
    setSyncSkillTools([])
  }, [skillDetailQuery.data])

  const globalConstraintQuery = useQuery({
    queryKey: ['skills', 'global-constraint', activeTool],
    queryFn: () => getGlobalConstraint(activeTool),
    enabled: Boolean(activeTool),
  })

  const invalidateSkillState = async (tool: string, skill?: string) => {
    await queryClient.invalidateQueries({ queryKey: ['skills', 'list', tool] })
    await queryClient.invalidateQueries({ queryKey: ['skills', 'global-constraint', tool] })
    if (skill) {
      await queryClient.invalidateQueries({ queryKey: ['skills', 'detail', tool, skill] })
    } else {
      await queryClient.invalidateQueries({ queryKey: ['skills', 'detail', tool] })
    }
  }

  const saveSkillMutation = useMutation({
    mutationFn: saveSkill,
    onSuccess: async () => {
      toast.success('技能保存成功')
      await invalidateSkillState(activeTool, activeSkill)
      setSyncSkillTools([])
    },
    onError: (error) => {
      toast.error(getErrorMessage(error, '技能保存失败'))
    },
  })

  const deleteSkillMutation = useMutation({
    mutationFn: async () => deleteSkill(activeTool, activeSkill),
    onSuccess: async () => {
      toast.success('技能删除成功')
      setDeleteOpen(false)
      const currentSkills = skillListQuery.data || []
      const nextSkill = currentSkills.find((item) => item !== activeSkill) || ''
      setActiveSkill(nextSkill)
      await invalidateSkillState(activeTool)
    },
    onError: (error) => {
      toast.error(getErrorMessage(error, '技能删除失败'))
    },
  })

  const saveGlobalConstraintMutation = useMutation({
    mutationFn: saveGlobalConstraint,
    onSuccess: async () => {
      toast.success('全局约束保存成功')
      setGlobalConstraintState((prev) => ({ ...prev, open: false }))
      await queryClient.invalidateQueries({ queryKey: ['skills', 'global-constraint', activeTool] })
    },
    onError: (error) => {
      toast.error(getErrorMessage(error, '全局约束保存失败'))
    },
  })

  const saveFileMutation = useMutation({
    mutationFn: async (payload: FileEditorState) => {
      const data = {
        tool: activeTool,
        skill: activeSkill,
        fileName: payload.fileName,
        content: payload.content,
      }

      switch (payload.kind) {
        case 'script':
          await saveSkillScript(data)
          break
        case 'resource':
          await saveSkillResource(data)
          break
        case 'reference':
          await saveSkillReference(data)
          break
        case 'template':
          await saveSkillTemplate(data)
          break
        default:
          break
      }
    },
    onSuccess: async () => {
      toast.success('文件保存成功')
      setEditorState((prev) => ({ ...prev, open: false }))
      await invalidateSkillState(activeTool, activeSkill)
    },
    onError: (error) => {
      toast.error(getErrorMessage(error, '文件保存失败'))
    },
  })

  const currentDetail = skillDetailQuery.data

  const openGlobalConstraintDialog = () => {
    const response: SkillGlobalConstraintResponse | undefined = globalConstraintQuery.data
    setGlobalConstraintState({
      open: true,
      content: response?.content || '',
      exists: Boolean(response?.exists),
      syncTools: [],
    })
  }

  const handleSaveSkill = () => {
    if (!activeTool || !activeSkill) {
      toast.warning('请先选择一个技能')
      return
    }
    if (!skillForm.markdown.trim()) {
      toast.warning('Markdown 内容不能为空')
      return
    }
    if (!skillForm.name.trim()) {
      toast.warning('技能名称不能为空')
      return
    }

    saveSkillMutation.mutate({
      tool: activeTool,
      skill: activeSkill,
      markdown: skillForm.markdown,
      meta: {
        name: skillForm.name.trim(),
        description: skillForm.description.trim(),
        allowedTools: skillForm.allowedTools.trim(),
        context: skillForm.context.trim(),
        agent: skillForm.agent.trim(),
      },
      syncTools: syncSkillTools,
    })
  }

  const handleCreateSkill = async () => {
    const name = createSkillState.name.trim()
    if (!name) {
      toast.warning('请输入技能目录名')
      return
    }
    if (!/^[a-z0-9-]+$/.test(name)) {
      toast.warning('技能目录名仅支持小写字母、数字和连字符')
      return
    }

    try {
      await saveSkill({
        tool: activeTool,
        skill: name,
        meta: {
          name,
          description: createSkillState.description.trim(),
          allowedTools: '',
          context: '',
          agent: '',
        },
        markdown: FULL_TEMPLATE,
      })
      toast.success('技能创建成功')
      setCreateSkillOpen(false)
      setCreateSkillState({ name: '', description: '' })
      await invalidateSkillState(activeTool, name)
      setActiveSkill(name)
    } catch (error) {
      toast.error(getErrorMessage(error, '技能创建失败'))
    }
  }

  const handleCreateFile = async () => {
    if (!activeSkill) {
      toast.warning('请先选择技能')
      return
    }
    if (!createFileState.fileName.trim()) {
      toast.warning('请输入文件名')
      return
    }

    try {
      let response: SkillFileCreateResponse
      if (createFileKind === 'script') {
        response = await createSkillScript({
          tool: activeTool,
          skill: activeSkill,
          fileName: createFileState.fileName.trim(),
          scriptType: createFileState.scriptType,
        })
      } else if (createFileKind === 'resource') {
        response = await createSkillResource({
          tool: activeTool,
          skill: activeSkill,
          fileName: createFileState.fileName.trim(),
        })
      } else if (createFileKind === 'reference') {
        response = await createSkillReference({
          tool: activeTool,
          skill: activeSkill,
          fileName: createFileState.fileName.trim(),
        })
      } else {
        response = await createSkillTemplate({
          tool: activeTool,
          skill: activeSkill,
          fileName: createFileState.fileName.trim(),
        })
      }

      toast.success(`${FILE_KIND_CONFIG[createFileKind].label}创建成功`)
      setCreateFileOpen(false)
      setCreateFileState({ fileName: '', scriptType: 'py' })
      await invalidateSkillState(activeTool, activeSkill)
      setEditorState({
        open: true,
        kind: createFileKind,
        fileName: response.fileName,
        content: response.content,
        loading: false,
      })
    } catch (error) {
      toast.error(getErrorMessage(error, `${FILE_KIND_CONFIG[createFileKind].label}创建失败`))
    }
  }

  const openEditor = async (kind: SkillFileKind, fileName: string) => {
    setEditorState({
      open: true,
      kind,
      fileName,
      content: '',
      loading: true,
    })
    try {
      const payload = {
        tool: activeTool,
        skill: activeSkill,
        fileName,
      }
      const content =
        kind === 'script'
          ? await getSkillScript(payload)
          : kind === 'resource'
            ? await getSkillResource(payload)
            : kind === 'reference'
              ? await getSkillReference(payload)
              : await getSkillTemplate(payload)

      setEditorState({
        open: true,
        kind,
        fileName,
        content,
        loading: false,
      })
    } catch (error) {
      toast.error(getErrorMessage(error, '读取文件失败'))
      setEditorState((prev) => ({ ...prev, loading: false }))
    }
  }

  const handlePackageSkill = async () => {
    if (!activeTool || !activeSkill) {
      toast.warning('请先选择技能')
      return
    }

    try {
      const response = await packageSkill(activeTool, activeSkill)
      const blob = response.data
      const url = window.URL.createObjectURL(blob)
      const anchor = document.createElement('a')
      anchor.href = url
      anchor.download =
        parseFilenameFromDisposition(response.headers['content-disposition']) ||
        `${activeSkill}.zip`
      document.body.appendChild(anchor)
      anchor.click()
      anchor.remove()
      window.URL.revokeObjectURL(url)
      toast.success('技能包已开始下载')
    } catch (error) {
      toast.error(getErrorMessage(error, '技能打包失败'))
    }
  }

  const toggleToolSelection = (
    value: string,
    current: string[],
    setter: (value: string[]) => void
  ) => {
    if (current.includes(value)) {
      setter(current.filter((item) => item !== value))
      return
    }
    setter([...current, value])
  }

  const renderFileTab = (kind: SkillFileKind, files: string[]) => {
    const config = FILE_KIND_CONFIG[kind]
    const Icon = config.icon

    return (
      <TabsContent value={kind} className="space-y-4">
        <div className="flex items-center justify-between">
          <div>
            <p className="text-sm font-medium">{config.label}文件</p>
            <p className="text-xs text-muted-foreground">路径：{config.pathLabel}</p>
          </div>
          <Button
            variant="outline"
            size="sm"
            onClick={() => {
              setCreateFileKind(kind)
              setCreateFileOpen(true)
            }}
            disabled={!activeSkill}
          >
            <Plus className="mr-2 h-4 w-4" />
            新建{config.label}
          </Button>
        </div>

        {files.length === 0 ? (
          <Card className="border-dashed">
            <CardContent className="py-10 text-center text-sm text-muted-foreground">
              暂无{config.label}文件
            </CardContent>
          </Card>
        ) : (
          <div className="grid gap-3">
            {files.map((file) => (
              <Card key={file}>
                <CardContent className="flex items-center justify-between py-4">
                  <div className="flex items-center gap-3">
                    <div className="rounded-md bg-muted p-2">
                      <Icon className="h-4 w-4" />
                    </div>
                    <div>
                      <p className="text-sm font-medium">{file}</p>
                      <p className="text-xs text-muted-foreground">
                        {config.pathLabel}
                        {file}
                      </p>
                    </div>
                  </div>
                  <div className="flex items-center gap-2">
                    <Button variant="ghost" size="sm" onClick={() => openEditor(kind, file)}>
                      <PencilLine className="mr-2 h-4 w-4" />
                      编辑
                    </Button>
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() =>
                        setSkillForm((prev) => ({
                          ...prev,
                          markdown: appendBlock(prev.markdown, config.defaultSnippet(file)),
                        }))
                      }
                    >
                      <Plus className="mr-2 h-4 w-4" />
                      插入引用
                    </Button>
                  </div>
                </CardContent>
              </Card>
            ))}
          </div>
        )}
      </TabsContent>
    )
  }

  const toolPath = activeTool ? `${TOOL_DIR_MAP[activeTool] || `.${activeTool}`}/skills` : 'skills'
  const globalConstraintPath = `${toolPath}/README.md`
  const isInitialLoading = toolsQuery.isLoading && !toolsQuery.data
  const isSkillDetailLoading = skillDetailQuery.isLoading

  return (
    <PageContainer
      title="技能库"
      description="管理系统级 Skills，补齐 Codex/Claude/Cursor 等工具可直接读取的技能目录能力。"
      actions={
        <div className="flex items-center gap-2">
          <Button
            variant="outline"
            onClick={() => {
              queryClient.invalidateQueries({ queryKey: ['skills'] })
            }}
          >
            <RefreshCw className="mr-2 h-4 w-4" />
            刷新
          </Button>
          <Button onClick={() => setCreateSkillOpen(true)} disabled={!activeTool}>
            <Plus className="mr-2 h-4 w-4" />
            新建技能
          </Button>
        </div>
      }
    >
      <div className="grid gap-6 lg:grid-cols-[300px_minmax(0,1fr)]">
        <div className="space-y-4">
          <Card>
            <CardHeader className="pb-4">
              <CardTitle className="text-base">AI 工具</CardTitle>
              <CardDescription>同一份技能可按需同步到不同工具目录</CardDescription>
            </CardHeader>
            <CardContent>
              {isInitialLoading ? (
                <div className="grid gap-2">
                  <Skeleton className="h-10 w-full" />
                  <Skeleton className="h-10 w-full" />
                  <Skeleton className="h-10 w-full" />
                </div>
              ) : (
                <div className="grid gap-2">
                  {tools.map((tool) => (
                    <button
                      key={tool.key}
                      type="button"
                      className={`flex items-center justify-between rounded-lg border px-3 py-2 text-left text-sm transition-colors ${
                        activeTool === tool.key
                          ? 'border-primary bg-primary/5 text-primary'
                          : 'border-border hover:bg-muted'
                      }`}
                      onClick={() => setActiveTool(tool.key)}
                    >
                      <span>{tool.label}</span>
                      {activeTool === tool.key ? <Badge>当前</Badge> : null}
                    </button>
                  ))}
                </div>
              )}
            </CardContent>
          </Card>

          <Card>
            <CardHeader className="pb-4">
              <CardTitle className="text-base">全局约束</CardTitle>
              <CardDescription>{globalConstraintPath}</CardDescription>
            </CardHeader>
            <CardContent className="space-y-3">
              <div className="rounded-lg border bg-muted/40 p-3 text-xs text-muted-foreground">
                {globalConstraintQuery.data?.exists
                  ? '已存在工具级 README 约束文件。'
                  : '当前使用默认全局约束模板。'}
              </div>
              <Button
                className="w-full"
                variant="outline"
                onClick={openGlobalConstraintDialog}
                disabled={!activeTool}
              >
                <PencilLine className="mr-2 h-4 w-4" />
                编辑全局约束
              </Button>
            </CardContent>
          </Card>

          <Card className="min-h-[520px]">
            <CardHeader className="pb-4">
              <CardTitle className="text-base">技能列表</CardTitle>
              <CardDescription>{toolPath}</CardDescription>
            </CardHeader>
            <CardContent className="space-y-3">
              <div className="relative">
                <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
                <Input
                  value={skillFilter}
                  onChange={(event) => setSkillFilter(event.target.value)}
                  placeholder="搜索技能目录"
                  className="pl-9"
                />
              </div>

              <ScrollArea className="h-[420px] pr-3">
                <div className="space-y-2">
                  {skillListQuery.isLoading ? (
                    <>
                      <Skeleton className="h-12 w-full" />
                      <Skeleton className="h-12 w-full" />
                      <Skeleton className="h-12 w-full" />
                    </>
                  ) : filteredSkills.length === 0 ? (
                    <Card className="border-dashed">
                      <CardContent className="py-10 text-center text-sm text-muted-foreground">
                        暂无技能
                      </CardContent>
                    </Card>
                  ) : (
                    filteredSkills.map((skill) => (
                      <button
                        key={skill}
                        type="button"
                        className={`w-full rounded-lg border px-3 py-3 text-left transition-colors ${
                          activeSkill === skill
                            ? 'border-primary bg-primary/5'
                            : 'border-border hover:bg-muted'
                        }`}
                        onClick={() => setActiveSkill(skill)}
                      >
                        <div className="flex items-center justify-between gap-3">
                          <div className="min-w-0">
                            <p className="truncate text-sm font-medium">{skill}</p>
                            <p className="truncate text-xs text-muted-foreground">/{skill}</p>
                          </div>
                          {activeSkill === skill ? <Badge variant="outline">已选中</Badge> : null}
                        </div>
                      </button>
                    ))
                  )}
                </div>
              </ScrollArea>
            </CardContent>
          </Card>
        </div>

        <div className="space-y-4">
          {!activeSkill ? (
            <Card className="min-h-[760px] border-dashed">
              <CardContent className="flex h-full min-h-[760px] flex-col items-center justify-center gap-3 text-center">
                <Boxes className="h-10 w-10 text-muted-foreground" />
                <div>
                  <p className="text-base font-medium">请选择或新建一个技能</p>
                  <p className="text-sm text-muted-foreground">
                    当前系统还没有完整迁移的 system skills，现在已经补上对应前后端能力。
                  </p>
                </div>
              </CardContent>
            </Card>
          ) : (
            <Card className="min-h-[760px]">
              <CardHeader className="gap-3 border-b">
                <div className="flex flex-col gap-3 lg:flex-row lg:items-start lg:justify-between">
                  <div className="space-y-2">
                    <div className="flex items-center gap-2">
                      <CardTitle className="text-xl">{activeSkill}</CardTitle>
                      <Badge variant="outline">Skill</Badge>
                      <Badge variant="secondary">{activeTool}</Badge>
                    </div>
                    <CardDescription>
                      目录路径：{toolPath}/{activeSkill}
                    </CardDescription>
                  </div>
                  <div className="flex flex-wrap items-center gap-2">
                    <Button variant="outline" onClick={handlePackageSkill}>
                      <Package className="mr-2 h-4 w-4" />
                      打包
                    </Button>
                    <Button variant="outline" onClick={() => setDeleteOpen(true)}>
                      <Trash2 className="mr-2 h-4 w-4" />
                      删除
                    </Button>
                    <Button onClick={handleSaveSkill} disabled={saveSkillMutation.isPending}>
                      <Save className="mr-2 h-4 w-4" />
                      保存配置
                    </Button>
                  </div>
                </div>

                <Alert>
                  <AlertCircle className="h-4 w-4" />
                  <AlertTitle>迁移说明</AlertTitle>
                  <AlertDescription>
                    这里管理的是源项目 `system/skills` 那套目录式技能能力，和 `Agent`
                    模块里数据库型技能不是同一套。
                  </AlertDescription>
                </Alert>
              </CardHeader>

              <CardContent className="pt-6">
                {isSkillDetailLoading ? (
                  <div className="space-y-4">
                    <Skeleton className="h-12 w-full" />
                    <Skeleton className="h-72 w-full" />
                    <Skeleton className="h-32 w-full" />
                  </div>
                ) : (
                  <Tabs
                    value={activeTab}
                    onValueChange={(value) => setActiveTab(value as SkillFileKind | 'config')}
                  >
                    <TabsList className="mb-6 grid w-full grid-cols-5">
                      <TabsTrigger value="config">技能配置</TabsTrigger>
                      <TabsTrigger value="script">{FILE_KIND_CONFIG.script.tabLabel}</TabsTrigger>
                      <TabsTrigger value="resource">
                        {FILE_KIND_CONFIG.resource.tabLabel}
                      </TabsTrigger>
                      <TabsTrigger value="reference">
                        {FILE_KIND_CONFIG.reference.tabLabel}
                      </TabsTrigger>
                      <TabsTrigger value="template">
                        {FILE_KIND_CONFIG.template.tabLabel}
                      </TabsTrigger>
                    </TabsList>

                    <TabsContent value="config" className="space-y-6">
                      <div className="grid gap-4 xl:grid-cols-2">
                        <div className="space-y-2">
                          <Label htmlFor="skill-name">目录名</Label>
                          <Input
                            id="skill-name"
                            value={skillForm.name}
                            disabled
                            placeholder="建议使用 kebab-case"
                          />
                          <p className="text-xs text-muted-foreground">
                            当前版本保留目录式技能语义，重命名目录请通过新建技能迁移内容。
                          </p>
                        </div>
                        <div className="space-y-2">
                          <Label htmlFor="skill-description">Description</Label>
                          <Input
                            id="skill-description"
                            value={skillForm.description}
                            onChange={(event) =>
                              setSkillForm((prev) => ({ ...prev, description: event.target.value }))
                            }
                            placeholder="描述触发场景、关键词与适用范围"
                          />
                        </div>
                        <div className="space-y-2">
                          <Label htmlFor="skill-allowed-tools">Allowed Tools</Label>
                          <Input
                            id="skill-allowed-tools"
                            value={skillForm.allowedTools}
                            onChange={(event) =>
                              setSkillForm((prev) => ({
                                ...prev,
                                allowedTools: event.target.value,
                              }))
                            }
                            placeholder="例如：Bash(gh *), Read, Write"
                          />
                        </div>
                        <div className="space-y-2">
                          <Label htmlFor="skill-context">Context</Label>
                          <Input
                            id="skill-context"
                            value={skillForm.context}
                            onChange={(event) =>
                              setSkillForm((prev) => ({ ...prev, context: event.target.value }))
                            }
                            placeholder="例如：fork"
                          />
                        </div>
                        <div className="space-y-2 xl:col-span-2">
                          <Label htmlFor="skill-agent">Agent</Label>
                          <Input
                            id="skill-agent"
                            value={skillForm.agent}
                            onChange={(event) =>
                              setSkillForm((prev) => ({ ...prev, agent: event.target.value }))
                            }
                            placeholder="例如：Build / Explore"
                          />
                        </div>
                      </div>

                      <div className="space-y-3">
                        <div className="flex flex-wrap items-center gap-2">
                          {QUICK_BLOCKS.map((block) => (
                            <Button
                              key={block.label}
                              variant="outline"
                              size="sm"
                              onClick={() =>
                                setSkillForm((prev) => ({
                                  ...prev,
                                  markdown: appendBlock(prev.markdown, block.content),
                                }))
                              }
                            >
                              {block.label}
                            </Button>
                          ))}
                          <Button
                            variant="secondary"
                            size="sm"
                            onClick={() =>
                              setSkillForm((prev) => ({
                                ...prev,
                                markdown: prev.markdown.trim()
                                  ? appendBlock(prev.markdown, FULL_TEMPLATE)
                                  : FULL_TEMPLATE,
                              }))
                            }
                          >
                            插入完整模板
                          </Button>
                        </div>
                        <div className="space-y-2">
                          <Label htmlFor="skill-markdown">Markdown 内容</Label>
                          <Textarea
                            id="skill-markdown"
                            value={skillForm.markdown}
                            onChange={(event) =>
                              setSkillForm((prev) => ({ ...prev, markdown: event.target.value }))
                            }
                            className="min-h-[420px] font-mono text-sm"
                            placeholder="建议结构：Instructions / Examples / Guidelines。"
                          />
                          <p className="text-xs text-muted-foreground">
                            正文可保持精简，把大段规范拆到 templates、references、resources、scripts
                            中再按需引用。
                          </p>
                        </div>
                      </div>

                      <div className="rounded-lg border p-4">
                        <div className="mb-3 flex items-center gap-2">
                          <Download className="h-4 w-4" />
                          <p className="text-sm font-medium">保存时同步到其他工具</p>
                        </div>
                        <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-4">
                          {tools
                            .filter((tool) => tool.key !== activeTool)
                            .map((tool) => (
                              <label key={tool.key} className="flex items-center gap-2 text-sm">
                                <Checkbox
                                  checked={syncSkillTools.includes(tool.key)}
                                  onCheckedChange={() =>
                                    toggleToolSelection(tool.key, syncSkillTools, setSyncSkillTools)
                                  }
                                />
                                <span>{tool.label}</span>
                              </label>
                            ))}
                        </div>
                      </div>
                    </TabsContent>

                    {renderFileTab('script', currentDetail?.scripts || [])}
                    {renderFileTab('resource', currentDetail?.resources || [])}
                    {renderFileTab('reference', currentDetail?.references || [])}
                    {renderFileTab('template', currentDetail?.templates || [])}
                  </Tabs>
                )}
              </CardContent>
            </Card>
          )}
        </div>
      </div>

      <Dialog open={createSkillOpen} onOpenChange={setCreateSkillOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>新建技能</DialogTitle>
            <DialogDescription>会在 {toolPath} 下创建新的技能目录和 `SKILL.md`。</DialogDescription>
          </DialogHeader>
          <div className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="new-skill-name">目录名</Label>
              <Input
                id="new-skill-name"
                value={createSkillState.name}
                onChange={(event) =>
                  setCreateSkillState((prev) => ({ ...prev, name: event.target.value }))
                }
                placeholder="例如：code-comment-expert"
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="new-skill-description">描述</Label>
              <Textarea
                id="new-skill-description"
                value={createSkillState.description}
                onChange={(event) =>
                  setCreateSkillState((prev) => ({ ...prev, description: event.target.value }))
                }
                placeholder="简述使用时机、关键词与输出目标"
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setCreateSkillOpen(false)}>
              取消
            </Button>
            <Button onClick={handleCreateSkill}>创建</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <Dialog open={createFileOpen} onOpenChange={setCreateFileOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>新建{FILE_KIND_CONFIG[createFileKind].label}</DialogTitle>
            <DialogDescription>
              将在 {toolPath}/{activeSkill}/{FILE_KIND_CONFIG[createFileKind].pathLabel}{' '}
              下创建文件。
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4">
            {createFileKind === 'script' ? (
              <div className="space-y-2">
                <Label>脚本类型</Label>
                <div className="grid grid-cols-3 gap-2">
                  {(['py', 'js', 'sh'] as const).map((type) => (
                    <Button
                      key={type}
                      type="button"
                      variant={createFileState.scriptType === type ? 'default' : 'outline'}
                      onClick={() => setCreateFileState((prev) => ({ ...prev, scriptType: type }))}
                    >
                      {type}
                    </Button>
                  ))}
                </div>
              </div>
            ) : null}
            <div className="space-y-2">
              <Label htmlFor="new-file-name">文件名</Label>
              <Input
                id="new-file-name"
                value={createFileState.fileName}
                onChange={(event) =>
                  setCreateFileState((prev) => ({ ...prev, fileName: event.target.value }))
                }
                placeholder={createFileKind === 'script' ? '例如：lint' : '例如：glossary'}
              />
              <p className="text-xs text-muted-foreground">
                {createFileKind === 'script'
                  ? '无需扩展名，系统会按类型自动补全。'
                  : '无需扩展名，系统会自动补全 .md。'}
              </p>
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setCreateFileOpen(false)}>
              取消
            </Button>
            <Button onClick={handleCreateFile}>创建</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <Dialog
        open={editorState.open}
        onOpenChange={(open) => setEditorState((prev) => ({ ...prev, open }))}
      >
        <DialogContent className="max-w-5xl">
          <DialogHeader>
            <DialogTitle>编辑{FILE_KIND_CONFIG[editorState.kind].label}</DialogTitle>
            <DialogDescription>
              {toolPath}/{activeSkill}/{FILE_KIND_CONFIG[editorState.kind].pathLabel}
              {editorState.fileName}
            </DialogDescription>
          </DialogHeader>
          {editorState.loading ? (
            <div className="space-y-4">
              <Skeleton className="h-10 w-full" />
              <Skeleton className="h-[420px] w-full" />
            </div>
          ) : (
            <Textarea
              value={editorState.content}
              onChange={(event) =>
                setEditorState((prev) => ({ ...prev, content: event.target.value }))
              }
              className="min-h-[480px] font-mono text-sm"
            />
          )}
          <DialogFooter>
            <Button
              variant="outline"
              onClick={() => setEditorState((prev) => ({ ...prev, open: false }))}
            >
              取消
            </Button>
            <Button
              onClick={() => saveFileMutation.mutate(editorState)}
              disabled={editorState.loading || saveFileMutation.isPending}
            >
              <Save className="mr-2 h-4 w-4" />
              保存文件
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <Dialog
        open={globalConstraintState.open}
        onOpenChange={(open) => setGlobalConstraintState((prev) => ({ ...prev, open }))}
      >
        <DialogContent className="max-w-4xl">
          <DialogHeader>
            <DialogTitle>编辑全局约束</DialogTitle>
            <DialogDescription>{globalConstraintPath}</DialogDescription>
          </DialogHeader>
          <div className="space-y-4">
            <div className="rounded-lg border bg-muted/40 p-3 text-xs text-muted-foreground">
              {globalConstraintState.exists
                ? '当前工具目录已有 README.md 约束文件。'
                : '当前显示的是默认模板，保存后才会真正写入 README.md。'}
            </div>
            <Textarea
              value={globalConstraintState.content}
              onChange={(event) =>
                setGlobalConstraintState((prev) => ({ ...prev, content: event.target.value }))
              }
              className="min-h-[360px] font-mono text-sm"
            />
            <div className="space-y-2">
              <p className="text-sm font-medium">同步到其他工具</p>
              <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-4">
                {tools
                  .filter((tool) => tool.key !== activeTool)
                  .map((tool) => (
                    <label key={tool.key} className="flex items-center gap-2 text-sm">
                      <Checkbox
                        checked={globalConstraintState.syncTools.includes(tool.key)}
                        onCheckedChange={() =>
                          toggleToolSelection(tool.key, globalConstraintState.syncTools, (value) =>
                            setGlobalConstraintState((prev) => ({ ...prev, syncTools: value }))
                          )
                        }
                      />
                      <span>{tool.label}</span>
                    </label>
                  ))}
              </div>
            </div>
          </div>
          <DialogFooter>
            <Button
              variant="outline"
              onClick={() => setGlobalConstraintState((prev) => ({ ...prev, open: false }))}
            >
              取消
            </Button>
            <Button
              onClick={() =>
                saveGlobalConstraintMutation.mutate({
                  tool: activeTool,
                  content: globalConstraintState.content,
                  syncTools: globalConstraintState.syncTools,
                })
              }
            >
              保存全局约束
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <AlertDialog open={deleteOpen} onOpenChange={setDeleteOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>确认删除技能</AlertDialogTitle>
            <AlertDialogDescription>
              将删除 `{activeSkill}` 目录及其下的
              `SKILL.md`、脚本、资源、模板等全部文件，此操作不可撤销。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction onClick={() => deleteSkillMutation.mutate()}>
              确认删除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </PageContainer>
  )
}
