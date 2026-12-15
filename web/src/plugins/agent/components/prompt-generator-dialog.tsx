/**
 * 提示词生成器对话框 (Dify 风格)
 * 使用 LLM 模型生成高质量的系统提示词
 */
import { useState, useEffect } from 'react'
import { useMutation } from '@tanstack/react-query'
import { cn } from '@/lib/utils'
import { copyText } from '@/lib/clipboard'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'
import { ScrollArea } from '@/components/ui/scroll-area'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from '@/components/ui/collapsible'
import {
  Loader2,
  Sparkles,
  Copy,
  Check,
  ChevronRight,
  Terminal,
  Languages,
  FileText,
  PenLine,
  User,
  Table2,
  Map,
  Database,
  GitBranch,
} from 'lucide-react'
import { toast } from 'sonner'
import { LLMModelSelector } from '@/plugins/model-manager/components/llm-model-selector'
import { generatePrompt } from '../api'

interface PromptGeneratorDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  onApply: (prompt: string) => void
  currentPrompt?: string
}

// 预设模板
const PRESET_TEMPLATES = [
  {
    key: 'python',
    name: 'Python 代码助手',
    icon: Terminal,
    instruction: '一个可以帮助用户编写、调试和优化 Python 代码的编程助手',
  },
  {
    key: 'translator',
    name: '翻译机器人',
    icon: Languages,
    instruction: '一个专业的多语言翻译助手，能够准确翻译各种语言的文本',
  },
  {
    key: 'summary',
    name: '总结会议纪要',
    icon: FileText,
    instruction: '一个可以将会议记录整理成结构化会议纪要的助手',
  },
  {
    key: 'polisher',
    name: '润色文章',
    icon: PenLine,
    instruction: '一个可以帮助用户润色和改进文章写作的编辑助手',
  },
  {
    key: 'analyst',
    name: '职业分析师',
    icon: User,
    instruction: '一个专业的职业发展分析师，能够为用户提供职业规划建议',
  },
  {
    key: 'excel',
    name: 'Excel 公式专家',
    icon: Table2,
    instruction: '一个可以让小白用户理解、使用和创建 Excel 公式的对话机器人',
  },
  {
    key: 'travel',
    name: '旅行规划助手',
    icon: Map,
    instruction: '一个可以帮助用户规划旅行行程、推荐景点和美食的旅行顾问',
  },
  {
    key: 'sql',
    name: 'SQL 生成',
    icon: Database,
    instruction: '一个可以根据自然语言描述生成 SQL 查询语句的助手',
  },
  {
    key: 'git',
    name: 'Git 大师',
    icon: GitBranch,
    instruction: '一个精通 Git 版本控制的助手，能够解答各种 Git 相关问题',
  },
]

export function PromptGeneratorDialog({
  open,
  onOpenChange,
  onApply,
  currentPrompt = '',
}: PromptGeneratorDialogProps) {
  const [selectedModelId, setSelectedModelId] = useState<number>(0)
  const [instruction, setInstruction] = useState('')
  const [idealOutput, setIdealOutput] = useState('')
  const [idealOutputOpen, setIdealOutputOpen] = useState(false)
  const [generatedPrompt, setGeneratedPrompt] = useState('')
  const [copied, setCopied] = useState(false)

  // 恢复上次选择的模型(localStorage)
  useEffect(() => {
    const saved = Number(localStorage.getItem('prompt-gen-model'))
    if (saved > 0) {
      setSelectedModelId(saved)
    }
  }, [])

  // 保存模型选择到 localStorage
  const handleModelChange = (modelId: number) => {
    setSelectedModelId(modelId)
    localStorage.setItem('prompt-gen-model', String(modelId))
  }

  // 生成提示词 mutation
  const generateMutation = useMutation({
    mutationFn: generatePrompt,
    onSuccess: (data) => {
      if (data.prompt) {
        setGeneratedPrompt(data.prompt)
      } else if (data.error) {
        toast.error(data.error)
      }
    },
    onError: (error: unknown) => {
      toast.error(error instanceof Error ? error.message : '生成失败')
    },
  })

  // 处理模板点击
  const handleTemplateClick = (template: (typeof PRESET_TEMPLATES)[0]) => {
    setInstruction(template.instruction)
  }

  // 处理生成
  const handleGenerate = () => {
    if (!instruction.trim()) {
      toast.error('请输入指令描述')
      return
    }
    if (!selectedModelId) {
      toast.error('请选择模型')
      return
    }

    generateMutation.mutate({
      instruction: instruction.trim(),
      idealOutput: idealOutput.trim() || undefined,
      currentPrompt: currentPrompt || undefined,
      modelId: selectedModelId,
    })
  }

  // 处理复制
  const handleCopy = async () => {
    if (generatedPrompt) {
      if (await copyText(generatedPrompt)) {
        setCopied(true)
        setTimeout(() => setCopied(false), 2000)
        toast.success('已复制到剪贴板')
      } else {
        toast.error('复制失败，请手动复制')
      }
    }
  }

  // 处理应用
  const handleApply = () => {
    if (generatedPrompt) {
      onApply(generatedPrompt)
      onOpenChange(false)
      toast.success('提示词已应用')
    }
  }

  // 重置状态
  const handleClose = () => {
    setInstruction('')
    setIdealOutput('')
    setGeneratedPrompt('')
    setIdealOutputOpen(false)
    onOpenChange(false)
  }

  return (
    <Dialog open={open} onOpenChange={handleClose}>
      <DialogContent className="w-[64rem] max-w-[95vw] sm:max-w-[64rem] max-h-[85vh] p-0 gap-0 overflow-hidden">
        <div className="flex h-[70vh]">
          {/* 左侧面板 */}
          <div className="w-1/2 flex flex-col border-r overflow-hidden">
            <DialogHeader className="px-6 py-4 border-b shrink-0">
              <DialogTitle className="text-primary flex items-center gap-2">
                <Sparkles className="h-5 w-5" />
                提示词生成器
              </DialogTitle>
              <p className="text-sm text-muted-foreground mt-1">
                提示词生成器使用配置的模型来优化提示词，以获得更高的质量和更好的结构。请写出清晰详细的说明。
              </p>
            </DialogHeader>

            <div className="flex-1 overflow-y-auto">
              <div className="p-6 space-y-5">
                {/* 模型选择 */}
                <div className="space-y-2">
                  <LLMModelSelector
                    value={selectedModelId}
                    onChange={handleModelChange}
                    allowDefault={false}
                    placeholder="选择模型"
                    className="h-9 w-full text-sm"
                  />
                </div>

                {/* 试一试 - 预设模板 */}
                <div className="space-y-2">
                  <h4 className="text-sm font-medium text-muted-foreground">
                    试一试
                  </h4>
                  <div className="flex flex-wrap gap-2">
                    {PRESET_TEMPLATES.map((template) => {
                      const Icon = template.icon
                      return (
                        <button
                          key={template.key}
                          type="button"
                          onClick={() => handleTemplateClick(template)}
                          className={cn(
                            'flex items-center gap-1.5 px-3 py-1.5 rounded-full text-xs',
                            'border hover:bg-muted transition-colors',
                            instruction === template.instruction &&
                              'bg-primary/10 border-primary text-primary'
                          )}
                        >
                          <Icon className="h-3.5 w-3.5" />
                          {template.name}
                        </button>
                      )
                    })}
                  </div>
                </div>

                {/* 指令输入 */}
                <div className="space-y-2">
                  <h4 className="text-sm font-medium">指令</h4>
                  <Textarea
                    value={instruction}
                    onChange={(e) => setInstruction(e.target.value)}
                    placeholder="描述你想要创建的 Agent 类型，例如：一个可以帮助用户理解、使用和创建 Excel 公式的对话机器人"
                    className="min-h-[120px] resize-none"
                  />
                  <p className="text-xs text-muted-foreground">
                    输入 / 来 插入上下文
                  </p>
                </div>

                {/* 理想输出 (可选) */}
                <Collapsible
                  open={idealOutputOpen}
                  onOpenChange={setIdealOutputOpen}
                >
                  <CollapsibleTrigger className="flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground transition-colors">
                    <ChevronRight
                      className={cn(
                        'h-4 w-4 transition-transform',
                        idealOutputOpen && 'rotate-90'
                      )}
                    />
                    理想输出 (可选)
                  </CollapsibleTrigger>
                  <CollapsibleContent className="pt-2">
                    <Textarea
                      value={idealOutput}
                      onChange={(e) => setIdealOutput(e.target.value)}
                      placeholder="描述你期望的响应格式、长度、语气和内容要求..."
                      className="min-h-[80px] resize-none"
                    />
                  </CollapsibleContent>
                </Collapsible>
              </div>
            </div>

            {/* 底部按钮 */}
            <div className="px-6 py-3 border-t flex justify-end gap-2 shrink-0 bg-background">
              <Button variant="outline" onClick={handleClose}>
                取消
              </Button>
              <Button
                onClick={handleGenerate}
                disabled={!instruction.trim() || generateMutation.isPending}
              >
                {generateMutation.isPending ? (
                  <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                ) : (
                  <Sparkles className="mr-2 h-4 w-4" />
                )}
                生成
              </Button>
            </div>
          </div>

          {/* 右侧面板 - 生成结果 */}
          <div className="w-1/2 flex flex-col bg-muted/30 overflow-hidden">
            <div className="px-6 py-4 border-b flex items-center justify-between shrink-0">
              <div>
                <h3 className="font-medium">生成的提示词</h3>
                {generatedPrompt && (
                  <p className="text-xs text-muted-foreground mt-0.5">
                    版本 1 · 最新
                  </p>
                )}
              </div>
              {generatedPrompt && (
                <div className="flex items-center gap-2">
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={handleCopy}
                    className="h-8"
                  >
                    {copied ? (
                      <Check className="h-4 w-4" />
                    ) : (
                      <Copy className="h-4 w-4" />
                    )}
                  </Button>
                  <Button size="sm" onClick={handleApply} className="h-8">
                    应用
                  </Button>
                </div>
              )}
            </div>

            <ScrollArea className="flex-1">
              <div className="p-6">
                {generateMutation.isPending ? (
                  <div className="flex flex-col items-center justify-center py-20 text-muted-foreground">
                    <Loader2 className="h-8 w-8 animate-spin mb-4" />
                    <p className="text-sm">正在为你编排应用...</p>
                  </div>
                ) : generatedPrompt ? (
                  <div className="prose prose-sm max-w-none dark:prose-invert">
                    <pre className="whitespace-pre-wrap text-sm bg-background p-4 rounded-lg border">
                      {generatedPrompt}
                    </pre>
                  </div>
                ) : (
                  <div className="flex flex-col items-center justify-center py-20 text-muted-foreground">
                    <Sparkles className="h-10 w-10 mb-4 opacity-40" />
                    <p className="text-sm">
                      填写指令后点击生成按钮，查看生成的提示词
                    </p>
                  </div>
                )}
              </div>
            </ScrollArea>
          </div>
        </div>
      </DialogContent>
    </Dialog>
  )
}
