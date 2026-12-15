import { useEffect, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ArrowLeft, Loader2, Lock, Save, Users } from 'lucide-react'
import { toast } from 'sonner'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
import { SkillFilesEditor } from '../components/skill-files-editor'
import { skillToneStyle } from '../lib/skill-tone'
import { cn } from '@/lib/utils'
import type { AgentSkill, CreateAgentSkillRequest } from '../types'
import {
  createAgentSkill,
  getAgentCategoryList,
  getAgentSkill,
  getAllAgentSkills,
  updateAgentSkill,
} from '../api'

type SkillFormErrors = Partial<Record<'name' | 'description' | 'content', string>>

const createInitialForm = (): CreateAgentSkillRequest => ({
  name: '',
  description: '',
  content: '',
  status: 1,
  visibilityScope: 'private',
  files: [],
  categoryID: 0,
})

export function AgentSkillEditPage() {
  const [searchParams] = useSearchParams()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const rawId = Number(searchParams.get('id'))
  const editId = Number.isFinite(rawId) && rawId > 0 ? rawId : null
  const isCreateMode = editId === null

  const [formData, setFormData] = useState<CreateAgentSkillRequest>(createInitialForm())
  const [formErrors, setFormErrors] = useState<SkillFormErrors>({})
  const [loadedForId, setLoadedForId] = useState<number | null>(null)

  const { data: editingSkill, isLoading: isLoadingSkill, error } = useQuery<AgentSkill>({
    queryKey: ['agentSkill', editId],
    queryFn: () => getAgentSkill(editId as number),
    enabled: editId !== null,
  })

  // 分类目录：与智能体共用；停用分类不列出（已归入停用分类的技能保持原值，不在这里被动改掉）
  const { data: categories = [] } = useQuery({
    queryKey: ['agentCategories', 'enabled'],
    queryFn: () => getAgentCategoryList(false),
    staleTime: 5 * 60 * 1000,
  })

  const { data: allSkills = [] } = useQuery({
    queryKey: ['agentSkillCatalog', 'all'],
    queryFn: getAllAgentSkills,
    select: (response) => (Array.isArray(response) ? response : []),
  })

  // 编辑模式：数据到位后灌表单（只灌一次，避免保存后 refetch 覆盖正在编辑的内容）
  useEffect(() => {
    if (editingSkill && editId !== null && loadedForId !== editId) {
      setFormData({
        name: editingSkill.name,
        description: editingSkill.description || '',
        content: editingSkill.content,
        status: editingSkill.status,
        visibilityScope: editingSkill.visibilityScope === 'private' ? 'private' : 'organization',
        files: editingSkill.files || [],
        categoryID: editingSkill.categoryID ?? 0,
      })
      setLoadedForId(editId)
    }
  }, [editingSkill, editId, loadedForId])

  const invalidate = () => {
    queryClient.invalidateQueries({ queryKey: ['agentSkillList'] })
    queryClient.invalidateQueries({ queryKey: ['agentSkillCatalog', 'all'] })
    queryClient.invalidateQueries({ queryKey: ['agentSkills', 'all'] })
    if (editId !== null) {
      queryClient.invalidateQueries({ queryKey: ['agentSkill', editId] })
    }
  }

  const createMutation = useMutation({
    mutationFn: createAgentSkill,
    onSuccess: (created) => {
      toast.success('技能创建成功')
      invalidate()
      if (created?.ID) {
        navigate(`/agent/skill-detail?id=${created.ID}`, { replace: true })
      } else {
        navigate('/agent/skills', { replace: true })
      }
    },
    onError: (err: unknown) =>
      toast.error(err instanceof Error && err.message ? err.message : '技能创建失败'),
  })

  const updateMutation = useMutation({
    mutationFn: updateAgentSkill,
    onSuccess: () => {
      toast.success('技能保存成功')
      invalidate()
      navigate(`/agent/skill-detail?id=${editId}`)
    },
    onError: (err: unknown) =>
      toast.error(err instanceof Error && err.message ? err.message : '技能保存失败'),
  })

  const isSaving = createMutation.isPending || updateMutation.isPending

  const clearFieldError = (field: keyof SkillFormErrors) => {
    setFormErrors((prev) => {
      if (!prev[field]) return prev
      const next = { ...prev }
      delete next[field]
      return next
    })
  }

  const handleFieldChange = <K extends keyof CreateAgentSkillRequest>(
    field: K,
    value: CreateAgentSkillRequest[K]
  ) => {
    setFormData((prev) => ({ ...prev, [field]: value }))
    clearFieldError(field as keyof SkillFormErrors)
  }

  const validateForm = () => {
    const nextErrors: SkillFormErrors = {}
    const normalizedName = formData.name.trim()
    const normalizedDescription = (formData.description || '').trim()
    const normalizedContent = formData.content.trim()

    if (!normalizedName) {
      nextErrors.name = '请输入技能名称'
    } else if (normalizedName.length > 100) {
      nextErrors.name = '技能名称最多 100 个字符'
    } else {
      const duplicated = allSkills.some(
        (skill) =>
          skill.ID !== editId &&
          skill.name.trim().toLowerCase() === normalizedName.toLowerCase()
      )
      if (duplicated) {
        nextErrors.name = '技能名称已存在，请换一个更明确的标识'
      }
    }

    if (normalizedDescription.length > 500) {
      nextErrors.description = '描述最多 500 个字符'
    }
    if (!normalizedContent) {
      nextErrors.content = '请输入技能内容'
    }

    setFormErrors(nextErrors)
    return Object.keys(nextErrors).length === 0
  }

  const handleSubmit = () => {
    if (!validateForm()) {
      toast.error('请先完善表单中的必填项')
      return
    }

    const payload: CreateAgentSkillRequest = {
      name: formData.name.trim(),
      description: (formData.description || '').trim(),
      content: formData.content.trim(),
      status: formData.status === 0 ? 0 : 1,
      visibilityScope: formData.visibilityScope === 'organization' ? 'organization' : 'private',
      // 只提交有路径的文件行；path 前后空白去掉
      files: (formData.files || [])
        .map((f) => ({ path: f.path.trim(), content: f.content }))
        .filter((f) => f.path.length > 0),
      // 0 = 未分类；表单每次都提交该字段，所以「改成未分类」能真正落库（后端 nil 才是「不更新」）
      categoryID: formData.categoryID ?? 0,
    }

    if (editId !== null) {
      updateMutation.mutate({ id: editId, ...payload })
    } else {
      createMutation.mutate(payload)
    }
  }

  const handleBack = () => {
    if (editId !== null) {
      navigate(`/agent/skill-detail?id=${editId}`)
    } else {
      navigate('/agent/skills')
    }
  }

  if (editId !== null && error) {
    return (
      <div className="flex min-h-dvh w-full flex-col items-center justify-center gap-4 bg-background py-24">
        <p className="text-sm text-muted-foreground">技能不存在或已被删除</p>
        <Button variant="outline" onClick={() => navigate('/agent/skills')}>
          <ArrowLeft className="mr-2 h-4 w-4" />
          返回 Skills 中心
        </Button>
      </div>
    )
  }

  if (editId !== null && (isLoadingSkill || loadedForId !== editId)) {
    return (
      <div className="min-h-dvh w-full space-y-5 bg-background px-6 py-5 md:px-8">
        <Skeleton className="h-9 w-64" />
        <div className="grid gap-5 lg:grid-cols-[340px_minmax(0,1fr)]">
          <Skeleton className="h-[420px] rounded-2xl" />
          <Skeleton className="h-[560px] rounded-2xl" />
        </div>
      </div>
    )
  }

  // blank 脱壳整页：定高 h-dvh，顶栏固定，内容区各列内部滚动(整页不滚)
  return (
    <div className="flex h-dvh w-full flex-col overflow-hidden bg-background">
      {/* 顶栏：返回 + 标题 + 保存 */}
      <div className="flex shrink-0 items-center justify-between gap-4 px-6 py-4 md:px-8">
        <div className="flex min-w-0 items-center gap-3">
          <Button variant="ghost" size="icon" className="h-9 w-9 shrink-0" onClick={handleBack}>
            <ArrowLeft className="h-4 w-4" />
          </Button>
          <div
            className="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl text-sm font-semibold"
            style={skillToneStyle(formData.name || 'skill')}
          >
            {(formData.name || '?').charAt(0).toUpperCase()}
          </div>
          <h1 className="truncate text-lg font-semibold tracking-tight">
            {isCreateMode ? '新建 Skill' : `编辑 · ${editingSkill?.name || ''}`}
          </h1>
        </div>
        <div className="flex shrink-0 items-center gap-2">
          <Button variant="outline" onClick={handleBack} disabled={isSaving}>
            取消
          </Button>
          <Button onClick={handleSubmit} disabled={isSaving}>
            {isSaving ? (
              <Loader2 className="mr-2 h-4 w-4 animate-spin" />
            ) : (
              <Save className="mr-2 h-4 w-4" />
            )}
            {isCreateMode ? '创建技能' : '保存修改'}
          </Button>
        </div>
      </div>

      {/* 内容区：窄屏整体滚动，宽屏两列各自内部滚动 */}
      <div className="grid min-h-0 flex-1 gap-5 overflow-y-auto px-6 pb-5 md:px-8 lg:grid-cols-[340px_minmax(0,1fr)] lg:grid-rows-1 lg:overflow-hidden">
        {/* 左：基础设置 */}
        <div className="space-y-4 lg:min-h-0 lg:overflow-y-auto lg:pr-1">
          <div className="space-y-5 rounded-2xl border border-border/70 bg-background p-5">
            <div className="space-y-2">
              <div className="flex items-center justify-between gap-3">
                <Label htmlFor="skill-name">技能名称</Label>
                <span className="text-xs text-muted-foreground">
                  {formData.name.trim().length}/100
                </span>
              </div>
              <Input
                id="skill-name"
                value={formData.name}
                maxLength={100}
                onChange={(event) => handleFieldChange('name', event.target.value)}
                placeholder="例如：customer-intent-analyzer"
                aria-invalid={Boolean(formErrors.name)}
              />
              {formErrors.name ? (
                <p className="text-xs text-destructive">{formErrors.name}</p>
              ) : null}
            </div>

            <div className="space-y-2">
              <div className="flex items-center justify-between gap-3">
                <Label htmlFor="skill-description">描述</Label>
                <span className="text-xs text-muted-foreground">
                  {(formData.description || '').trim().length}/500
                </span>
              </div>
              <Textarea
                id="skill-description"
                value={formData.description || ''}
                maxLength={500}
                rows={3}
                onChange={(event) => handleFieldChange('description', event.target.value)}
                placeholder="一句话说明技能用途——AI 依据描述判断何时触发该技能"
                className="resize-none"
                aria-invalid={Boolean(formErrors.description)}
              />
              {formErrors.description ? (
                <p className="text-xs text-destructive">{formErrors.description}</p>
              ) : null}
            </div>
          </div>

          <div className="space-y-2 rounded-2xl border border-border/70 bg-background p-5">
            <Label htmlFor="skill-category">一级分类</Label>
            <p className="text-xs text-muted-foreground">
              与智能体共用同一套分类：团队共享技能会出现在对话首页对应分类的货架里，未分类则归入「其他」。
            </p>
            <Select
              value={String(formData.categoryID ?? 0)}
              onValueChange={(value) => handleFieldChange('categoryID', Number(value))}
            >
              <SelectTrigger id="skill-category">
                <SelectValue placeholder="选择分类" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="0">其他（不归类）</SelectItem>
                {categories.map((category) => (
                  <SelectItem key={category.ID} value={String(category.ID)}>
                    {category.icon ? `${category.icon} ` : ''}
                    {category.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          <div className="space-y-3 rounded-2xl border border-border/70 bg-background p-5">
            <Label>可见范围</Label>
            <div className="grid gap-2">
              <button
                type="button"
                onClick={() => handleFieldChange('visibilityScope', 'private')}
                className={cn(
                  'rounded-xl border p-3 text-left transition-colors',
                  formData.visibilityScope !== 'organization'
                    ? 'border-primary bg-primary/5'
                    : 'border-border/60 hover:bg-muted/40'
                )}
              >
                <div className="flex items-center gap-1.5 text-sm font-medium">
                  <Lock className="h-3.5 w-3.5" />
                  个人
                </div>
                <p className="mt-1 text-xs leading-5 text-muted-foreground">
                  仅自己可见，自动在你的所有会话中生效
                </p>
              </button>
              <button
                type="button"
                onClick={() => handleFieldChange('visibilityScope', 'organization')}
                className={cn(
                  'rounded-xl border p-3 text-left transition-colors',
                  formData.visibilityScope === 'organization'
                    ? 'border-primary bg-primary/5'
                    : 'border-border/60 hover:bg-muted/40'
                )}
              >
                <div className="flex items-center gap-1.5 text-sm font-medium">
                  <Users className="h-3.5 w-3.5" />
                  团队共享
                </div>
                <p className="mt-1 text-xs leading-5 text-muted-foreground">
                  组织内成员可在智能体和会话中挂载使用
                </p>
              </button>
            </div>
            {editingSkill &&
            editingSkill.visibilityScope !== 'private' &&
            formData.visibilityScope === 'private' ? (
              <p className="text-xs text-amber-600 dark:text-amber-500">
                转为个人后，团队成员和已挂载该技能的共享智能体将无法再看到它。
              </p>
            ) : null}
          </div>

          <div className="flex items-center justify-between rounded-2xl border border-border/70 bg-background p-5">
            <div>
              <Label htmlFor="skill-status">是否启用</Label>
              <p className="mt-1 text-xs text-muted-foreground">关闭后不出现在技能选择器中</p>
            </div>
            <div className="flex items-center gap-3">
              <Badge variant={formData.status === 0 ? 'secondary' : 'default'}>
                {formData.status === 0 ? '已禁用' : '已启用'}
              </Badge>
              <Switch
                id="skill-status"
                checked={formData.status !== 0}
                onCheckedChange={(checked) => handleFieldChange('status', checked ? 1 : 0)}
              />
            </div>
          </div>
        </div>

        {/* 右：技能文件（编辑主体，内部滚动） */}
        <div className="flex min-h-0 min-w-0 flex-col gap-2 rounded-2xl border border-border/70 bg-background p-5">
          <Label className="shrink-0">技能文件</Label>
          <p className="shrink-0 text-xs text-muted-foreground">
            SKILL.md 是技能说明(触发技能时载入)；脚本/参考文档/模板按 scripts/、references/、assets/
            目录添加，AI 可在代码沙箱里直接运行脚本、按需读取参考文件。
          </p>
          <SkillFilesEditor
            content={formData.content}
            onContentChange={(v) => handleFieldChange('content', v)}
            files={formData.files || []}
            onFilesChange={(files) => setFormData((prev) => ({ ...prev, files }))}
            contentError={formErrors.content}
            fill
          />
        </div>
      </div>
    </div>
  )
}

export default AgentSkillEditPage
