/**
 * 默认模型配置面板
 * 按页面模态(LLM/嵌入/图片/视频/音乐/语音识别)配置系统默认使用的模型
 */
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import {
  Loader2,
  MessageSquare,
  Database,
  Eye,
  Zap,
  Image as ImageIcon,
  Video,
  Music,
  Mic,
  ListOrdered,
  Search,
  FileText,
  ScanText,
  type LucideIcon,
} from 'lucide-react'
import { getDefaults, setDefault } from '../api'
import { ModelSelector } from './llm-model-selector'
import type { DefaultKey, DefaultsConfig, ModelType } from '../types'

interface SlotDef {
  key: DefaultKey
  title: string
  description: string
  icon: LucideIcon
  placeholder: string
}

// 各模态页面要配置的默认项；LLM 页含对话模型 + 快速模型(都取 LLM 模型)
const SLOTS_BY_PAGE: Record<string, SlotDef[]> = {
  llm: [
    { key: 'llm', title: '默认对话模型 (LLM)', description: '用于 Agent 对话、内容总结等场景', icon: MessageSquare, placeholder: '选择默认 LLM 模型' },
    { key: 'fast', title: '快速模型 (Fast)', description: '用于话题命名、关键字提炼、会话总结等简单任务', icon: Zap, placeholder: '选择快速模型' },
    { key: 'vision', title: '默认视觉模型 (Vision)', description: '视觉转述桥：对话模型不支持识图(如 DeepSeek)时，用它把用户发的图片转述成文字，对话不中断（需选具备视觉能力的模型，如豆包）', icon: Eye, placeholder: '选择默认视觉模型' },
  ],
  embedding: [
    { key: 'embedding', title: '默认文本嵌入模型', description: '用于知识库文档向量化、语义搜索等文本场景', icon: Database, placeholder: '选择默认文本嵌入模型' },
    { key: 'image_embedding', title: '默认图片嵌入模型 (多模态)', description: '用于以图搜单、素材图片向量化等图片场景（需支持图片模态的嵌入模型，如豆包多模态）', icon: ImageIcon, placeholder: '选择默认图片嵌入模型' },
  ],
  image: [
    { key: 'image', title: '默认图片模型', description: '用于 AI 作图、素材自动生成等场景', icon: ImageIcon, placeholder: '选择默认图片模型' },
  ],
  video: [
    { key: 'video', title: '默认视频模型', description: '用于 AI 视频生成场景', icon: Video, placeholder: '选择默认视频模型' },
  ],
  music: [
    { key: 'music', title: '默认音乐模型', description: '用于 AI 音乐 / 歌曲生成场景', icon: Music, placeholder: '选择默认音乐模型' },
  ],
  asr: [
    { key: 'asr', title: '默认语音识别模型', description: '用于语音转写、字幕生成等场景', icon: Mic, placeholder: '选择默认语音识别模型' },
  ],
  digital_human: [
    { key: 'digital_human', title: '默认数字人模型', description: '数字人视频出片按此模型的每秒价 × 服务商倍率计费', icon: Video, placeholder: '选择默认数字人模型' },
  ],
  rerank: [
    { key: 'rerank', title: '默认重排模型 (Rerank)', description: '用于知识库检索结果重排序，提升召回精度', icon: ListOrdered, placeholder: '选择默认重排模型' },
  ],
  search: [
    { key: 'search', title: '默认搜索引擎', description: 'Agent 联网搜索(web_search)用哪个引擎：知乎 / 博查 / Brave / Tavily。可同时保持多个启用(备用)，实际只用这里选定的默认引擎', icon: Search, placeholder: '选择默认搜索引擎' },
  ],
  doc_parse: [
    { key: 'doc_parse', title: '默认文档解析服务', description: '知识库导入 PDF / 扫描件 / Office 时用哪家转 Markdown。用户侧按此服务的每页价 × 服务商倍率计费，换服务商单价自动跟着变', icon: FileText, placeholder: '选择默认文档解析服务' },
  ],
  ocr: [
    { key: 'ocr', title: '默认图片识别模型 (OCR)', description: '把图片里的文字/版面转成文本或 Markdown（截图、单据、长图文案提取）。⚠️ 转写可信、理解不可信——问它画面语义它会答但会掺假，需要「看懂图片、按图问答、打标」请配大语言模型页的「默认视觉模型」', icon: ScanText, placeholder: '选择默认图片识别模型' },
  ],
}

interface DefaultConfigPanelProps {
  /** 当前页面模态，决定展示哪些默认项 */
  modelType?: string
}

export function DefaultConfigPanel({ modelType = 'llm' }: DefaultConfigPanelProps) {
  const queryClient = useQueryClient()

  const slots = SLOTS_BY_PAGE[modelType] ?? SLOTS_BY_PAGE.llm
  // LLM 页的 fast 也取 llm 模型，所以候选模型类型就是页面类型本身；
  // 嵌入页的图片嵌入也取 embedding 模型
  const candidateType = (modelType === 'fast' ? 'llm' : modelType) as ModelType

  // 获取当前默认配置
  const { data: defaults, isLoading: defaultsLoading } = useQuery({
    queryKey: ['model-defaults'],
    queryFn: getDefaults,
  })

  // 设置默认模型
  const setDefaultMutation = useMutation({
    mutationFn: setDefault,
    onSuccess: () => {
      toast.success('设置成功')
      queryClient.invalidateQueries({ queryKey: ['model-defaults'] })
    },
    onError: (error: unknown) => {
      toast.error((error as { message?: string })?.message || '设置失败')
    },
  })

  const handleSetDefault = (key: DefaultKey, modelId: number) => {
    setDefaultMutation.mutate({ key, modelId })
  }

  if (defaultsLoading) {
    return (
      <div className="flex items-center justify-center h-full">
        <Loader2 className="h-8 w-8 animate-spin text-muted-foreground" />
      </div>
    )
  }

  return (
    <ScrollArea className="h-full">
      <div className="p-6 space-y-6">
        <div>
          <h2 className="text-xl font-semibold">默认模型配置</h2>
          <p className="text-sm text-muted-foreground mt-1">
            配置该类型下系统默认使用的模型，相关业务将自动使用这些模型
          </p>
        </div>

        <div className="grid gap-6">
          {slots.map((slot) => {
            const current = (defaults as DefaultsConfig | undefined)?.[slot.key]
            const Icon = slot.icon
            return (
              <Card key={slot.key}>
                <CardHeader className="pb-3">
                  <div className="flex items-center gap-2">
                    <Icon className="h-5 w-5 text-primary" />
                    <CardTitle className="text-base">{slot.title}</CardTitle>
                  </div>
                  <CardDescription>{slot.description}</CardDescription>
                </CardHeader>
                <CardContent>
                  <ModelSelector
                    modelType={candidateType}
                    value={current?.modelId}
                    onChange={(modelId) => handleSetDefault(slot.key, modelId)}
                    allowDefault={false}
                    disabled={setDefaultMutation.isPending}
                    placeholder={slot.placeholder}
                    className="h-9 text-sm"
                  />
                </CardContent>
              </Card>
            )
          })}
        </div>
      </div>
    </ScrollArea>
  )
}
