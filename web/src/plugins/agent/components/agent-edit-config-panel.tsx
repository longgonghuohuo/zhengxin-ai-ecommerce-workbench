/**
 * Agent 编辑配置面板 (Dify 风格)
 * 包含提示词、变量、知识库、工具等配置
 * 知识库和工具使用弹窗选择
 */
import { useCallback, useEffect, useRef, useState } from 'react'
import { Controller, useFormContext } from 'react-hook-form'
import { useMutation } from '@tanstack/react-query'
import { generateCapability, generateInputGuide } from '../api/agent'
import { Textarea } from '@/components/ui/textarea'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Checkbox } from '@/components/ui/checkbox'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog'
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from '@/components/ui/tooltip'
import { FileText, Info, Plus, Sparkles, Wand2, X, Database, Wrench, BookOpen } from 'lucide-react'
import { FeaturePanel, OperationBtn } from './feature-panel'
import { AgentVariablesPanel } from './agent-variables-panel'
import { PromptGeneratorDialog } from './prompt-generator-dialog'
import { PromptOptimizer } from './prompt-optimizer'
import { KnowledgeBaseMultiSelect } from './knowledge-base-multi-select'

interface ConfigOption {
  value: string
  label: string
  description?: string
  /** 技能可见范围：private=我的个人技能 organization=团队共享 */
  scope?: 'private' | 'organization'
}

interface AgentEditConfigPanelProps {
  mcpServerOptions: ConfigOption[]
  skillOptions: ConfigOption[]
  isLoadingMcpServers?: boolean
  isLoadingSkills?: boolean
}

export function AgentEditConfigPanel({
  mcpServerOptions,
  skillOptions,
  isLoadingMcpServers,
  isLoadingSkills,
}: AgentEditConfigPanelProps) {
  const { control, watch, setValue, getFieldState } = useFormContext()
  const [mcpDialogOpen, setMcpDialogOpen] = useState(false)
  const [skillDialogOpen, setSkillDialogOpen] = useState(false)
  const [promptGenDialogOpen, setPromptGenDialogOpen] = useState(false)
  const [optimizerOpen, setOptimizerOpen] = useState(false)

  const selectedKbs: number[] = watch('kbs') || []
  const selectedMcpServers: number[] = watch('mcpServers') || []
  const selectedSkills: string[] = watch('skills') || []
  const currentPrompt: string = watch('systemPrompt') || ''

  // 处理生成的提示词应用
  const handleApplyPrompt = (prompt: string) => {
    setValue('systemPrompt', prompt, { shouldDirty: true })
  }

  // 能力声明自动生成：系统提示词每次变更(用户编辑,停止输入 2s 后)用快速模型重新蒸馏。
  // 组长按能力声明派活，跟提示词脱节会导致错派——所以跟随提示词自动刷新，手动改仍可覆盖。
  const capabilityMutation = useMutation({
    mutationFn: generateCapability,
    onSuccess: (text) => {
      if (text) setValue('capability', text, { shouldDirty: true })
    },
  })
  const capabilityMutateRef = useRef(capabilityMutation.mutate)
  capabilityMutateRef.current = capabilityMutation.mutate
  // 输入引导与能力声明同节奏：提示词变更后重写输入框 placeholder，避免与实际能力脱节
  const inputGuideMutation = useMutation({
    mutationFn: generateInputGuide,
    onSuccess: (text) => {
      if (text) setValue('inputGuide', text, { shouldDirty: true })
    },
  })
  const inputGuideMutateRef = useRef(inputGuideMutation.mutate)
  inputGuideMutateRef.current = inputGuideMutation.mutate
  const lastCapabilityPromptRef = useRef<string | null>(null)
  useEffect(() => {
    const prompt = (currentPrompt || '').trim()
    // 仅用户真实编辑过才触发(表单加载/reset 不算)，避免打开页面就调模型
    if (!getFieldState('systemPrompt').isDirty) {
      lastCapabilityPromptRef.current = prompt
      return
    }
    if (!prompt || prompt === lastCapabilityPromptRef.current) return
    const timer = setTimeout(() => {
      lastCapabilityPromptRef.current = prompt
      capabilityMutateRef.current(prompt)
      inputGuideMutateRef.current({
        systemPrompt: prompt,
        name: (watch('name') || '').trim(),
        description: (watch('description') || '').trim(),
      })
    }, 2000)
    return () => clearTimeout(timer)
  }, [currentPrompt, getFieldState, watch])

  // 提示词输入框引用：变量面板「插入提示词」用，优先插到光标处
  const promptTextareaRef = useRef<HTMLTextAreaElement | null>(null)
  const handleInsertToPrompt = useCallback(
    (token: string) => {
      const current: string = watch('systemPrompt') || ''
      const el = promptTextareaRef.current
      const pos = el ? el.selectionStart ?? current.length : current.length
      const next = current.slice(0, pos) + token + current.slice(el ? el.selectionEnd ?? pos : pos)
      setValue('systemPrompt', next, { shouldDirty: true })
      // 恢复焦点并把光标移到插入内容之后
      requestAnimationFrame(() => {
        if (el) {
          el.focus()
          el.setSelectionRange(pos + token.length, pos + token.length)
        }
      })
    },
    [setValue, watch]
  )

  // 获取已选择的 MCP 服务器名称
  const selectedMcpNames = mcpServerOptions.filter((mcp) =>
    selectedMcpServers.includes(Number(mcp.value))
  )

  // 获取已选择的 Skills 名称
  const selectedSkillNames = skillOptions.filter((skill) =>
    selectedSkills.includes(skill.value)
  )

  // 处理 MCP 选择
  const handleMcpToggle = (value: string, checked: boolean) => {
    const numValue = Number(value)
    if (checked) {
      setValue('mcpServers', [...selectedMcpServers, numValue], {
        shouldDirty: true,
      })
    } else {
      setValue(
        'mcpServers',
        selectedMcpServers.filter((id) => id !== numValue),
        { shouldDirty: true }
      )
    }
  }

  // 处理 Skill 选择
  const handleSkillToggle = (value: string, checked: boolean) => {
    if (checked) {
      setValue('skills', [...selectedSkills, value], { shouldDirty: true })
    } else {
      setValue(
        'skills',
        selectedSkills.filter((name) => name !== value),
        { shouldDirty: true }
      )
    }
  }

  // 移除已选 MCP
  const handleRemoveMcp = (value: string) => {
    const numValue = Number(value)
    setValue(
      'mcpServers',
      selectedMcpServers.filter((id) => id !== numValue),
      { shouldDirty: true }
    )
  }

  // 移除已选 Skill
  const handleRemoveSkill = (value: string) => {
    setValue(
      'skills',
      selectedSkills.filter((name) => name !== value),
      { shouldDirty: true }
    )
  }

  return (
    <div className="flex h-full min-h-0 flex-col bg-background">
      <ScrollArea className="flex-1 min-h-0">
        <div className="px-5 pb-16 pt-5 space-y-4">
          {/* 提示词：主编辑区，默认主色描边突出(Dify 式)，聚焦时加深 */}
          <FeaturePanel
            className="border-primary/40 transition-colors focus-within:border-primary/70"
            title={
              <div className="flex items-center gap-2">
                <FileText className="h-4 w-4 text-primary" />
                <span>提示词</span>
                <TooltipProvider>
                  <Tooltip>
                    <TooltipTrigger asChild>
                      <Info className="h-3.5 w-3.5 text-muted-foreground cursor-help" />
                    </TooltipTrigger>
                    <TooltipContent>
                      <p>定义 Agent 的角色和行为方式</p>
                    </TooltipContent>
                  </Tooltip>
                </TooltipProvider>
              </div>
            }
            headerRight={
              <div className="flex items-center gap-1">
                <button
                  type="button"
                  onClick={() => setPromptGenDialogOpen(true)}
                  className="flex h-7 items-center gap-1.5 rounded-md px-2.5 text-xs text-primary hover:bg-primary/10 transition-colors"
                >
                  <Sparkles className="h-3.5 w-3.5" />
                  <span>生成</span>
                </button>
                <button
                  type="button"
                  onClick={() => setOptimizerOpen(true)}
                  className="flex h-7 items-center gap-1.5 rounded-md px-2.5 text-xs text-primary hover:bg-primary/10 transition-colors"
                >
                  <Wand2 className="h-3.5 w-3.5" />
                  <span>优化</span>
                </button>
              </div>
            }
          >
            <Controller
              name="systemPrompt"
              control={control}
              render={({ field }) => (
                <div>
                  <Textarea
                    {...field}
                    ref={(el) => {
                      field.ref(el)
                      promptTextareaRef.current = el
                    }}
                    value={field.value ?? ''}
                    placeholder="在这里写你的提示词，定义 Agent 的角色、能力和行为规范..."
                    className="min-h-[200px] max-h-[40vh] resize-y overflow-y-auto text-sm border-0 focus-visible:ring-0 bg-transparent px-0 shadow-none rounded-none"
                    rows={10}
                  />
                  {/* 字数统计：独立一行，不再压在正文上 */}
                  <div className="mt-2 flex items-center">
                    <span className="rounded-md bg-muted/70 px-1.5 py-0.5 text-xs tabular-nums text-muted-foreground">
                      {(field.value?.length || 0).toLocaleString()}
                    </span>
                  </div>
                </div>
              )}
            />
          </FeaturePanel>

          {/* 变量：开场填写表单 → 渲染进提示词 {{key}} */}
          <AgentVariablesPanel onInsertToPrompt={handleInsertToPrompt} />

          {/* 知识库 */}
          <FeaturePanel
            title={
              <div className="flex items-center gap-2">
                <Database className="h-4 w-4 text-primary" />
                <span>知识库</span>
                <TooltipProvider>
                  <Tooltip>
                    <TooltipTrigger asChild>
                      <Info className="h-3.5 w-3.5 text-muted-foreground cursor-help" />
                    </TooltipTrigger>
                    <TooltipContent>
                      <p>挂载知识库，对话时作为上下文检索</p>
                    </TooltipContent>
                  </Tooltip>
                </TooltipProvider>
              </div>
            }
          >
            <KnowledgeBaseMultiSelect
              value={selectedKbs}
              onChange={(ids) => setValue('kbs', ids, { shouldDirty: true })}
              placeholder="选择知识库作为上下文"
            />
          </FeaturePanel>

          {/* Skills */}
          <FeaturePanel
            title={
              <div className="flex items-center gap-2">
                <BookOpen className="h-4 w-4 text-primary" />
                <span>Skills</span>
                <TooltipProvider>
                  <Tooltip>
                    <TooltipTrigger asChild>
                      <Info className="h-3.5 w-3.5 text-muted-foreground cursor-help" />
                    </TooltipTrigger>
                    <TooltipContent>
                      <p>挂载本地技能指令库，按需调用行业流程</p>
                    </TooltipContent>
                  </Tooltip>
                </TooltipProvider>
              </div>
            }
            headerRight={
              <OperationBtn
                type="add"
                onClick={() => setSkillDialogOpen(true)}
                disabled={isLoadingSkills}
              />
            }
          >
            {selectedSkillNames.length > 0 ? (
              <div className="flex flex-wrap gap-2">
                {selectedSkillNames.map((skill) => (
                  <Badge
                    key={skill.value}
                    variant="secondary"
                    className="gap-1 pr-1"
                  >
                    {skill.label}
                    {skill.scope === 'private' && (
                      <span className="text-[10px] text-muted-foreground">·个人</span>
                    )}
                    <button
                      type="button"
                      onClick={() => handleRemoveSkill(skill.value)}
                      className="ml-1 rounded-full p-0.5 hover:bg-muted-foreground/20"
                    >
                      <X className="h-3 w-3" />
                    </button>
                  </Badge>
                ))}
              </div>
            ) : (
              <button
                type="button"
                onClick={() => setSkillDialogOpen(true)}
                disabled={isLoadingSkills}
                className="flex w-full items-center justify-center gap-1.5 rounded-lg border border-dashed border-border py-2.5 text-xs text-muted-foreground transition-colors hover:border-primary/40 hover:bg-primary/5 hover:text-primary disabled:cursor-not-allowed disabled:opacity-50"
              >
                <Plus className="h-3.5 w-3.5" />
                添加 Skills，挂载行业流程指令
              </button>
            )}
          </FeaturePanel>

          {/* 工具 (MCP) */}
          <FeaturePanel
            title={
              <div className="flex items-center gap-2">
                <Wrench className="h-4 w-4 text-primary" />
                <span>MCP</span>
                <TooltipProvider>
                  <Tooltip>
                    <TooltipTrigger asChild>
                      <Info className="h-3.5 w-3.5 text-muted-foreground cursor-help" />
                    </TooltipTrigger>
                    <TooltipContent>
                      <p>MCP 服务器提供的工具扩展</p>
                    </TooltipContent>
                  </Tooltip>
                </TooltipProvider>
              </div>
            }
            headerRight={
              <OperationBtn
                type="add"
                onClick={() => setMcpDialogOpen(true)}
                disabled={isLoadingMcpServers}
              />
            }
          >
            {selectedMcpNames.length > 0 ? (
              <div className="flex flex-wrap gap-2">
                {selectedMcpNames.map((mcp) => (
                  <Badge
                    key={mcp.value}
                    variant="secondary"
                    className="gap-1 pr-1"
                  >
                    {mcp.label}
                    <button
                      type="button"
                      onClick={() => handleRemoveMcp(mcp.value)}
                      className="ml-1 rounded-full p-0.5 hover:bg-muted-foreground/20"
                    >
                      <X className="h-3 w-3" />
                    </button>
                  </Badge>
                ))}
              </div>
            ) : (
              <button
                type="button"
                onClick={() => setMcpDialogOpen(true)}
                disabled={isLoadingMcpServers}
                className="flex w-full items-center justify-center gap-1.5 rounded-lg border border-dashed border-border py-2.5 text-xs text-muted-foreground transition-colors hover:border-primary/40 hover:bg-primary/5 hover:text-primary disabled:cursor-not-allowed disabled:opacity-50"
              >
                <Plus className="h-3.5 w-3.5" />
                添加 MCP 服务器，扩展工具能力
              </button>
            )}
          </FeaturePanel>

          {/* 工作流工具：纯净版不含 workflow 插件，该配置面板已移除。
              后端 workflowIDs 字段仍在，历史数据不受影响；引入 workflow 插件后可按 git 历史恢复本段。 */}

          {/* 生成式 UI(render_ui)：已统一默认开启、前端无感，无需再做开关 */}
        </div>
      </ScrollArea>

      {/* MCP 服务器选择弹窗：列表自身滚动，防止撑破 Dialog */}
      <Dialog open={mcpDialogOpen} onOpenChange={setMcpDialogOpen}>
        <DialogContent className="flex max-h-[80vh] flex-col gap-0 overflow-hidden p-0 sm:max-w-md">
          <DialogHeader className="shrink-0 border-b px-5 py-4">
            <DialogTitle className="flex items-center gap-2 text-base">
              <Wrench className="h-4.5 w-4.5 text-primary" />
              选择 MCP 服务器
            </DialogTitle>
          </DialogHeader>
          <div className="min-h-0 flex-1 overflow-y-auto px-5 py-4">
            {mcpServerOptions.length === 0 ? (
              <p className="text-sm text-muted-foreground text-center py-8">
                暂无可用 MCP 服务器
              </p>
            ) : (
              <div className="space-y-2">
                {mcpServerOptions.map((mcp) => (
                  <label
                    key={mcp.value}
                    className="flex cursor-pointer items-center gap-3 rounded-lg border border-border/80 bg-card p-3 transition-colors hover:bg-muted/40 has-[[data-state=checked]]:border-primary/35 has-[[data-state=checked]]:bg-primary/5"
                  >
                    <Checkbox
                      checked={selectedMcpServers.includes(Number(mcp.value))}
                      onCheckedChange={(checked) =>
                        handleMcpToggle(mcp.value, checked as boolean)
                      }
                    />
                    <div className="flex-1">
                      <div className="text-sm font-medium">{mcp.label}</div>
                    </div>
                  </label>
                ))}
              </div>
            )}
          </div>
          <DialogFooter className="shrink-0 border-t px-5 py-3">
            <Button variant="outline" onClick={() => setMcpDialogOpen(false)}>
              关闭
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Skills 选择弹窗：团队共享 / 我的个人 分组；列表自身滚动，防止撑破 Dialog */}
      <Dialog open={skillDialogOpen} onOpenChange={setSkillDialogOpen}>
        <DialogContent className="flex max-h-[80vh] flex-col gap-0 overflow-hidden p-0 sm:max-w-lg">
          <DialogHeader className="shrink-0 border-b px-5 py-4">
            <DialogTitle className="flex items-center gap-2 text-base">
              <BookOpen className="h-4.5 w-4.5 text-primary" />
              选择 Skills
            </DialogTitle>
          </DialogHeader>
          <div className="min-h-0 flex-1 overflow-y-auto px-5 py-4">
            {skillOptions.length === 0 ? (
              <div className="flex flex-col items-center gap-3 py-10 text-center">
                <p className="text-sm text-muted-foreground">
                  暂无可用 Skills，先去 Skills 中心创建一个吧
                </p>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={() => window.open('/agent/skills', '_blank')}
                >
                  前往 Skills 中心
                </Button>
              </div>
            ) : (
              <div className="space-y-4">
                {(
                  [
                    {
                      key: 'organization',
                      title: '团队共享',
                      hint: '组织内所有成员可用',
                      items: skillOptions.filter((s) => s.scope !== 'private'),
                    },
                    {
                      key: 'private',
                      title: '我的个人技能',
                      hint: '仅自己可见；智能体共享给团队时会自动转为团队共享',
                      items: skillOptions.filter((s) => s.scope === 'private'),
                    },
                  ] as const
                )
                  .filter((group) => group.items.length > 0)
                  .map((group) => (
                    <div key={group.key} className="space-y-2">
                      <div className="flex items-baseline gap-2 px-1">
                        <span className="text-xs font-medium text-foreground">
                          {group.title}
                        </span>
                        <span className="text-[11px] text-muted-foreground">
                          {group.hint}
                        </span>
                      </div>
                      {group.items.map((skill) => (
                        <label
                          key={skill.value}
                          className="flex cursor-pointer items-start gap-3 rounded-lg border border-border/80 bg-card p-3 transition-colors hover:bg-muted/40 has-[[data-state=checked]]:border-primary/35 has-[[data-state=checked]]:bg-primary/5"
                        >
                          <Checkbox
                            className="mt-0.5"
                            checked={selectedSkills.includes(skill.value)}
                            onCheckedChange={(checked) =>
                              handleSkillToggle(skill.value, checked as boolean)
                            }
                          />
                          <div className="min-w-0 flex-1">
                            <div className="flex items-center gap-2">
                              <span className="truncate text-sm font-medium">
                                {skill.label}
                              </span>
                              {skill.scope === 'private' && (
                                <Badge
                                  variant="outline"
                                  className="h-4 shrink-0 px-1.5 text-[10px] font-normal text-muted-foreground"
                                >
                                  个人
                                </Badge>
                              )}
                            </div>
                            {skill.description && (
                              <div className="mt-1 line-clamp-2 text-xs text-muted-foreground">
                                {skill.description}
                              </div>
                            )}
                          </div>
                        </label>
                      ))}
                    </div>
                  ))}
              </div>
            )}
          </div>
          <DialogFooter className="shrink-0 border-t px-5 py-3">
            <Button
              type="button"
              variant="ghost"
              size="sm"
              className="mr-auto text-muted-foreground"
              onClick={() => window.open('/agent/skills', '_blank')}
            >
              管理 Skills
            </Button>
            <Button variant="outline" onClick={() => setSkillDialogOpen(false)}>
              关闭
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* 提示词生成器对话框 */}
      <PromptGeneratorDialog
        open={promptGenDialogOpen}
        onOpenChange={setPromptGenDialogOpen}
        onApply={handleApplyPrompt}
        currentPrompt={currentPrompt}
      />

      {/* 提示词优化器对话框（宽屏：优化 / 迭代 / 对比测试） */}
      <Dialog open={optimizerOpen} onOpenChange={setOptimizerOpen}>
        <DialogContent className="flex h-[90vh] w-[1200px] max-w-[95vw] sm:max-w-[95vw] flex-col gap-0 overflow-hidden p-0">
          <DialogHeader className="border-b px-4 py-3">
            <DialogTitle className="flex items-center gap-2">
              <Wand2 className="h-5 w-5" />
              提示词优化器
            </DialogTitle>
          </DialogHeader>
          <div className="min-h-0 flex-1 overflow-hidden">
            <PromptOptimizer
              initialPrompt={currentPrompt}
              onApply={(p) => {
                handleApplyPrompt(p)
                setOptimizerOpen(false)
              }}
            />
          </div>
        </DialogContent>
      </Dialog>
    </div>
  )
}
