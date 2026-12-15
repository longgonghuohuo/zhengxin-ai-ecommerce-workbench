import { AttachmentInteraction } from './attachment-interaction'
import { hasAttachmentDrag, readAttachmentTransfer, type AttachmentReference } from '../utils/attachment-transfer'
import React, { useRef, useEffect, useCallback, useState, useMemo } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  PaperclipIcon,
  X,
  Loader2,
  FileIcon,
  FileVideoIcon,
  FileAudioIcon,
  FileTextIcon,
  ImageIcon,
  AtSign,
  Bot,
  Plus,
  Folder,
  FolderPlus,
  Check,
  ArrowUp,
  Square,
  Sparkles,
  Blocks,
  Globe,
  Quote,
  ChevronDown,
  Video,
  Music,
  AudioLines,
  UserSquare,
  PersonStanding,
  SlidersHorizontal,
  Rocket,
} from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'
import { Badge } from '@/components/ui/badge'
import { getErrorMessage } from '@/lib/http-error'
import { cn } from '@/lib/utils'
import { toast } from 'sonner'
import useArtifactStore, { STREAMING_ARTIFACT_KEY } from '../store/use-artifact-store'
import {
  uploadFileDirectlyToQiniu,
  type ChatRequest as ChatRequestPayload,
  type ChatMessagePart,
  type MessageResponse as AgentMessage,
  type SessionExpert,
  getAgentMessageHistory,
  openAgentChatStream,
  getSessionExperts,
  getProjectList,
  createProject,
  cancelAgentChat,
  type Project,
} from '../api'
import { getMentionSubjects, type MentionSubject } from '../api/subject'
import { getChatFileSizeLimitMB, isChatFileWithinSizeLimit } from '../utils/chat-file-size'
import { updateAgentSession } from '../api/agent-session'
import { getAllAgentSkills } from '../api/agent-skill'
import { getMcpServerList } from '../mcp/api'
import type { AgentSkill } from '../types/agent-skill'
import type { McpServer } from '../mcp/types/mcp'
import { getAllModels } from '@/plugins/model-manager/api/model-new'
import { getDefaults } from '@/plugins/model-manager/api/default'
import type { AgentVariable, MessageStep } from '../types'
import { validateRequiredVariables } from './agent-variable-fill'
import { Input } from '@/components/ui/input'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandItem,
  CommandList,
} from '@/components/ui/command'
import { Popover, PopoverContent, PopoverAnchor, PopoverTrigger } from '@/components/ui/popover'
import {
  DropdownMenu,
  DropdownMenuTrigger,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuCheckboxItem,
  DropdownMenuSeparator,
  DropdownMenuSub,
  DropdownMenuSubTrigger,
  DropdownMenuSubContent,
  DropdownMenuPortal,
} from '@/components/ui/dropdown-menu'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog'
import { Tooltip, TooltipTrigger, TooltipContent } from '@/components/ui/tooltip'
import { HIDDEN_TOOL_NAMES } from './tool-call-output'
import { prettyAgentName } from '../hooks/use-chat-sse'
import type { ReasoningMode } from './reasoning-mode-selector'
import { ModelEffortSelector } from './model-effort-selector'
import type { AllModelInfo } from '@/plugins/model-manager/types'

/** Claude 力度档位：思考选择器在 Claude 模型下的合法取值(用于切换模型时校验/重置) */
const CLAUDE_REASONING_MODES: ReasoningMode[] = ['low', 'medium', 'high', 'xhigh', 'max']

/** 思考档位按 agent 持久化(类 claude.ai)：重挂/刷新/落地页→会话切换都不丢用户选择 */
const REASONING_MODE_STORE_PREFIX = 'agent-reasoning-mode:'
const ALL_REASONING_MODES: ReasoningMode[] = ['off', 'standard', 'deep', ...CLAUDE_REASONING_MODES]
const readStoredReasoningMode = (agentUUID: string): ReasoningMode | null => {
  try {
    const v = localStorage.getItem(REASONING_MODE_STORE_PREFIX + agentUUID)
    return v && (ALL_REASONING_MODES as string[]).includes(v) ? (v as ReasoningMode) : null
  } catch {
    return null
  }
}
const writeStoredReasoningMode = (agentUUID: string, mode: ReasoningMode) => {
  try {
    localStorage.setItem(REASONING_MODE_STORE_PREFIX + agentUUID, mode)
  } catch {
    /* 隐私模式等存储不可用时静默降级为会话内状态 */
  }
}

// Define file attachment interfaces
interface FileAttachment {
  id: number
  name: string
  size: number
  type: string
  url: string
  status: 'uploading' | 'success' | 'error'
  file?: File
  /** 大段粘贴文本收成的附件(类 Claude PASTED 卡)：存前几行做卡片预览 */
  pastedPreview?: string
}

/** 粘贴文本超过该长度时不入输入框，收成 PASTED 附件卡（对齐 Claude 的行为） */
const PASTE_AS_FILE_THRESHOLD = 1200

interface ChatInputTool {
  id: string
  name: string
  displayName?: string
  arguments?: string
  output?: string
  status?: string
}

interface ChatInputExtra extends Record<string, unknown> {
  currentToolCall?: {
    id?: string
    name?: string
    displayName?: string
    arguments?: string
    status?: string
    progress?: number
    progressMessage?: string
  }
  tools?: ChatInputTool[]
  reasoningContent?: string
  /**
   * 执行时间线有序步骤：流式时按 reasoning / tool_start / tool_end 事件自建，
   * 与后端落库的 agent_message.steps 同结构（{type,text?,name?,arguments?,output?}）。
   * ChatMessage 检测到 steps 时改用 ThoughtTimeline 穿插渲染。
   */
  steps?: MessageStep[]
}

/** 流式收到 reasoning 增量：尾步是 reasoning 就拼接，否则 push 新 reasoning step。 */
const appendReasoningStep = (
  steps: MessageStep[] | undefined,
  delta: string
): MessageStep[] => {
  const next = steps ? [...steps] : []
  const last = next[next.length - 1]
  if (last && last.type === 'reasoning') {
    next[next.length - 1] = { type: 'reasoning', text: last.text + delta }
  } else {
    next.push({ type: 'reasoning', text: delta })
  }
  return next
}

/** 流式收到正文增量：尾步是 text 就拼接，否则 push 新 text step（与工具穿插保序）。 */
const appendTextStep = (
  steps: MessageStep[] | undefined,
  delta: string
): MessageStep[] => {
  const next = steps ? [...steps] : []
  const last = next[next.length - 1]
  if (last && last.type === 'text') {
    next[next.length - 1] = { type: 'text', text: last.text + delta }
  } else {
    next.push({ type: 'text', text: delta })
  }
  return next
}

/** 流式收到 reasoning_summary：把快速模型生成的动作名回填到对应 reasoning step。 */
const applyReasoningSummaryStep = (
  steps: MessageStep[] | undefined,
  stepIndex: number | undefined,
  summary: string
): MessageStep[] => {
  const next = steps ? [...steps] : []
  let idx =
    typeof stepIndex === 'number' && next[stepIndex]?.type === 'reasoning' ? stepIndex : -1
  if (idx < 0) {
    // 下标对不上(多段/多agent 场景)：回填最后一个还没摘要的 reasoning step
    for (let i = next.length - 1; i >= 0; i -= 1) {
      const s = next[i]
      if (s.type === 'reasoning' && !s.summary) {
        idx = i
        break
      }
    }
  }
  if (idx >= 0) {
    const target = next[idx]
    if (target.type === 'reasoning') next[idx] = { ...target, summary }
  }
  return next
}

/** 流式收到 tool_start：按发生顺序 push 一个 tool step，用 id 记位供 tool_end 回填 output。 */
const pushToolStartStep = (
  steps: MessageStep[] | undefined,
  tool: { id?: string; name?: string; arguments?: string }
): MessageStep[] => {
  const next = steps ? [...steps] : []
  next.push({
    type: 'tool',
    name: tool.name || '',
    arguments: tool.arguments || '',
    id: tool.id || '',
  })
  return next
}

/** 流式收到 tool_end：按 id 回填该 tool step 的 output（找不到 id 则回填最后一个未完成的 tool step）。 */
const fillToolEndStep = (
  steps: MessageStep[] | undefined,
  tool: { id?: string; name?: string; output?: string }
): MessageStep[] => {
  const next = steps ? [...steps] : []
  let idx = -1
  if (tool.id) {
    idx = next.findIndex((s) => s.type === 'tool' && s.id === tool.id)
  }
  if (idx < 0) {
    // 兜底：回填最后一个还没 output 的 tool step
    for (let i = next.length - 1; i >= 0; i -= 1) {
      const s = next[i]
      if (s.type === 'tool' && !s.output) {
        idx = i
        break
      }
    }
  }
  if (idx >= 0) {
    const target = next[idx]
    if (target.type === 'tool') {
      next[idx] = { ...target, output: tool.output || '' }
    }
  } else {
    // 没匹配到 start（极少见，如直接收到 end），补一个完整 tool step
    next.push({ type: 'tool', name: tool.name || '', output: tool.output || '' })
  }
  return next
}

/** 流式收到 artifact：作为执行时间线的一步内联进 steps（同 artifactId 已存在则更新版本）。 */
const pushArtifactStep = (
  steps: MessageStep[] | undefined,
  a: {
    artifactId: string
    artifactVersion?: number
    artifactTitle?: string
    artifactType?: string
  }
): MessageStep[] => {
  const next = steps ? [...steps] : []
  const stepObj: MessageStep = {
    type: 'artifact',
    artifactId: a.artifactId,
    artifactVersion: a.artifactVersion,
    artifactTitle: a.artifactTitle,
    artifactType: a.artifactType,
  }
  const idx = next.findIndex(
    (s) => s.type === 'artifact' && s.artifactId === a.artifactId
  )
  if (idx >= 0) next[idx] = stepObj
  else next.push(stepObj)
  return next
}

export interface ChatInputProps {
  agent: {
    ID: number
    name: string
    avatar?: string | null
    uuid: string
    reasoningSupported?: boolean | null
    reasoningEffortSupported?: boolean | null
    // Claude effort 档位(低~最大)支持：与 reasoningEffortSupported(OpenAI 三档)互斥展示
    claudeEffortSupported?: boolean | null
    // 模型是否支持视觉(图片输入)：显式 false 时禁用图片上传
    visionSupported?: boolean | null
    // 生图模型(mm_model DB ID)：非空表示该 agent 开启生图 → 显示 @主体/图片模式入口
    imageGenLLMID?: string | number | null
    // 输入引导：无 placeholderOverride 时作为输入框 placeholder（教用户第一条消息发什么）
    inputGuide?: string | null
  }
  sessionId: string
  /** 调试会话：随消息下发 isDebug，后端建 is_debug 会话（不入会话列表/不入记忆） */
  isDebug?: boolean
  onSessionIdCreated?: (newSessionId: string) => void
  /** 新会话的第一轮对话完成后的回调 */
  onFirstReplyComplete?: () => void
  /** 流式消息状态变化回调，用于协调父级消息查询 */
  onStreamingChange?: (isStreaming: boolean) => void
  /** @专家：本会话所属项目（群聊）ID，用于解析项目群成员作为可@专家 */
  projectID?: number
  /** 当前会话默认生效的模型(agent / 项目组长)：模型选择器未显式切换时展示它作为兜底 */
  defaultModel?: AllModelInfo | null
  /** 本会话已保存的模型 override(session.llmID)：用于初始化模型选择器，切换会话时同步 */
  sessionModelId?: number | null
  /**
   * 生成式 UI(A2UI) 交互：注册一个「直接发送文本」的方法给父组件，
   * 供 UI button 点击时把 action 文本作为一条新用户消息发送。
   */
  onRegisterSend?: (sendText: (text: string) => void) => void
  /**
   * 注册一个「填充输入框文本」的方法给父组件（不发送）。
   * 用于新对话落地页的快捷入口：点击后把起始提示词填进输入框，光标置末尾，用户接着补充再发。
   */
  onRegisterSetText?: (setText: (text: string) => void) => void
  /**
   * 注册一个「设置引用图」的方法给父组件（不发送）。
   * 生图卡点「引用」时调用：把该图 URL 作为引用图带进输入框上方，
   * 等用户输入指令后随消息一并发出，让后端生图工具据此改图。
   */
  onRegisterQuote?: (quote: (url: string, label?: string) => void) => void
  /**
   * 注册一个「设置引用文本」的方法给父组件（不发送）。
   * 消息列表选中文字点「引用」时调用：选中文本作为引用块带进输入框上方，
   * 随下一条消息以 Markdown 引用块形式发出（Claude Reply 式精确锚定追问）。
   */
  onRegisterQuoteText?: (quote: (text: string) => void) => void
  /** 项目内「开始新对话」带来的首条消息：会话就绪后自动发送一次（仅本次挂载生效） */
  initialMessage?: string
  /** 首条消息真正发出后回调（父级据此清空 initialMessage，避免重发） */
  onInitialMessageSent?: () => void
  /** 开场变量定义：新会话首条消息前校验必填项 */
  variableDefs?: AgentVariable[]
  /** 开场变量填写值：新会话首条消息随请求下发，后端持久化到会话 */
  variableValues?: Record<string, string>
  /** 本会话临时启用的技能名(session.sessionSkillNames)：初始化「+」菜单勾选，切换会话时同步 */
  sessionSkillNames?: string[] | null
  /** 本会话临时启用的连接器(MCP)ID(session.sessionMcpIDs)：初始化「+」菜单勾选 */
  sessionMcpIDs?: number[] | null
  /** 本会话联网搜索开关(session.webSearchEnabled)：null/undefined = 默认开启 */
  webSearchEnabled?: boolean | null
  /**
   * 即梦式「创作类型」下拉开关：默认 undefined/false，保持原「图片模式」toggle 不变(其它对话页零影响)。
   * 仅「AI 创作台」传 true 时，把图片模式 toggle 升级为「创作类型」下拉(Agent/图片/视频/音乐/配音/数字人/动作模仿)。
   */
  creationTypeSelector?: boolean
  /**
   * 输入框 placeholder 覆盖：传入则覆盖内置逻辑(创作台传即梦文案)；不传保持原有 placeholder。
   */
  placeholderOverride?: string
  /**
   * 「创作类型」下拉里选中「音乐/配音/数字人/动作模仿」这类非对话工具时的回调：
   * 由创作台接住切到「生成」区块对应表单；未传则 toast 提示。仅 creationTypeSelector 开启时生效。
   */
  onCreationTypeToForm?: (mode: FormCreationType) => void
  /** 渐进披露模式：空闲时紧凑，聚焦、草稿、附件或生成中展开 */
  focusExpandable?: boolean
}

// Supported image formats
const SUPPORTED_IMAGE_FORMATS = ['image/png', 'image/jpeg', 'image/gif', 'image/webp']
const CHAT_FILE_ACCEPT = '.xlsx,.xls,.csv,.pdf,.doc,.docx,.txt'
const CHAT_FILE_ACCEPT_WITH_IMAGE = `image/*,video/*,audio/*,${CHAT_FILE_ACCEPT}`
const CHAT_FILE_ACCEPT_NO_IMAGE = `video/*,audio/*,${CHAT_FILE_ACCEPT}`

// 联网搜索「新对话默认值」缓存在浏览器：用户上次的开/关偏好会被记住，作为下次新对话的默认。
// 已有会话仍以会话已存值(session.webSearchEnabled)为准，此缓存只影响无会话存值的新对话。
const WEB_SEARCH_DEFAULT_KEY = 'agent:webSearchDefault'
const readWebSearchDefault = (): boolean => {
  try {
    const v = localStorage.getItem(WEB_SEARCH_DEFAULT_KEY)
    return v === null ? true : v === '1'
  } catch {
    return true
  }
}
const writeWebSearchDefault = (on: boolean) => {
  try {
    localStorage.setItem(WEB_SEARCH_DEFAULT_KEY, on ? '1' : '0')
  } catch {
    /* localStorage 不可用(隐私模式等)时忽略 */
  }
}

/** 对话内直接生成的创作模式(会随消息以 creationMode 下发，值与后端 creationMode 对齐) */
type InChatCreationMode = 'agent' | 'image' | 'video' | 'music' | 'voice' | 'digital_human'
/** 无对话工具的创作类型(后端暂无能力，选中仅提示) */
type FormCreationType = 'action'
type CreationType = InChatCreationMode | FormCreationType

/** 即梦式「创作类型」下拉的选项定义（仅 creationTypeSelector 开启时使用）。
 *  对齐即梦：全部创作类型都留在同一对话输入框内(inChat)，选中即切 creationMode，本轮直接生成、结果内联；
 *  动作模仿后端暂无能力，保留占位(选中仅提示)。 */
const CREATION_TYPE_OPTIONS: {
  key: CreationType
  label: string
  icon: typeof Sparkles
  /** true=对话内直接生成(切 creationMode)；false=占位(仅提示) */
  inChat: boolean
  /** 该模态输入框的占位示例(对齐即梦：占位随模态变) */
  placeholder?: string
}[] = [
  {
    key: 'agent',
    label: 'Agent 模式',
    icon: Sparkles,
    inChat: true,
    placeholder: '输入想法、剧本或上传参考，支持 "/" 使用技能，@ 添加主体，和 Agent 一起创作',
  },
  { key: 'image', label: '图片生成', icon: ImageIcon, inChat: true, placeholder: '描述你想要的画面，例如：一只戴墨镜的柴犬在海边冲浪，胶片质感' },
  { key: 'video', label: '视频生成', icon: Video, inChat: true, placeholder: '描述你想要的视频，例如：镜头缓缓推进，樱花在春风中飘落' },
  { key: 'music', label: '音乐生成', icon: Music, inChat: true, placeholder: '描述你想要的音乐，例如：一首轻快的夏日流行歌，钢琴+原声吉他' },
  { key: 'voice', label: '配音生成', icon: AudioLines, inChat: true, placeholder: '输入要合成配音的文本，可指定音色与情感' },
  { key: 'digital_human', label: '数字人', icon: UserSquare, inChat: true, placeholder: '输入数字人要念的文本，让你的数字人形象开口口播' },
  { key: 'action', label: '动作模仿', icon: PersonStanding, inChat: false, placeholder: '动作模仿即将上线' },
]

/** 各模态「专属控件」选项（对齐即梦：底栏随模态显示比例/数量/时长/音色等） */
type PillOption = { value: string; label: string }
const IMG_ASPECTS: PillOption[] = [
  { value: 'auto', label: '自动' },
  { value: '1:1', label: '1:1' },
  { value: '16:9', label: '16:9' },
  { value: '9:16', label: '9:16' },
  { value: '4:3', label: '4:3' },
  { value: '3:4', label: '3:4' },
]
const IMG_COUNTS: PillOption[] = [1, 2, 3, 4].map((n) => ({ value: String(n), label: `${n} 张` }))
const VID_ASPECTS: PillOption[] = [
  { value: '16:9', label: '16:9' },
  { value: '9:16', label: '9:16' },
  { value: '1:1', label: '1:1' },
]
const VID_DURATIONS: PillOption[] = [
  { value: '5', label: '5 秒' },
  { value: '8', label: '8 秒' },
  { value: '10', label: '10 秒' },
]
const MUSIC_DURATIONS: PillOption[] = [
  { value: 'auto', label: '智能时长' },
  { value: 'short', label: '短' },
  { value: 'full', label: '完整' },
]
const VOICE_PRESETS: PillOption[] = [
  { value: 'female-shaonv', label: '少女音' },
  { value: 'male-qn-jingying', label: '精英青年' },
  { value: 'male-qn-qingse', label: '青涩青年' },
  { value: 'audiobook_female_1', label: '女声书' },
  { value: 'audiobook_male_1', label: '男声书' },
  { value: 'presenter_female', label: '女主持' },
]

/** 即梦式「专属控件」胶囊：label + 当前值 + 下拉切换（描边样式，与底排 pill 一致） */
const ControlPill = ({
  label,
  value,
  options,
  onChange,
  disabled,
}: {
  label: string
  value: string
  options: PillOption[]
  onChange: (v: string) => void
  disabled?: boolean
}) => {
  const cur = options.find((o) => o.value === value)
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button
          type="button"
          variant="outline"
          size="sm"
          disabled={disabled}
          className="h-9 gap-1 rounded-lg border-border px-2.5 text-sm"
        >
          <span className="text-muted-foreground/70">{label}</span>
          <span className="font-medium text-foreground">{cur?.label ?? value}</span>
          <ChevronDown className="h-3 w-3 opacity-60" />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="start" side="top" className="min-w-[8rem]">
        {options.map((o) => (
          <DropdownMenuItem key={o.value} onSelect={() => onChange(o.value)} className="gap-2">
            <span className="flex-1">{o.label}</span>
            {o.value === value && <Check className="h-4 w-4 text-primary" />}
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}

// Get icon for file type
const getFileIcon = (type: string) => {
  if (type.startsWith('image/')) return ImageIcon
  if (type.startsWith('video/')) return FileVideoIcon
  if (type.startsWith('audio/')) return FileAudioIcon
  if (type.includes('pdf') || type.includes('document') || type.includes('text'))
    return FileTextIcon
  return FileIcon
}

export function ShadcnChatInput({
  agent,
  sessionId,
  isDebug,
  onSessionIdCreated,
  onFirstReplyComplete,
  onStreamingChange,
  projectID,
  defaultModel,
  sessionModelId,
  onRegisterSend,
  onRegisterSetText,
  onRegisterQuote,
  onRegisterQuoteText,
  initialMessage,
  onInitialMessageSent,
  variableDefs,
  variableValues,
  sessionSkillNames,
  sessionMcpIDs,
  webSearchEnabled,
  creationTypeSelector,
  placeholderOverride,
  focusExpandable,
}: ChatInputProps) {
  const queryClient = useQueryClient()
  const fileInputRef = useRef<HTMLInputElement | null>(null)
  const textareaRef = useRef<HTMLTextAreaElement | null>(null)
  const containerRef = useRef<HTMLDivElement>(null)
  const scrollDebounceRef = useRef<NodeJS.Timeout | null>(null)

  // State management
  const [messageContent, setMessageContent] = useState<string>('')
  // 创作台各模态「专属控件」的取值（对齐即梦：底栏随模态显示比例/数量/时长/音色）
  const [imgAspect, setImgAspect] = useState('auto')
  const [imgCount, setImgCount] = useState('1')
  const [vidAspect, setVidAspect] = useState('16:9')
  const [vidDuration, setVidDuration] = useState('5')
  const [musicDuration, setMusicDuration] = useState('auto')
  const [voiceId, setVoiceId] = useState('female-shaonv')
  const [fileList, setFileList] = useState<FileAttachment[]>([])
  const [reasoningMode, setReasoningMode] = useState<ReasoningMode>('off')
  const [newSessionId, setNewSessionId] = useState<string>('')
  const [isStreamingActive, setIsStreamingActive] = useState(false)
  const [isDragging, setIsDragging] = useState(false)
  const [isWindowDragging, setIsWindowDragging] = useState(false)
  const [isComposerExpanded, setIsComposerExpanded] = useState(false)
  const windowDragCounter = useRef(0)
  const tempNewSessionId = useRef('')
  // 取消生成：保存本轮 fetch 的 AbortController，停止时 abort + 通知后端取消
  const abortRef = useRef<AbortController | null>(null)
  // artifact 流式节流：限制面板刷新频率，避免高频更新闪烁(最终 artifact 事件会补齐完整内容)
  const artifactStreamTsRef = useRef(0)

  // @专家：被选中的目标专家（本轮强制由该专家回答）；null=不指定，行为不变
  const [targetExpert, setTargetExpert] = useState<SessionExpert | null>(null)
  // @主体：已选中的生成主体。发送时把文本中的「@名称」替换为「[主体#id 名称]」结构化标记，
  // 后端 image_generator 工具契约据此把 id 转成 subject_ids(服务端解析参照图+还原要求)。
  const [selectedSubjects, setSelectedSubjects] = useState<MentionSubject[]>([])
  // 创作模式：agent=默认编排；image=图片模式(后端追加系统引导，本轮直接生图不闲聊)；video=视频模式(直接生成视频)。
  const [creationMode, setCreationMode] = useState<InChatCreationMode>('agent')
  // 引用图片(对标即梦「引用」)：点生图卡「引用」把该图带进输入框上方，
  // 用户接着输入指令发送时，作为一张 image 附件随消息下发，让后端生图工具据此改图。
  // 单张替换式：再次引用其它图直接替换旧引用(够用)。
  const [quotedImage, setQuotedImage] = useState<{ url: string; label?: string } | null>(null)
  // 引用文本(Claude Reply 式)：消息列表选中文字点「引用」后带进输入框上方，
  // 随下一条消息以 Markdown 引用块前缀发出；单条替换式，再次引用直接覆盖。
  const [quotedText, setQuotedText] = useState<string | null>(null)
  // @专家下拉显隐 + 触发时光标位置（用于把 @名字 插回文本）
  const [mentionOpen, setMentionOpen] = useState(false)
  const mentionAnchorRef = useRef<number>(0)
  // @专家下拉的高亮项下标(键盘上下移动 / Enter 选中)。焦点留在输入框，故自行维护高亮，不依赖 cmdk。
  const [mentionHighlight, setMentionHighlight] = useState(0)

  // 斜杠命令：在输入框行首打「/」唤出快捷面板(增加文件 / 启用技能)，与「+」菜单等价的快捷入口。
  const [slashOpen, setSlashOpen] = useState(false)
  const slashAnchorRef = useRef<number>(0) // 「/」在文本中的起始下标
  const [slashHighlight, setSlashHighlight] = useState(0)

  // @专家：拉取本会话可@的专家列表。
  // 需提前知道"有没有可@的专家"来决定是否显示 @专家 入口/提示，故不再等下拉打开才请求
  // （结果缓存 30s，单会话只发一次，开销可忽略）。无专家时整套 @专家 UI 都不出现。
  const effectiveSessionId = sessionId || tempNewSessionId.current || newSessionId
  const { data: experts = [] } = useQuery({
    queryKey: ['sessionExperts', effectiveSessionId || agent.uuid, projectID],
    queryFn: () =>
      getSessionExperts({
        sessionID: effectiveSessionId || undefined,
        agentUUID: agent.uuid || undefined,
        projectID,
      }),
    enabled: !!effectiveSessionId || !!agent.uuid,
    staleTime: 30_000,
  })
  const hasExperts = experts.length > 0

  // @主体：仅当 agent 配置了生图模型才拉主体库(组织级)；无权限/异常静默为空，不阻断聊天
  const imageGenEnabled = !!agent.imageGenLLMID && Number(agent.imageGenLLMID) > 0
  const { data: mentionSubjects = [] } = useQuery({
    queryKey: ['mentionSubjects'],
    queryFn: getMentionSubjects,
    enabled: imageGenEnabled,
    staleTime: 60_000,
    retry: false,
  })
  const hasSubjects = imageGenEnabled && mentionSubjects.length > 0

  // 即梦式「创作类型」下拉选中处理：对齐即梦——所有创作类型都留在同一对话输入框内，选中即切 creationMode，
  // 本轮直接调对应生成工具、结果内联。动作模仿后端暂无能力，仅提示占位(不切模式)。
  const handleCreationTypeSelect = useCallback((type: CreationType) => {
    if (type === 'action') {
      toast('动作模仿功能即将上线，敬请期待')
      return
    }
    // 纯净版：多模态创作依赖 ai_image_gen / digital_human 等业务插件的后端工具，
    // 未安装时选中只会让模型「无工具可调」。这里直接拦下并提示，装好插件后删掉这段即可。
    if (type !== 'agent') {
      toast('该创作模态需要安装对应的多模态插件（图像/视频/音乐生成），当前为纯净版')
      return
    }
    setCreationMode(type)
  }, [])
  // 触发按钮展示的当前对话内类型名
  const currentCreationTypeLabel =
    CREATION_TYPE_OPTIONS.find((o) => o.key === creationMode)?.label ?? 'Agent 模式'
  // 当前模态的占位示例(对齐即梦：占位随模态变)
  const currentCreationPlaceholder =
    CREATION_TYPE_OPTIONS.find((o) => o.key === creationMode)?.placeholder ??
    CREATION_TYPE_OPTIONS[0].placeholder ??
    ''

  // 把「专属控件」取值拼成一段追加到消息末尾的中文提示，让 Agent 传给对应生成工具的参数。
  // 只在非默认值时追加，保持消息干净(默认值由工具自行兜底)。
  const buildModeParamHint = useCallback((): string => {
    switch (creationMode) {
      case 'image': {
        const parts: string[] = []
        if (imgAspect !== 'auto') parts.push(`画面比例 ${imgAspect}`)
        if (imgCount !== '1') parts.push(`生成 ${imgCount} 张`)
        return parts.length ? `（${parts.join('，')}）` : ''
      }
      case 'video':
        return `（画面比例 ${vidAspect}，时长 ${vidDuration} 秒）`
      case 'music':
        return musicDuration === 'auto'
          ? ''
          : `（时长偏好：${musicDuration === 'short' ? '较短' : '完整'}）`
      case 'voice': {
        if (voiceId === 'female-shaonv') return ''
        const v = VOICE_PRESETS.find((o) => o.value === voiceId)
        return `（音色 ${v?.label ?? voiceId}，voice_id=${voiceId}）`
      }
      default:
        return ''
    }
  }, [creationMode, imgAspect, imgCount, vidAspect, vidDuration, musicDuration, voiceId])

  // 创作台底排「使用技能」pill：在文本行首插入「/」并唤起斜杠技能面板（等价用户手打 /）。
  // 打开面板延到下一帧：避开本次 pointerdown 被 Radix 当作「面板外点击」而即时关闭。
  const handleStudioSlashPill = useCallback(() => {
    setMentionOpen(false)
    setMessageContent((prev) => {
      const needsNewline = prev.length > 0 && !prev.endsWith('\n')
      const next = prev + (needsNewline ? '\n/' : '/')
      slashAnchorRef.current = next.length - 1
      requestAnimationFrame(() => {
        const el = textareaRef.current
        if (el) {
          el.focus()
          el.selectionStart = el.selectionEnd = next.length
        }
        setSlashOpen(true)
      })
      return next
    })
  }, [])

  // 创作台底排「@」pill：插入「@」并唤起 @专家/主体 浮层（无可@对象时仅插入字符）
  const handleStudioMentionPill = useCallback(() => {
    setSlashOpen(false)
    setMessageContent((prev) => {
      const needsSpace = prev.length > 0 && !/\s$/.test(prev)
      const next = prev + (needsSpace ? ' @' : '@')
      mentionAnchorRef.current = next.length - 1
      requestAnimationFrame(() => {
        const el = textareaRef.current
        if (el) {
          el.focus()
          el.selectionStart = el.selectionEnd = next.length
        }
        if (hasExperts || hasSubjects) setMentionOpen(true)
      })
      return next
    })
  }, [hasExperts, hasSubjects])

  // 「是否正在生成」从共享的消息缓存推导，而不是只看本组件的本地 isStreamingActive。
  // 这样即使输入框因布局切换/重挂导致本地状态丢失(孤儿流)，只要本会话缓存里有 isStreaming 的消息，
  // 显示中的输入框也能正确显示「停止」按钮。enabled:false 仅订阅缓存、不主动请求。
  const streamSessionId = sessionId || tempNewSessionId.current || newSessionId || ''
  const { data: cachedMessages } = useQuery<AgentMessage[]>({
    queryKey: ['chatMessages', streamSessionId],
    queryFn: () =>
      queryClient.getQueryData<AgentMessage[]>(['chatMessages', streamSessionId]) ?? [],
    enabled: false,
  })
  const hasStreamingMessage =
    Array.isArray(cachedMessages) && cachedMessages.some((m) => m.isStreaming)
  // 实际用于「显示停止按钮 / 禁用发送」的流式判定：本地状态 或 缓存里有流式消息
  const streaming = isStreamingActive || hasStreamingMessage

  // 若当前文本里已不再包含被选中专家的 @标记，则清掉 targetAgent（恢复默认行为）
  useEffect(() => {
    if (targetExpert && !messageContent.includes(`@${targetExpert.name}`)) {
      setTargetExpert(null)
    }
  }, [messageContent, targetExpert])

  // @专家：根据光标前 @ 之后的片段过滤专家
  const mentionQuery = useMemo(() => {
    if (!mentionOpen) return ''
    const frag = messageContent.slice(mentionAnchorRef.current + 1)
    return frag.split(/\s/)[0] || ''
  }, [mentionOpen, messageContent])

  const filteredExperts = useMemo(() => {
    const q = mentionQuery.toLowerCase()
    if (!q) return experts
    return experts.filter((e) => e.name.toLowerCase().includes(q))
  }, [experts, mentionQuery])

  // @主体：与专家同一浮层，按同一片段过滤；合并列表 = 专家在前 + 主体在后，键盘高亮在其上移动
  const filteredSubjects = useMemo(() => {
    if (!hasSubjects) return []
    const q = mentionQuery.toLowerCase()
    if (!q) return mentionSubjects
    return mentionSubjects.filter((s) => s.name.toLowerCase().includes(q))
  }, [hasSubjects, mentionSubjects, mentionQuery])
  const mentionItemsCount = filteredExperts.length + filteredSubjects.length

  // 文本里不再包含某主体的 @标记时，将其移出已选列表(与 targetExpert 清理逻辑同理)。
  // 按名称长度降序做「掩码消费」检测：先匹配长名并从文本中抠掉，再查短名——
  // 否则 @沙发垫 的存在会让已删除的 @沙发 误判为仍在(前缀重叠)。
  useEffect(() => {
    setSelectedSubjects((prev) => {
      if (prev.length === 0) return prev
      const sorted = [...prev].sort((a, b) => b.name.length - a.name.length)
      let masked = messageContent
      const present = new Set<number>()
      for (const s of sorted) {
        const token = `@${s.name}`
        if (masked.includes(token)) {
          present.add(s.ID)
          masked = masked.split(token).join(' ')
        }
      }
      const next = prev.filter((s) => present.has(s.ID))
      return next.length === prev.length ? prev : next
    })
  }, [messageContent])

  // 下拉打开 / 过滤结果变化时，把高亮重置到第一项
  useEffect(() => {
    setMentionHighlight(0)
  }, [mentionOpen, mentionQuery])

  const syncStreamingState = useCallback(
    (next: boolean) => {
      setIsStreamingActive(next)
      onStreamingChange?.(next)
    },
    [onStreamingChange]
  )

  const getMessageExtra = useCallback(
    (message: AgentMessage): ChatInputExtra =>
      (message.extra as ChatInputExtra | undefined) || {},
    []
  )

  // Format file size for display
  const formatFileSize = (bytes: number): string => {
    if (bytes === 0) return '0 Bytes'
    const k = 1024
    const sizes = ['Bytes', 'KB', 'MB', 'GB']
    const i = Math.floor(Math.log(bytes) / Math.log(k))
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
  }

  // Function to scroll chat to bottom
  const scrollChatToBottom = useCallback((force: boolean = false) => {
    requestAnimationFrame(() => {
      // Try to find the scroll area viewport used by ChatMessageList
      const scrollViewport = document.querySelector(
        '.chat-message-list-scroll-area [data-radix-scroll-area-viewport]'
      )
      if (scrollViewport) {
        // Check if auto-scroll is enabled (from ChatMessageList component)
        const autoScrollEnabled = scrollViewport.getAttribute('data-auto-scroll') !== 'false'

        // Only scroll if auto-scroll is enabled or if forced
        if (autoScrollEnabled || force) {
          const scrollHeight = scrollViewport.scrollHeight
          const clientHeight = scrollViewport.clientHeight
          const targetScroll = scrollHeight - clientHeight
          scrollViewport.scrollTop = targetScroll
        }
        return
      }

      // Fallback to the old selector if new one is not found
      const chatContainer = document.querySelector('.chat-messages-container')
      if (chatContainer) {
        const { scrollHeight, clientHeight } = chatContainer
        chatContainer.scrollTop = scrollHeight - clientHeight
      }
    })
  }, [])

  // ===== 「+」菜单：添加到项目 =====
  const [plusMenuOpen, setPlusMenuOpen] = useState(false)
  const [createProjectOpen, setCreateProjectOpen] = useState(false)
  const [newProjectName, setNewProjectName] = useState('')
  const [newProjectDesc, setNewProjectDesc] = useState('')

  // 项目列表：用于「添加到项目」菜单 + 解析当前会话所属项目名（chip 展示）
  const { data: projectListData } = useQuery({
    queryKey: ['projectList', 'chat-input'],
    queryFn: () => getProjectList({ page: 1, pageSize: 100 }),
    staleTime: 60_000,
  })
  const projects: Project[] = projectListData?.list ?? []
  const currentProject = projectID ? projects.find((p) => p.ID === projectID) : undefined

  const invalidateSessionQueries = useCallback(() => {
    queryClient.invalidateQueries({ queryKey: ['agentSession', sessionId] })
    queryClient.invalidateQueries({ queryKey: ['agentSessions'] })
    queryClient.invalidateQueries({ queryKey: ['projectSessions'] })
  }, [queryClient, sessionId])

  // 加入/移出项目：projectID>0 加入；0 移出
  const moveToProjectMutation = useMutation({
    mutationFn: (pid: number) => updateAgentSession({ sessionID: sessionId, projectID: pid }),
    onSuccess: (_d, pid) => {
      invalidateSessionQueries()
      toast.success(pid === 0 ? '已移出项目' : '已加入项目')
    },
    onError: (e: unknown) => toast.error(e instanceof Error ? e.message : '操作失败'),
  })

  // 新建项目并把当前会话加入
  const createProjectMutation = useMutation({
    mutationFn: (input: { name: string; description?: string }) => createProject(input),
    onSuccess: (proj: Project) => {
      queryClient.invalidateQueries({ queryKey: ['projectList'] })
      setCreateProjectOpen(false)
      setNewProjectName('')
      setNewProjectDesc('')
      if (proj?.ID && sessionId) moveToProjectMutation.mutate(proj.ID)
    },
    onError: (e: unknown) => toast.error(e instanceof Error ? e.message : '创建项目失败'),
  })
  const submitCreateProject = useCallback(() => {
    const name = newProjectName.trim()
    if (!name || createProjectMutation.isPending) return
    createProjectMutation.mutate({ name, description: newProjectDesc.trim() || undefined })
  }, [newProjectName, newProjectDesc, createProjectMutation])

  const menuItemCls =
    'flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-sm text-foreground transition-colors hover:bg-accent text-left disabled:opacity-50 disabled:pointer-events-none'

  // ===== 「+」菜单：会话级技能 / 连接器(MCP) / 联网搜索(类 Claude Skills/Connectors/Web search) =====
  // 勾选仅对本会话生效，叠加在 agent 配置之上；随消息下发(本轮生效)并持久化到会话(reload 回显)。
  const [selectedSkillNames, setSelectedSkillNames] = useState<string[]>(sessionSkillNames ?? [])
  const [selectedMcpIDs, setSelectedMcpIDs] = useState<number[]>(sessionMcpIDs ?? [])
  // 联网搜索开关：已有会话用会话已存值；新对话(无会话值)用浏览器缓存的上次偏好作默认(fallback 开启)。
  const [webSearchOn, setWebSearchOn] = useState<boolean>(
    webSearchEnabled ?? readWebSearchDefault()
  )
  // 代码沙箱 / 浏览器：始终默认开启且需要时自动调用(对齐 Claude)，不再作为可见开关——
  // 后端 nil 即默认开，故发送时直接省略这两个字段。

  // 切换会话时同步会话已存的偏好(与 selectedModelId 同一套时序)。
  const prevSessionForToolsRef = useRef(sessionId)
  useEffect(() => {
    const prev = prevSessionForToolsRef.current
    prevSessionForToolsRef.current = sessionId
    // 新对话首条消息后拿到 sessionId：把落地页已勾选的偏好持久化到新会话，避免重挂载丢失(同 llmID 处理)。
    if (!prev && sessionId) {
      const persist: Record<string, unknown> = {}
      if (selectedSkillNames.length > 0) persist.sessionSkillNames = selectedSkillNames
      if (selectedMcpIDs.length > 0) persist.sessionMcpIDs = selectedMcpIDs
      if (!webSearchOn) persist.webSearch = false
      if (Object.keys(persist).length > 0) {
        updateAgentSession({ sessionID: sessionId, ...persist })
          .then(() => queryClient.invalidateQueries({ queryKey: ['agentSession', sessionId] }))
          .catch(() => {})
      }
      return
    }
    setSelectedSkillNames(sessionSkillNames ?? [])
    setSelectedMcpIDs(sessionMcpIDs ?? [])
    // 会话有存值用存值；新对话(无存值)回落到浏览器缓存的上次偏好。
    setWebSearchOn(webSearchEnabled ?? readWebSearchDefault())
    // eslint-disable-next-line react-hooks/exhaustive-deps -- 仅在「会话切换/新会话诞生」时同步，本地勾选不作为触发依赖
  }, [sessionId, sessionSkillNames, sessionMcpIDs, webSearchEnabled])

  // 可选技能 / 连接器清单：菜单或斜杠面板打开时才拉取。
  const { data: allSkills = [] } = useQuery({
    queryKey: ['agentSkills', 'chat-input'],
    queryFn: () => getAllAgentSkills(),
    staleTime: 60_000,
    enabled: plusMenuOpen || slashOpen,
  })
  const availableSkills = useMemo(
    () => (allSkills as AgentSkill[]).filter((s) => s.status !== 0),
    [allSkills]
  )
  const { data: mcpListData } = useQuery({
    queryKey: ['mcpServerList', 'chat-input'],
    queryFn: () => getMcpServerList({ page: 1, pageSize: 100 }),
    staleTime: 60_000,
    enabled: plusMenuOpen,
  })
  // 已选技能的完整对象(用于 chip 展示描述)，容错技能已被删除的场景。
  const selectedSkills = useMemo(
    () =>
      selectedSkillNames.map(
        (name) =>
          (allSkills as AgentSkill[]).find((s) => s.name === name) ?? ({ name } as AgentSkill)
      ),
    [selectedSkillNames, allSkills]
  )
  const availableMcps = useMemo(
    () => ((mcpListData?.list ?? []) as McpServer[]).filter((m) => m.status === 1),
    [mcpListData]
  )

  // 勾选变更：立即更新本地 + 已有会话则持久化(reload 回显)；新会话仅本地保存，建会话后随首条消息落库。
  const persistSessionTools = useCallback(
    (patch: { sessionSkillNames?: string[]; sessionMcpIDs?: number[]; webSearch?: boolean }) => {
      if (!sessionId) return
      updateAgentSession({ sessionID: sessionId, ...patch })
        .then(() => queryClient.invalidateQueries({ queryKey: ['agentSession', sessionId] }))
        .catch(() => {})
    },
    [sessionId, queryClient]
  )

  const toggleSkill = useCallback(
    (name: string) => {
      setSelectedSkillNames((prev) => {
        const next = prev.includes(name) ? prev.filter((n) => n !== name) : [...prev, name]
        persistSessionTools({ sessionSkillNames: next })
        return next
      })
    },
    [persistSessionTools]
  )
  // 启用/移除单个技能(斜杠面板选中、chip 移除都走这里)，与「+」菜单勾选共用一份 selectedSkillNames。
  const addSkill = useCallback(
    (name: string) => {
      setSelectedSkillNames((prev) => {
        if (prev.includes(name)) return prev
        const next = [...prev, name]
        persistSessionTools({ sessionSkillNames: next })
        return next
      })
    },
    [persistSessionTools]
  )
  const removeSkill = useCallback(
    (name: string) => {
      setSelectedSkillNames((prev) => {
        if (!prev.includes(name)) return prev
        const next = prev.filter((n) => n !== name)
        persistSessionTools({ sessionSkillNames: next })
        return next
      })
    },
    [persistSessionTools]
  )
  const toggleMcp = useCallback(
    (id: number) => {
      setSelectedMcpIDs((prev) => {
        const next = prev.includes(id) ? prev.filter((n) => n !== id) : [...prev, id]
        persistSessionTools({ sessionMcpIDs: next })
        return next
      })
    },
    [persistSessionTools]
  )
  const toggleWebSearch = useCallback(() => {
    setWebSearchOn((prev) => {
      const next = !prev
      writeWebSearchDefault(next) // 缓存为新对话默认值(浏览器记住上次偏好)
      persistSessionTools({ webSearch: next }) // 已有会话则落库(reload 回显)
      return next
    })
  }, [persistSessionTools])

  // 浏览器实时观看：打开右侧实时面板(不再用模态弹窗)。AI 浏览时会自动打开(见 use-chat-sse)，
  // 这个按钮用于手动重新打开(关掉后想再看)。
  const openBrowserLive = useArtifactStore((s) => s.openBrowserLive)

  // ===== 斜杠命令面板：行首「/」唤出，快捷「增加文件」或启用技能 =====
  const slashQuery = useMemo(() => {
    if (!slashOpen) return ''
    const frag = messageContent.slice(slashAnchorRef.current + 1)
    return frag.split(/\s/)[0] || ''
  }, [slashOpen, messageContent])
  // 可选技能：排除已选，按片段过滤
  const slashSkills = useMemo(() => {
    const q = slashQuery.toLowerCase()
    return availableSkills.filter(
      (s) => !selectedSkillNames.includes(s.name) && (!q || s.name.toLowerCase().includes(q))
    )
  }, [availableSkills, selectedSkillNames, slashQuery])
  // 「增加文件」项：空片段恒显示，或片段命中别名
  const slashShowFile = useMemo(() => {
    const q = slashQuery.toLowerCase()
    return !q || 'add-files 增加文件 上传文件 图片 file'.toLowerCase().includes(q)
  }, [slashQuery])
  const slashItemsCount = (slashShowFile ? 1 : 0) + slashSkills.length
  useEffect(() => {
    setSlashHighlight(0)
  }, [slashOpen, slashQuery])

  // 从文本中抠掉行首的「/片段」(选中命令后清空触发词)，保留其后已输入的正文
  const stripSlashToken = useCallback(() => {
    const anchor = slashAnchorRef.current
    const caret = textareaRef.current?.selectionStart ?? messageContent.length
    const before = messageContent.slice(0, anchor)
    const after = messageContent.slice(caret)
    const next = (before + after).replace(/^\s+/, '')
    setMessageContent(next)
    return next
  }, [messageContent])

  // 斜杠选中「增加文件」→ 清触发词 + 打开文件选择器
  const handleSlashPickFile = useCallback(() => {
    stripSlashToken()
    setSlashOpen(false)
    requestAnimationFrame(() => fileInputRef.current?.click())
  }, [stripSlashToken])
  // 斜杠选中技能 → 启用该技能(渲染成 chip) + 清触发词
  const handleSlashPickSkill = useCallback(
    (name: string) => {
      addSkill(name)
      stripSlashToken()
      setSlashOpen(false)
      requestAnimationFrame(() => textareaRef.current?.focus())
    },
    [addSkill, stripSlashToken]
  )

  // ===== 模型选择器：本会话选用的模型 override（undefined/0 = 用默认模型）=====
  // 初始值取会话已保存的模型(session.llmID)；切换会话 / 加载到已保存模型时同步。
  const [selectedModelId, setSelectedModelId] = useState<number | undefined>(
    sessionModelId ?? undefined
  )
  const prevSessionIdRef = useRef(sessionId)
  useEffect(() => {
    const prevSessionId = prevSessionIdRef.current
    prevSessionIdRef.current = sessionId
    // 新对话首条消息后拿到 sessionId：若用户已在落地页选了模型，把选择持久化到会话，
    // 而不是被「同步会话已存模型(此时为空)」清回默认——否则第二轮开始会静默换回默认模型。
    if (!prevSessionId && sessionId && selectedModelId && selectedModelId > 0) {
      updateAgentSession({ sessionID: sessionId, llmID: selectedModelId })
        .then(() => {
          queryClient.invalidateQueries({ queryKey: ['agentSession', sessionId] })
        })
        .catch(() => {
          /* best-effort：失败则下轮回退默认，不打断对话 */
        })
      return
    }
    setSelectedModelId(sessionModelId ?? undefined)
    // eslint-disable-next-line react-hooks/exhaustive-deps -- selectedModelId 仅在「新会话诞生」瞬间读取，不作为触发依赖
  }, [sessionId, sessionModelId])

  // 切换模型：本地立即生效 + 持久化到会话(下次进来仍是这个模型)。新会话(无 sessionId)只本地保存，建会话后随消息下发。
  const handleModelChange = useCallback(
    (modelId: number) => {
      setSelectedModelId(modelId || undefined)
      if (sessionId) {
        updateAgentSession({ sessionID: sessionId, llmID: modelId || 0 })
          .then(() => {
            queryClient.invalidateQueries({ queryKey: ['agentSession', sessionId] })
          })
          .catch((e: unknown) =>
            toast.error(e instanceof Error ? e.message : '保存模型失败')
          )
      }
    },
    [sessionId, queryClient]
  )

  // 是否禁止上传图片：按「当前实际生效的模型」(切换后的 selectedModelId 优先，否则默认模型)的视觉能力判断，
  // 而不是 agent 默认模型——否则切到支持视觉的模型(如豆包)后仍误报「不支持上传图片」。
  const { data: llmModelsForVision = [] } = useQuery({
    queryKey: ['all-models', 'llm'],
    queryFn: () => getAllModels('llm'),
    staleTime: 5 * 60 * 1000,
  })
  // 视觉转述桥：配了「默认视觉模型」后，非视觉模型(如 DeepSeek)也能传图——后端用豆包等把图转述成文字
  // 塞进上下文，对话不断流。所以只要桥可用，就不该拦截上传。
  const { data: mmDefaults } = useQuery({
    queryKey: ['mm-defaults'],
    queryFn: getDefaults,
    staleTime: 5 * 60 * 1000,
  })
  const visionBridgeAvailable = !!mmDefaults?.vision?.model?.id
  const effectiveVisionModel =
    (selectedModelId && selectedModelId > 0
      ? llmModelsForVision.find((m) => m.id === selectedModelId)
      : undefined) ??
    defaultModel ??
    null
  // 只有「模型不识图」且「没有视觉转述桥兜底」时才拦截；未知按支持处理
  const imageUploadBlocked = effectiveVisionModel
    ? effectiveVisionModel.vision === false && !visionBridgeAvailable
    : false
  // 当前靠视觉桥转述(模型本身不识图但桥可用)：用于给上传按钮加一句友好提示
  const usingVisionBridge =
    !!effectiveVisionModel && effectiveVisionModel.vision === false && visionBridgeAvailable

  // 思考控件同样跟随「当前实际生效的模型」：切换会话模型后按该模型能力展示档位/决定是否下发 reasoningMode，
  // 而不是 agent 默认模型——否则从 GPT 切到 Claude 后仍只有三档(或反之档位失效)。
  const effectiveReasoningModel =
    selectedModelId && selectedModelId > 0
      ? (llmModelsForVision.find((m) => m.id === selectedModelId) ?? null)
      : null
  const effectiveReasoningEffortSupported = effectiveReasoningModel
    ? !!effectiveReasoningModel.reasoningEffortSupported
    : !!agent.reasoningEffortSupported
  const effectiveClaudeEffortSupported = effectiveReasoningModel
    ? !!effectiveReasoningModel.claudeEffortSupported
    : !!agent.claudeEffortSupported

  // Validate file before adding
  const validateFile = useCallback((file: Pick<File, 'name' | 'size' | 'type'>): boolean => {
    if (!isChatFileWithinSizeLimit(file)) {
      const maxSizeMB = getChatFileSizeLimitMB(file.type)
      toast.error(`文件“${file.name}”超过 ${maxSizeMB}MB 上限`)
      return false
    }

    if (imageUploadBlocked && file.type.startsWith('image/')) {
      toast.error('当前模型不支持上传图片')
      return false
    }

    if (file.type.startsWith('image/') && !SUPPORTED_IMAGE_FORMATS.includes(file.type)) {
      toast.error(`Unsupported image format: ${file.name}. Please use PNG, JPEG, GIF, or WEBP.`)
      return false
    }

    return true
  }, [imageUploadBlocked])

  // Handle files (both from drop and file input)
  const handleFiles = useCallback((files: File[], pastedPreview?: string) => {
    const newFiles: FileAttachment[] = []

    for (const file of files) {
      if (!validateFile(file)) continue

      const newFile: FileAttachment = {
        id: Date.now() + Math.random(),
        name: file.name,
        size: file.size,
        type: file.type,
        url: URL.createObjectURL(file),
        status: 'uploading',
        file: file,
        pastedPreview,
      }

      newFiles.push(newFile)

      // Upload to Qiniu
      uploadFileDirectlyToQiniu(file, 'chat-attachments')
        .then((finalUrl) => {
          setFileList((prev) =>
            prev.map((item) =>
              item.id === newFile.id ? { ...item, status: 'success', url: finalUrl } : item
            )
          )
        })
        .catch((err) => {
          console.error('Error uploading file:', err)
          setFileList((prev) =>
            prev.map((item) => (item.id === newFile.id ? { ...item, status: 'error' } : item))
          )
          toast.error(`上传失败：${file.name}`)
        })
    }

    setFileList((prev) => [...prev, ...newFiles])
  }, [validateFile])

  const handleAttachment = useCallback((attachment: AttachmentReference) => {
    if (!validateFile({ ...attachment, size: attachment.size ?? 0 })) return
    setFileList(prev => [...prev, { ...attachment, size: attachment.size ?? 0, id: Date.now() + Math.random(), status: 'success' }])
    textareaRef.current?.focus()
  }, [validateFile])

  // Handle file input change
  const handleFileInputChange = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      const files = e.target.files
      if (files && files.length > 0) {
        handleFiles(Array.from(files))
      }
      // Reset input
      e.target.value = ''
    },
    [handleFiles]
  )

  // Handle file deletion
  const handleFileDelete = useCallback((id: number) => {
    setFileList((prev) => prev.filter((file) => file.id !== id))
  }, [])

  // Drag and drop handlers
  const handleDragEnter = useCallback((e: React.DragEvent) => {
    e.preventDefault()
    e.stopPropagation()
    if (hasAttachmentDrag(e.dataTransfer)) setIsDragging(true)
  }, [])

  const handleDragLeave = useCallback((e: React.DragEvent) => {
    e.preventDefault()
    e.stopPropagation()
    const rect = containerRef.current?.getBoundingClientRect()
    if (rect) {
      const { clientX, clientY } = e
      if (
        clientX <= rect.left ||
        clientX >= rect.right ||
        clientY <= rect.top ||
        clientY >= rect.bottom
      ) {
        setIsDragging(false)
      }
    }
  }, [])

  const handleDragOver = useCallback((e: React.DragEvent) => {
    e.preventDefault()
    e.stopPropagation()
  }, [])

  const handleDrop = useCallback(
    (e: React.DragEvent) => {
      e.preventDefault()
      e.stopPropagation()
      setIsDragging(false)
      setIsWindowDragging(false)
      windowDragCounter.current = 0
      const attachment = readAttachmentTransfer(e.dataTransfer, 'drop')
      if (attachment) { handleAttachment(attachment); return }

      const files = Array.from(e.dataTransfer.files)
      if (files.length > 0) {
        handleFiles(files)
      }
    },
    [handleFiles, handleAttachment]
  )

  // 窗口级拖拽：拖文件到页面任意处都能接收（Claude 体验），松手落到任意位置即入队
  useEffect(() => {
    // 同时接收本地文件和历史附件的自定义/HTML/URI 拖拽格式
    const hasFiles = (e: DragEvent) =>
      hasAttachmentDrag(e.dataTransfer)

    const onDragEnter = (e: DragEvent) => {
      if (!hasFiles(e)) return
      e.preventDefault()
      windowDragCounter.current += 1
      setIsWindowDragging(true)
    }
    const onDragOver = (e: DragEvent) => {
      if (!hasFiles(e)) return
      e.preventDefault()
      if (e.dataTransfer) e.dataTransfer.dropEffect = 'copy'
    }
    const onDragLeave = (e: DragEvent) => {
      if (!hasFiles(e)) return
      windowDragCounter.current -= 1
      if (windowDragCounter.current <= 0) {
        windowDragCounter.current = 0
        setIsWindowDragging(false)
      }
    }
    const onDrop = (e: DragEvent) => {
      if (!hasFiles(e)) return
      e.preventDefault()
      windowDragCounter.current = 0
      setIsWindowDragging(false)
      setIsDragging(false)
      const attachment = e.dataTransfer && readAttachmentTransfer(e.dataTransfer, 'drop')
      if (attachment) { handleAttachment(attachment); return }
      const files = Array.from(e.dataTransfer?.files ?? [])
      if (files.length > 0) handleFiles(files)
    }

    const onDragEnd = () => {
      windowDragCounter.current = 0
      setIsWindowDragging(false)
      setIsDragging(false)
    }
    window.addEventListener('dragend', onDragEnd)
    window.addEventListener('dragenter', onDragEnter)
    window.addEventListener('dragover', onDragOver)
    window.addEventListener('dragleave', onDragLeave)
    window.addEventListener('drop', onDrop)
    return () => {
      window.removeEventListener('dragend', onDragEnd)
      window.removeEventListener('dragenter', onDragEnter)
      window.removeEventListener('dragover', onDragOver)
      window.removeEventListener('dragleave', onDragLeave)
      window.removeEventListener('drop', onDrop)
    }
  }, [handleFiles, handleAttachment])

  // Handle paste event
  const handlePaste = useCallback(
    (e: React.ClipboardEvent) => {
      const attachment = readAttachmentTransfer(e.clipboardData, 'paste')
      if (attachment) { e.preventDefault(); handleAttachment(attachment); return }
      const items = e.clipboardData.items
      const files: File[] = []

      for (let i = 0; i < items.length; i++) {
        const item = items[i]
        if (item.kind === 'file') {
          const file = item.getAsFile()
          if (file) {
            files.push(file)
          }
        }
      }

      if (files.length > 0) {
        e.preventDefault()
        handleFiles(files)
        return
      }

      // 大段文本粘贴：不灌进输入框(撑爆输入区)，收成 PASTED 附件卡(对齐 Claude)。
      // 走既有附件上传管道(.txt 上七牛)，后端 File2Markdown 会把内容展开喂给模型。
      const text = e.clipboardData.getData('text')
      if (text && text.length > PASTE_AS_FILE_THRESHOLD) {
        e.preventDefault()
        const ts = new Date()
        const name = `粘贴文本-${String(ts.getHours()).padStart(2, '0')}${String(ts.getMinutes()).padStart(2, '0')}${String(ts.getSeconds()).padStart(2, '0')}.txt`
        const file = new File([text], name, { type: 'text/plain' })
        handleFiles([file], text.slice(0, 240))
      }
    },
    [handleFiles, handleAttachment]
  )

  // Build message content with text and files
  const buildMessageContent = useCallback((): ChatMessagePart[] => {
    const contentArray: ChatMessagePart[] = []

    if (messageContent.trim()) {
      // @主体：把展示用的「@名称」替换为结构化标记「[主体#id 名称]」(后端工具契约)。
      // 按名称长度降序替换：先长后短，防止 @猫 先替换把 @猫咪 拆成 [主体#x 猫]咪(前缀重叠错标)。
      let text = messageContent.trim()
      const sorted = [...selectedSubjects].sort((a, b) => b.name.length - a.name.length)
      sorted.forEach((s) => {
        text = text.split(`@${s.name}`).join(`[主体#${s.ID} ${s.name}]`)
      })
      // 引用文本：以 Markdown 引用块前缀拼进消息——用户气泡按 blockquote 渲染出引用样式，
      // 模型也能明确知道追问锚定的是上一条回复中的哪段话。
      if (quotedText) {
        const quoteBlock = quotedText
          .split('\n')
          .map((l) => `> ${l}`)
          .join('\n')
        text = `${quoteBlock}\n\n${text}`
      }
      // 创作台「专属控件」参数：追加到消息末尾，供 Agent 传给生成工具(仅非默认值时追加)
      const modeHint = buildModeParamHint()
      if (modeHint) text = `${text} ${modeHint}`
      contentArray.push({
        type: 'text',
        text,
      })
    }

    fileList.forEach((file) => {
      if (file.status !== 'success') return

      const contentType = file.type.startsWith('image/')
        ? 'image_url'
        : file.type.startsWith('audio/')
          ? 'audio_url'
          : file.type.startsWith('video/')
            ? 'video_url'
            : 'file_url'

      if (contentType === 'image_url') {
        contentArray.push({
          type: 'image_url',
          text: '',
          name: file.name,
          image_url: { URL: file.url },
        } as ChatMessagePart)
      } else if (contentType === 'audio_url') {
        contentArray.push({
          type: 'audio_url',
          text: '',
          name: file.name,
          audio_url: { URL: file.url },
        } as ChatMessagePart)
      } else if (contentType === 'video_url') {
        contentArray.push({
          type: 'video_url',
          text: '',
          name: file.name,
          video_url: { URL: file.url },
        } as ChatMessagePart)
      } else {
        contentArray.push({
          type: 'file_url',
          text: '',
          name: file.name,
          file_url: { URL: file.url },
        } as ChatMessagePart)
      }
    })

    // 引用图片：作为一张 image 附件带进 content(同 fileList 里 image 附件结构)，
    // 让后端生图工具据此在这张图上继续改。
    if (quotedImage?.url) {
      contentArray.push({
        type: 'image_url',
        text: '',
        name: '引用图片',
        image_url: { URL: quotedImage.url },
      } as ChatMessagePart)
    }

    return contentArray
  }, [messageContent, fileList, selectedSubjects, quotedImage, quotedText, buildModeParamHint])

  // 新会话建成后：把落在空 key 的乐观消息迁到真实会话 key，并补齐历史。
  // 流式中不跑（会清掉正在写入的缓存）。
  //
  // 条件里必须容忍 sessionId === newSessionId：父级(ChatPage)在会话一创建就把 id 同步成
  // sessionId prop 了，若只判 `!sessionId`，这段迁移在「新对话首轮」永远不会执行——
  // 乐观消息就永久卡在 ['chatMessages','']，而视图已经改读 ['chatMessages',新id]，
  // 结果首轮对话整屏空白、刷新一次才出来（走 ?msg= 深链进来时尤其明显）。
  useEffect(() => {
    if (newSessionId && (!sessionId || sessionId === newSessionId) && !isStreamingActive) {
      const loadMessageHistory = async () => {
        try {
          const messages = await getAgentMessageHistory({
            sessionID: newSessionId,
          })

          const oldMessages = queryClient.getQueryData<AgentMessage[]>(['chatMessages', ''])

          // 服务端历史优先：它才是完整的一轮（工具步骤、造物指针都在），
          // 乐观消息只是本地拼的简版，拿它覆盖服务端会把执行时间线和造物卡片抹掉。
          // 只有服务端还没落库（返回空）时，才用乐观消息顶上，避免空白。
          if (messages && messages.length > 0) {
            queryClient.setQueryData(['chatMessages', newSessionId], messages)
          } else if (oldMessages && oldMessages.length > 0) {
            queryClient.setQueryData(
              ['chatMessages', newSessionId],
              oldMessages.map((msg) => ({ ...msg, sessionID: newSessionId })),
            )
          }
          // 迁移完就清空 key，别让这一轮残留到下一个新对话里（会串成一个对话）
          if (oldMessages && oldMessages.length > 0) {
            queryClient.setQueryData(['chatMessages', ''], [])
          }
        } catch (error) {
          console.error('Failed to load message history:', error)
        }
      }

      setTimeout(loadMessageHistory, 500)

      if (onSessionIdCreated) {
        onSessionIdCreated(newSessionId)
      }
    }
  }, [newSessionId, sessionId, queryClient, onSessionIdCreated, isStreamingActive])

  // 父级(ChatContent)切换/重置了会话身份时，清掉本地「临时会话 ref」。
  // 背景：ChatContent/ChatInput 现在不靠 key 重挂(为了流式中不被卸载)，所以本地的
  //   tempNewSessionId.current / newSessionId 不会随会话切换自动清空。若不清，点「新建对话」
  //   后(sessionId prop → '')这些 ref 仍指向上一个会话，下一条首条消息会被发去旧会话 →
  //   新对话误续旧会话。反之切到别的已有会话也要清，避免误用。
  // 关键：流式中(isStreamingActive)绝不重置——此时 sessionId prop 正由 ''→新建会话 id 变化，
  //   重置会把正在写入的会话 id 丢掉。流式中只更新 prevRef、跳过清理。
  const prevSessionIdPropRef = useRef<string>(sessionId)
  useEffect(() => {
    if (prevSessionIdPropRef.current === sessionId) return
    prevSessionIdPropRef.current = sessionId
    if (isStreamingActive) return
    tempNewSessionId.current = ''
    setNewSessionId('')
    // 创作模式是「本会话」的临时选择：切换会话/新建对话时重置回 Agent 模式，
    // 防止图片模式跨会话残留(在别的会话问普通问题却被系统引导直接出图)。
    setCreationMode('agent')
    setSelectedSubjects([])
    setQuotedImage(null) // 引用图是本会话临时态，切换会话/新建对话时清掉，避免跨会话残留
    setQuotedText(null) // 引用文本同理
    // 同时清掉「空 key 乐观消息缓冲」(新对话首条消息会先落在 ['chatMessages',''])。
    // 否则上一轮对话残留在 '' 里的消息，会在下一个新对话首条消息迁移(''→新会话id)时被一起带过去，
    // 造成「两个对话连在一起显示」(用户实测：先发你好→新建→发你在忙什么，两条对话被串成一个)。
    queryClient.setQueryData(['chatMessages', ''], [])
  }, [sessionId, isStreamingActive, queryClient])

  // agent 切换同样重置创作模式(不同 agent 的生图配置/语义不互通)
  useEffect(() => {
    setCreationMode('agent')
  }, [agent.uuid])

  // Send Message Mutation
  const sendMessageMutation = useMutation({
    mutationFn: async (overrideText?: string) => {
      // overrideText 由生成式 UI button 触发：直接以该文本作为内容发送，不读输入框/附件
      const isOverride = typeof overrideText === 'string' && overrideText.trim().length > 0

      if (!isOverride && !messageContent.trim() && fileList.length === 0) return null

      const content: ChatMessagePart[] = isOverride
        ? [{ type: 'text', text: overrideText!.trim() }]
        : buildMessageContent()
      if (content.length === 0) return null

      // @专家：仅普通发送时透传选中的 targetAgent；button 触发的交互不强制专家
      const targetAgent = !isOverride && targetExpert ? targetExpert.uuid : undefined

      syncStreamingState(true)

      const currentSessionId = sessionId || tempNewSessionId.current || newSessionId || ''

      const isNewConversation = !currentSessionId

      // 开场变量：新会话首条消息先校验必填项
      if (isNewConversation && (variableDefs?.length ?? 0) > 0) {
        const missing = validateRequiredVariables(variableDefs, variableValues || {})
        if (missing) {
          toast.error(`请先填写开场信息：${missing}`)
          syncStreamingState(false)
          return null
        }
      }

      const payload: ChatRequestPayload = {
        sessionID: currentSessionId,
        content,
        agentUUID: agent.uuid || agent.ID.toString() || '',
        reasoningMode:
          effectiveReasoningEffortSupported || effectiveClaudeEffortSupported
            ? reasoningMode
            : undefined,
        isNew: isNewConversation,
        isDebug: isDebug || undefined,
        targetAgent,
        // 模型 override：用户切换了模型才下发(>0)；未切换=用默认模型
        llmID: selectedModelId && selectedModelId > 0 ? selectedModelId : undefined,
        // 开场变量：仅新会话首条消息携带，避免空值覆盖会话里已存的值
        variables:
          isNewConversation && variableValues && Object.keys(variableValues).length > 0
            ? variableValues
            : undefined,
        // 创作模式：非 agent 时下发(后端按 creationMode 追加"本轮直接调对应生成工具"的系统引导)。
        // 图片模式需 agent 配了生图模型才有意义；其余模态工具在创作助手里按默认模型注册。
        creationMode:
          creationMode === 'agent'
            ? undefined
            : creationMode === 'image' && !imageGenEnabled
              ? undefined
              : creationMode,
        // 会话级临时启用(「+」菜单)：技能/连接器叠加到 agent 配置；仅有勾选才下发
        sessionSkillNames: selectedSkillNames.length > 0 ? selectedSkillNames : undefined,
        sessionMcpIDs: selectedMcpIDs.length > 0 ? selectedMcpIDs : undefined,
        // 联网搜索：默认开启，仅在关闭时显式下发 false(后端 nil=默认开)
        webSearch: webSearchOn ? undefined : false,
        // 代码沙箱 / 浏览器：省略即后端默认开(始终自动可用)
      }

      // Create optimistic messages
      const optimisticUserMessage: AgentMessage = {
        ID: Date.now(),
        CreatedAt: new Date().toISOString(),
        UpdatedAt: new Date().toISOString(),
        sessionID: currentSessionId,
        role: 'user',
        content: isOverride ? overrideText!.trim() : messageContent,
        multi_content: content,
      } as AgentMessage

      const messageId = Date.now() + 1
      const optimisticAssistantMessage: AgentMessage = {
        ID: messageId,
        CreatedAt: new Date().toISOString(),
        UpdatedAt: new Date().toISOString(),
        sessionID: currentSessionId,
        role: 'assistant',
        content: '',
        isStreaming: true,
      } as AgentMessage

      // Update the cache with optimistic messages
      await queryClient.cancelQueries({
        queryKey: ['chatMessages', currentSessionId],
      })

      queryClient.setQueryData(
        ['messageStartTimes', currentSessionId],
        (
          oldTimes: Record<string | number, number> | undefined
        ): Record<string | number, number> => {
          const currentTimes = oldTimes ?? {}
          return {
            ...currentTimes,
            [messageId]: Date.now(),
          }
        }
      )

      queryClient.setQueryData(
        ['chatMessages', currentSessionId],
        (oldMessages: AgentMessage[] | undefined): AgentMessage[] => {
          const currentMessages = oldMessages ?? []
          return [...currentMessages, optimisticUserMessage, optimisticAssistantMessage]
        }
      )

      // Clear the message content and file list
      setMessageContent('')
      setFileList([])
      setTargetExpert(null)
      setMentionOpen(false)
      // 引用图/引用文本已随本条消息发出(仅普通发送消费；override 是 UI button 动作，不动引用态)
      if (!isOverride) {
        setQuotedImage(null)
        setQuotedText(null)
      }

      setTimeout(() => {
        scrollChatToBottom(true)
      }, 100)

      // Set up the streaming request
      const assistantMessageId = optimisticAssistantMessage.ID
      // 多 agent：每次交接(agent_transfer)新开一个气泡承接「下一段」，让每个 agent 的
      // 思考/产出各自独立（不再顺着上一段累积）。activeAssistantId 指向「当前段」气泡；
      // 单 agent 全程不交接 → 始终等于 assistantMessageId，行为与改前完全一致。
      let activeAssistantId = assistantMessageId
      try {
        const ac = new AbortController()
        abortRef.current = ac
        // SSE 连接收口在 api/chat.ts(鉴权头/请求细节)，组件只按事件驱动缓存与 UI
        const chatStream = await openAgentChatStream(payload, ac.signal)

        // Process the server-sent events with custom SSE parser
        for await (const chunk of chatStream) {
          if (!chunk) continue
          const event = chunk.event ? chunk.event.trim() : 'message'
          const data = chunk.data || ''
          const eventId = chunk.id ? chunk.id.trim() : ''

          if (eventId && !sessionId && tempNewSessionId.current !== eventId) {
            tempNewSessionId.current = eventId
            setNewSessionId(eventId)
            onSessionIdCreated?.(eventId)

            queryClient.setQueryData(
              ['chatMessages', currentSessionId],
              (old: AgentMessage[] | undefined): AgentMessage[] | undefined => {
                if (!old) return old
                return old.map((msg) => ({
                  ...msg,
                  sessionID: eventId,
                }))
              }
            )

            if (!currentSessionId) {
              const messages = queryClient.getQueryData<AgentMessage[]>([
                'chatMessages',
                currentSessionId,
              ])

              if (messages && messages.length > 0) {
                const updatedMessages = messages.map((msg) => ({
                  ...msg,
                  sessionID: eventId,
                }))
                queryClient.setQueryData(['chatMessages', eventId], updatedMessages)
              }
              // 迁移完成立即清空 '' 缓冲，避免残留串进下一个新对话
              queryClient.setQueryData(['chatMessages', ''], [])
            }
          } else if (eventId) {
            tempNewSessionId.current = eventId
          }

          // Handle different event types
          switch (event) {
            case 'session_info': {
              try {
                if (!data.trim()) break
                const sessionInfo = JSON.parse(data)
                if (sessionInfo && sessionInfo.id) {
                  // Update both newSessionId state and tempNewSessionId ref
                  setNewSessionId(sessionInfo.id)
                  tempNewSessionId.current = sessionInfo.id

                  if (onSessionIdCreated) {
                    onSessionIdCreated(sessionInfo.id)
                  }

                  // Update messages with new session ID
                  queryClient.setQueryData(
                    ['chatMessages', currentSessionId],
                    (old: AgentMessage[] | undefined): AgentMessage[] | undefined => {
                      if (!old) return old
                      return old.map((msg) => ({
                        ...msg,
                        sessionID: sessionInfo.id,
                      }))
                    }
                  )

                  // Move messages to new session if needed
                  if (!currentSessionId && sessionInfo.id) {
                    const messages = queryClient.getQueryData<AgentMessage[]>([
                      'chatMessages',
                      currentSessionId,
                    ])
                    if (messages && messages.length > 0) {
                      const updatedMessages = messages.map((msg) => ({
                        ...msg,
                        sessionID: sessionInfo.id,
                      }))
                      queryClient.setQueryData(['chatMessages', sessionInfo.id], updatedMessages)
                    }
                    // 迁移完成立即清空 '' 缓冲，避免残留串进下一个新对话
                    queryClient.setQueryData(['chatMessages', ''], [])
                  }
                }
              } catch (error) {
                console.error('Error processing session_info:', error)
              }
              break
            }

            case 'message':
            case 'data': {
              try {
                // Use ref first since state updates are async
                const targetSessionId = tempNewSessionId.current || newSessionId || currentSessionId
                let messageContent = ''

                if (data.trim()) {
                  try {
                    const parsedData = typeof data === 'string' ? JSON.parse(data) : data
                    if (parsedData.content !== undefined) {
                      messageContent =
                        typeof parsedData.content === 'string'
                          ? parsedData.content
                          : JSON.stringify(parsedData.content)
                    } else if (parsedData.raw && parsedData.raw.output) {
                      messageContent = parsedData.raw.output
                    } else if (parsedData.output) {
                      messageContent = parsedData.output
                    } else if (event === 'data') {
                      messageContent = data
                    }
                  } catch {
                    if (event === 'data') {
                      messageContent = data
                    }
                  }
                }

                // Update message content
                const updateMessageContent = (old: AgentMessage[] | undefined): AgentMessage[] | undefined => {
                  if (!old) return old
                  return old.map((msg) => {
                    if (msg.ID === activeAssistantId) {
                      const messageExtra = getMessageExtra(msg)
                      return {
                        ...msg,
                        content:
                          (msg.content === '正在思考中...' ? '' : msg.content) + messageContent,
                        isStreaming: true,
                        extra: {
                          ...messageExtra,
                          // 时间线：正文也是一步——与工具/推理按真实发生顺序穿插保序演示
                          steps: messageContent
                            ? appendTextStep(messageExtra.steps, messageContent)
                            : messageExtra.steps,
                        },
                      }
                    }
                    return msg
                  })
                }

                // Update the target session
                queryClient.setQueryData(['chatMessages', targetSessionId], updateMessageContent)

                // Also update the original empty session if we moved to a new one
                // This ensures the UI stays in sync during the transition
                if (targetSessionId && currentSessionId !== targetSessionId) {
                  queryClient.setQueryData(['chatMessages', currentSessionId], updateMessageContent)
                }

                // Scroll to bottom during streaming with debounce
                if (scrollDebounceRef.current) {
                  clearTimeout(scrollDebounceRef.current)
                }

                scrollDebounceRef.current = setTimeout(() => {
                  scrollChatToBottom()
                }, 100)
              } catch (error) {
                console.error('Error processing message/data:', error)
              }
              break
            }

            case 'tool_start': {
              // Handle tool start events
              try {
                const targetSessionId = tempNewSessionId.current || newSessionId || currentSessionId
                if (!data.trim()) break

                const parsedData = JSON.parse(data)
                const toolName = parsedData?.name || ''
                const toolId = parsedData?.id || ''
                const toolArguments = parsedData?.arguments || ''

                // AI 开始操作浏览器：右侧面板自动切到实时画面(左聊右看，类 Claude/Manus)
                if (typeof toolName === 'string' && toolName.startsWith('browser_')) {
                  void openBrowserLive()
                }

                // 多 agent 交接工具(transfer_to_agent)不是真正的工具：不显示「正在使用工具」占位、
                // 不进时间线/工具列表。交接的视觉由 agent_transfer 的「↔ 已交接给 X」胶囊体现。
                if (HIDDEN_TOOL_NAMES.has(toolName)) break

                const toolDisplayName = toolName.startsWith('knowledge') ? '知识库工具' : toolName

                queryClient.setQueryData(
                  ['chatMessages', targetSessionId],
                  (old: AgentMessage[] | undefined): AgentMessage[] | undefined => {
                    if (!old) return old
                    return old.map((msg) => {
                      if (msg.ID === activeAssistantId) {
                        const messageExtra = getMessageExtra(msg)
                        return {
                          ...msg,
                          role: 'tool',
                          isToolLoadingPlaceholder: true,
                          isStreaming: true,
                          extra: {
                            ...messageExtra,
                            currentToolCall: {
                              id: toolId,
                              name: toolName,
                              displayName: toolDisplayName,
                              arguments: toolArguments,
                              status: 'start',
                            },
                            // 执行时间线：按发生顺序 push 一个 tool step（用 id 记位供 tool_end 回填）
                            steps: pushToolStartStep(messageExtra.steps, {
                              id: toolId,
                              name: toolName,
                              arguments: toolArguments,
                            }),
                          },
                        }
                      }
                      return msg
                    })
                  }
                )
              } catch (error) {
                console.error('Error processing tool start:', error)
              }
              break
            }

            case 'tool_end': {
              // Handle tool end events
              try {
                const targetSessionId = tempNewSessionId.current || newSessionId || currentSessionId
                if (!data.trim()) break

                const parsedData = JSON.parse(data)
                const toolName = parsedData?.name || ''
                const toolId = parsedData?.id || ''
                const toolOutput = parsedData?.output || ''

                // 交接工具 tool_end 同样跳过（与 tool_start 对称，避免落进工具列表/时间线）
                if (HIDDEN_TOOL_NAMES.has(toolName)) break

                const toolDisplayName = toolName.startsWith('knowledge') ? '知识库工具' : toolName

                queryClient.setQueryData(
                  ['chatMessages', targetSessionId],
                  (old: AgentMessage[] | undefined): AgentMessage[] | undefined => {
                    if (!old) return old
                    return old.map((msg) => {
                      if (msg.ID === activeAssistantId) {
                        const messageExtra = getMessageExtra(msg)
                        return {
                          ...msg,
                          isToolLoadingPlaceholder: true,
                          extra: {
                            ...messageExtra,
                            currentToolCall: undefined,
                            tools: [
                              ...(messageExtra.tools || []),
                              {
                                id: toolId,
                                name: toolName,
                                displayName: toolDisplayName,
                                arguments: messageExtra.currentToolCall?.arguments || '',
                                output: toolOutput,
                                status: 'complete',
                              },
                            ],
                            // 执行时间线：按 id 回填该 tool step 的 output（穿插更新）
                            steps: fillToolEndStep(messageExtra.steps, {
                              id: toolId,
                              name: toolName,
                              output: toolOutput,
                            }),
                          },
                        }
                      }
                      return msg
                    })
                  }
                )
              } catch (error) {
                console.error('Error processing tool end:', error)
              }
              break
            }

            case 'tool_output': {
              // Handle tool output events (like image generation results)
              try {
                const targetSessionId = tempNewSessionId.current || newSessionId || currentSessionId
                if (!data.trim()) break

                const parsedData = JSON.parse(data)
                const outputContent = parsedData?.output || data

                queryClient.setQueryData(
                  ['chatMessages', targetSessionId],
                  (old: AgentMessage[] | undefined): AgentMessage[] | undefined => {
                    if (!old) return old
                    return old.map((msg) => {
                      if (msg.ID === activeAssistantId) {
                        return {
                          ...msg,
                          content: (msg.content || '') + outputContent,
                          isStreaming: true,
                        }
                      }
                      return msg
                    })
                  }
                )
              } catch (error) {
                console.error('Error processing tool output:', error)
              }
              break
            }

            case 'tool_error': {
              // Handle tool error events
              try {
                const targetSessionId = tempNewSessionId.current || newSessionId || currentSessionId
                if (!data.trim()) break

                const parsedData = JSON.parse(data)
                const errorMessage = parsedData?.error || '工具调用失败'

                queryClient.setQueryData(
                  ['chatMessages', targetSessionId],
                  (old: AgentMessage[] | undefined): AgentMessage[] | undefined => {
                    if (!old) return old
                    return old.map((msg) => {
                      if (msg.ID === activeAssistantId) {
                        const messageExtra = getMessageExtra(msg)
                        return {
                          ...msg,
                          content: (msg.content || '') + `\n\n⚠️ ${errorMessage}`,
                          isStreaming: true,
                          extra: {
                            ...messageExtra,
                            currentToolCall: undefined,
                          },
                        }
                      }
                      return msg
                    })
                  }
                )

                toast.warning(errorMessage)
              } catch (error) {
                console.error('Error processing tool error:', error)
              }
              break
            }

            case 'final_message': {
              try {
                const targetSessionId = tempNewSessionId.current || newSessionId || currentSessionId
                let finalContent = ''

                if (data.trim()) {
                  try {
                    const parsedData = JSON.parse(data)
                    if (parsedData.raw && parsedData.raw.output) {
                      finalContent = parsedData.raw.output
                    } else if (parsedData.content !== undefined) {
                      finalContent = parsedData.content
                    } else {
                      finalContent = data
                    }
                  } catch {
                    finalContent = data
                  }
                }
                queryClient.setQueryData(
                  ['chatMessages', targetSessionId],
                  (old: AgentMessage[] | undefined): AgentMessage[] | undefined => {
                    if (!old) return old
                    return old.map((msg) => {
                      if (msg.ID === activeAssistantId) {
                        return {
                          ...msg,
                          content: finalContent || msg.content,
                          isStreaming: false,
                          isToolLoadingPlaceholder: false,
                        }
                      }
                      return msg
                    })
                  }
                )
              } catch (error) {
                console.error('Error processing final message:', error)
              }
              break
            }

            // 多 agent：当前发言 agent 变化 —— 给当前流式 assistant 气泡打上「专家名」标签。
            case 'agent_active': {
              try {
                if (!data.trim()) break
                const parsedData = JSON.parse(data)
                const activeAgent = prettyAgentName(parsedData?.agent || '')
                if (!activeAgent) break
                const targetSessionId =
                  tempNewSessionId.current || newSessionId || currentSessionId
                queryClient.setQueryData(
                  ['chatMessages', targetSessionId],
                  (old: AgentMessage[] | undefined): AgentMessage[] | undefined => {
                    if (!old) return old
                    return old.map((msg) =>
                      msg.ID === activeAssistantId
                        ? ({ ...msg, agentName: activeAgent } as AgentMessage)
                        : msg
                    )
                  }
                )
              } catch (error) {
                console.error('Error processing agent_active:', error)
              }
              break
            }

            // 多 agent：组长↔专家交接 —— 插入「↔ 已交接给 X」胶囊，并新开一个空 assistant 气泡
            // 承接「下一段」(专家，或交回后的组长)。这样每个 agent 的思考/产出各自独立，
            // 不会顺着上一段累积。transfer_to_agent 工具事件已在 tool_start/tool_end 被过滤。
            case 'agent_transfer': {
              try {
                if (!data.trim()) break
                const parsedData = JSON.parse(data)
                const from = prettyAgentName(parsedData?.from || '')
                const to = prettyAgentName(parsedData?.to || '')
                if (!to) break
                const targetSessionId =
                  tempNewSessionId.current || newSessionId || currentSessionId
                const baseId = Date.now() + Math.floor(Math.random() * 1000)
                const noticeMessage = {
                  ID: baseId,
                  CreatedAt: new Date().toISOString(),
                  UpdatedAt: new Date().toISOString(),
                  sessionID: targetSessionId,
                  role: 'system',
                  content: `已交接给 ${to}`,
                  isTransferNotice: true,
                  transfer: { from, to },
                } as unknown as AgentMessage
                // 段边界：新开气泡承接下一段（agentName 留空，紧随的 agent_active 会给专家段打标；
                // 交回组长的段没有 agent_active，保持无标签，与历史侧组长 agent_name=NULL 一致）。
                const nextBubbleId = baseId + 1
                activeAssistantId = nextBubbleId
                const nextBubble = {
                  ID: nextBubbleId,
                  CreatedAt: new Date().toISOString(),
                  UpdatedAt: new Date().toISOString(),
                  sessionID: targetSessionId,
                  role: 'assistant',
                  content: '',
                  isStreaming: true,
                } as unknown as AgentMessage
                queryClient.setQueryData(
                  ['chatMessages', targetSessionId],
                  (old: AgentMessage[] | undefined): AgentMessage[] =>
                    old ? [...old, noticeMessage, nextBubble] : [noticeMessage, nextBubble]
                )
              } catch (error) {
                console.error('Error processing agent_transfer:', error)
              }
              break
            }

            case 'reasoning': {
              // Handle DeepSeek reasoning content
              try {
                const targetSessionId = tempNewSessionId.current || newSessionId || currentSessionId
                if (!data.trim()) break

                const parsedData = JSON.parse(data)
                const reasoningContent = parsedData?.content || ''

                if (reasoningContent) {
                  queryClient.setQueryData(
                    ['chatMessages', targetSessionId],
                    (old: AgentMessage[] | undefined): AgentMessage[] | undefined => {
                      if (!old) return old
                      return old.map((msg) => {
                        if (msg.ID === activeAssistantId) {
                          const messageExtra = getMessageExtra(msg)
                          const newReasoningContent =
                            (messageExtra.reasoningContent || '') + reasoningContent

                          return {
                            ...msg,
                            extra: {
                              ...messageExtra,
                              reasoningContent: newReasoningContent,
                              // 执行时间线：尾步是 reasoning 就拼接，否则 push 新 reasoning step
                              steps: appendReasoningStep(
                                messageExtra.steps,
                                reasoningContent
                              ),
                            },
                            isStreaming: true,
                          }
                        }
                        return msg
                      })
                    }
                  )
                }
              } catch (error) {
                console.error('Error processing reasoning content:', error)
              }
              break
            }

            case 'reasoning_summary': {
              // 快速模型生成的思考动作名：回填到对应 reasoning step，折叠态标签即时更新
              try {
                const targetSessionId = tempNewSessionId.current || newSessionId || currentSessionId
                if (!data.trim()) break
                const parsedData = JSON.parse(data)
                const summary = String(parsedData?.summary || '')
                if (!summary) break
                const stepIndex =
                  typeof parsedData?.stepIndex === 'number' ? parsedData.stepIndex : undefined
                queryClient.setQueryData(
                  ['chatMessages', targetSessionId],
                  (old: AgentMessage[] | undefined): AgentMessage[] | undefined => {
                    if (!old) return old
                    return old.map((msg) => {
                      if (msg.ID === activeAssistantId) {
                        const messageExtra = getMessageExtra(msg)
                        return {
                          ...msg,
                          extra: {
                            ...messageExtra,
                            steps: applyReasoningSummaryStep(messageExtra.steps, stepIndex, summary),
                          },
                        }
                      }
                      return msg
                    })
                  }
                )
              } catch (error) {
                console.error('Error processing reasoning summary:', error)
              }
              break
            }

            case 'error': {
              try {
                const targetSessionId = tempNewSessionId.current || newSessionId || currentSessionId
                let errorMessage = 'Unknown error'

                if (data.trim()) {
                  try {
                    const parsedError = JSON.parse(data)
                    // 后端 SSEMessage 的字段是 error（不是 message），优先取 error，避免真实报错被吞成 "Unknown error"
                    errorMessage = parsedError?.error || parsedError?.message || 'Unknown error'
                  } catch {
                    errorMessage = data || 'Unknown error'
                  }
                }
                errorMessage = getErrorMessage(errorMessage, '消息处理失败')

                queryClient.setQueryData(
                  ['chatMessages', targetSessionId],
                  (old: AgentMessage[] | undefined): AgentMessage[] | undefined => {
                    if (!old) return old
                    return old.map((msg) => {
                      if (msg.ID === activeAssistantId) {
                        return {
                          ...msg,
                          content: errorMessage,
                          isStreaming: false,
                          isError: true,
                        }
                      }
                      return msg
                    })
                  }
                )

                toast.error(errorMessage)
              } catch (error) {
                console.error('Error processing error event:', error)
              }
              break
            }

            case 'end': {
              syncStreamingState(false)
              const targetSessionId = tempNewSessionId.current || newSessionId || currentSessionId

              // 兜底清掉未收尾的流式造物占位 slot（如误发过 artifact_stream 但最终没有 artifact
              // 落定事件），避免右侧面板挂着"生成中…"空白；若面板正显示该占位则一并关闭。
              try {
                const artifactStore = useArtifactStore.getState()
                const slot = artifactStore.artifactsBySession[targetSessionId]?.[STREAMING_ARTIFACT_KEY]
                if (slot) {
                  artifactStore.clearStreamingArtifact(targetSessionId)
                  if (artifactStore.currentArtifactId === STREAMING_ARTIFACT_KEY) {
                    artifactStore.setArtifactsVisible(false)
                  }
                }
              } catch {
                /* 忽略 */
              }

              // Check if this is a new session (first message) and call onFirstReplyComplete
              const isNewSession = (tempNewSessionId.current || newSessionId) && !sessionId
              if (isNewSession && onFirstReplyComplete) {
                // Delay slightly to allow backend to generate title
                setTimeout(() => {
                  onFirstReplyComplete()
                }, 1500)
              }

              // Mark messages as done streaming
              const markStreamingDone = (old: AgentMessage[] | undefined): AgentMessage[] | undefined => {
                if (!old) return old
                // 首条消息后，后端会异步生成会话标题；刷新会话列表让标题尽快显示（原来 8s 太久，
                // 表现为"标题等很久才更新"）。改为 1.5s（足够后端在流收尾时写入标题）。
                if (old.length <= 2 && !onFirstReplyComplete) {
                  setTimeout(() => {
                    // 列表标题
                    queryClient.invalidateQueries({
                      queryKey: ['agentSessions'],
                    })
                    // 单会话详情（头部标题用的就是它，否则头部一直停在「项目组长」/agent 名不更新）
                    queryClient.invalidateQueries({
                      queryKey: ['agentSession'],
                    })
                  }, 1500)
                }
                return old.map((msg) => ({
                  ...msg,
                  isToolLoadingPlaceholder: false,
                  isStreaming: false,
                }))
              }

              // Update the target session
              queryClient.setQueryData(['chatMessages', targetSessionId], markStreamingDone)

              // Also update the original empty session if we moved to a new one
              if (targetSessionId && currentSessionId !== targetSessionId) {
                queryClient.setQueryData(['chatMessages', currentSessionId], markStreamingDone)
              }
              break
            }

            case 'ui': {
              // 生成式 UI(A2UI)：render_ui 下发 UI-JSON，向缓存插入一条 ui 消息（走 ChatUIView 渲染）
              try {
                const targetSessionId = tempNewSessionId.current || newSessionId || currentSessionId
                const raw = data?.trim()
                if (!raw) break

                let ui: unknown = raw
                try {
                  ui = JSON.parse(raw)
                } catch {
                  ui = raw
                }

                const uiMessage = {
                  ID: Date.now() + Math.floor(Math.random() * 1000),
                  CreatedAt: new Date().toISOString(),
                  UpdatedAt: new Date().toISOString(),
                  sessionID: targetSessionId,
                  role: 'tool',
                  content: '',
                  isUI: true,
                  ui,
                } as unknown as AgentMessage

                const insertUiMessage = (old: AgentMessage[] | undefined): AgentMessage[] => {
                  if (!old) return [uiMessage]
                  // 插到当前流式 assistant 消息之前，保持时序
                  const idx = old.findIndex((msg) => msg.ID === activeAssistantId)
                  if (idx === -1) return [...old, uiMessage]
                  const next = [...old]
                  next.splice(idx, 0, uiMessage)
                  return next
                }

                queryClient.setQueryData(['chatMessages', targetSessionId], insertUiMessage)
                if (targetSessionId && currentSessionId !== targetSessionId) {
                  queryClient.setQueryData(['chatMessages', currentSessionId], insertUiMessage)
                }
              } catch (error) {
                console.error('Error processing ui:', error)
              }
              break
            }

            case 'artifact_stream': {
              // Claude 式 artifact 流式：生成中的 content 增量，写入占位 slot 边写边渲染。
              try {
                const targetSessionId =
                  tempNewSessionId.current || newSessionId || currentSessionId
                const raw = data?.trim()
                if (!raw) break
                // 节流到 ~8 次/秒：content 是累积的，跳过中间帧不丢内容；最终 artifact 事件补齐完整。
                const nowTs = Date.now()
                if (nowTs - artifactStreamTsRef.current < 120) break
                artifactStreamTsRef.current = nowTs
                let p: { content?: string; title?: string; type?: string } = {}
                try {
                  p = JSON.parse(raw)
                } catch {
                  break
                }
                if (!p.content) break
                const store = useArtifactStore.getState()
                // 只有用户仍停留在产生造物的会话时才更新流式占位（面板视图）；
                // 用户已切到别的对话/新对话时不得抢视图（最终 artifact 事件会把完整版本落进该会话自己的桶）。
                if (store.currentSessionId !== targetSessionId) break
                store.upsertStreamingArtifact(targetSessionId, {
                  content: p.content,
                  title: p.title,
                  type: p.type,
                })
              } catch (error) {
                console.error('Error processing artifact_stream:', error)
              }
              break
            }

            case 'artifact': {
              // Claude 式 artifact：后端应用 create/update/rewrite 后下发完整版本。
              // 写入版本栈并打开右侧面板；在对话流里插入/更新一张可点击的 artifact 卡片。
              try {
                const targetSessionId =
                  tempNewSessionId.current || newSessionId || currentSessionId
                const raw = data?.trim()
                if (!raw) break

                let parsed: {
                  artifactId?: string
                  version?: number
                  type?: string
                  title?: string
                  language?: string
                  content?: string
                  command?: string
                } = {}
                try {
                  parsed = JSON.parse(raw)
                } catch {
                  break
                }
                const artifactId = parsed.artifactId
                if (!artifactId) break

                // 版本栈始终落进产生造物的会话自己的桶（跨会话不串数据）
                const store = useArtifactStore.getState()
                store.upsertArtifactVersion(targetSessionId, {
                  artifactId,
                  version: parsed.version ?? 1,
                  type: parsed.type,
                  title: parsed.title,
                  language: parsed.language,
                  content: parsed.content ?? '',
                  command: parsed.command,
                })
                // 最终落定：清掉流式占位 slot(切到真实 artifact)
                store.clearStreamingArtifact(targetSessionId)
                // 只有用户仍停留在该会话时才弹出右侧面板；
                // 已切到新对话/其它会话时不得劫持视图（回到原会话可从消息卡片/造物库再打开）。
                if (store.currentSessionId === targetSessionId) {
                  store.openArtifact(artifactId)
                }

                // 类 Claude 交错流：把 artifact 作为当前 assistant 消息「执行时间线的一步」内联进 steps
                // (按发生顺序穿插在推理之间)，而不是单独插一条卡片消息。
                const addArtifactStep = (
                  old: AgentMessage[] | undefined
                ): AgentMessage[] => {
                  if (!old) return old ?? []
                  return old.map((msg) => {
                    if (msg.ID !== activeAssistantId) return msg
                    const extra = getMessageExtra(msg)
                    return {
                      ...msg,
                      extra: {
                        ...extra,
                        steps: pushArtifactStep(extra.steps, {
                          artifactId,
                          artifactVersion: parsed.version ?? 1,
                          artifactTitle: parsed.title,
                          artifactType: parsed.type,
                        }),
                      },
                    }
                  })
                }

                queryClient.setQueryData(['chatMessages', targetSessionId], addArtifactStep)
                if (targetSessionId && currentSessionId !== targetSessionId) {
                  queryClient.setQueryData(['chatMessages', currentSessionId], addArtifactStep)
                }
              } catch (error) {
                console.error('Error processing artifact:', error)
              }
              break
            }

            case 'tool_progress': {
              // Handle tool progress events (like image generation progress)
              try {
                const targetSessionId = tempNewSessionId.current || newSessionId || currentSessionId
                if (!data.trim()) break

                const parsedData = JSON.parse(data)
                const progress = parsedData?.progress || 0
                const message = parsedData?.message || '处理中...'

                queryClient.setQueryData(
                  ['chatMessages', targetSessionId],
                  (old: AgentMessage[] | undefined): AgentMessage[] | undefined => {
                    if (!old) return old
                    return old.map((msg) => {
                      if (msg.ID === activeAssistantId) {
                        const messageExtra = getMessageExtra(msg)
                        return {
                          ...msg,
                          isStreaming: true,
                          extra: {
                            ...messageExtra,
                            currentToolCall: {
                              ...messageExtra.currentToolCall,
                              progress: progress,
                              progressMessage: message,
                            },
                          },
                        }
                      }
                      return msg
                    })
                  }
                )
              } catch (error) {
                console.error('Error processing tool progress:', error)
              }
              break
            }
          }
        }
      } catch (error) {
        const targetSessionId = tempNewSessionId.current || newSessionId || currentSessionId
        // 用户主动停止(abort)：不报错，保留已生成的部分内容，仅结束流式状态。
        const aborted =
          (error as { name?: string })?.name === 'AbortError' || abortRef.current?.signal.aborted
        if (aborted) {
          queryClient.setQueryData(
            ['chatMessages', targetSessionId],
            (old: AgentMessage[] | undefined): AgentMessage[] | undefined => {
              if (!old) return old
              return old.map((msg) =>
                msg.ID === activeAssistantId ? { ...msg, isStreaming: false } : msg
              )
            }
          )
        } else {
          console.error('Error in stream processing:', error)
          const errorMessage = getErrorMessage(error, '消息处理失败')
          queryClient.setQueryData(
            ['chatMessages', targetSessionId],
            (old: AgentMessage[] | undefined): AgentMessage[] | undefined => {
              if (!old) return old
              return old.map((msg) => {
                if (msg.ID === activeAssistantId) {
                  return {
                    ...msg,
                    content: errorMessage,
                    isStreaming: false,
                    isError: true,
                  }
                }
                return msg
              })
            }
          )
        }
      } finally {
        abortRef.current = null
        syncStreamingState(false)
      }

      return { success: true }
    },
    onError: (error) => {
      console.error('发送消息失败:', error)
      toast.error(error?.message ? `发送失败：${error.message}` : '发送失败')
    },
  })

  // textarea 内容变化时检测触发词：行首「/」唤出斜杠命令面板；「@」唤出专家/主体下拉
  const handleTextareaChange = useCallback((e: React.ChangeEvent<HTMLTextAreaElement>) => {
    const value = e.target.value
    setMessageContent(value)

    const caret = e.target.selectionStart ?? value.length
    const beforeCaret = value.slice(0, caret)

    // 斜杠命令：仅当「/」是行首第一个非空字符、其后正在输入无空白片段时触发(类 Claude)
    const slashMatch = /(^|\n)\s*\/(\S*)$/.exec(beforeCaret)
    if (slashMatch) {
      // 「/」在文本中的下标 = 光标位置 - (片段长度 + 1)，稳健处理片段里含「/」的情况
      slashAnchorRef.current = caret - (slashMatch[2].length + 1)
      setSlashOpen(true)
      setMentionOpen(false)
      return
    }
    setSlashOpen(false)

    // 无可@对象(专家/主体)时不弹 @ 下拉（避免弹出空列表）
    if (!hasExperts && !hasSubjects) {
      setMentionOpen(false)
      return
    }
    // 触发条件：光标前最近一个 @ 且其后无空白（正在输入 @xxx）
    const atIndex = beforeCaret.lastIndexOf('@')
    if (atIndex >= 0) {
      const fragment = beforeCaret.slice(atIndex + 1)
      if (!/\s/.test(fragment)) {
        mentionAnchorRef.current = atIndex
        setMentionOpen(true)
        return
      }
    }
    setMentionOpen(false)
  }, [hasExperts, hasSubjects])

  // @专家：选中专家 → 把 @触发片段替换成「@名字 」，记录 targetAgent
  const handleSelectExpert = useCallback(
    (expert: SessionExpert) => {
      const atIndex = mentionAnchorRef.current
      const caret = textareaRef.current?.selectionStart ?? messageContent.length
      const before = messageContent.slice(0, atIndex)
      const after = messageContent.slice(caret)
      const next = `${before}@${expert.name} ${after}`
      setMessageContent(next)
      setTargetExpert(expert)
      setMentionOpen(false)
      // 聚焦回输入框
      requestAnimationFrame(() => textareaRef.current?.focus())
    },
    [messageContent]
  )

  // @主体：选中主体 → 同样插回「@名称 」并加入已选列表(发送时替换为结构化标记)
  const handleSelectSubject = useCallback(
    (subject: MentionSubject) => {
      const atIndex = mentionAnchorRef.current
      const caret = textareaRef.current?.selectionStart ?? messageContent.length
      const before = messageContent.slice(0, atIndex)
      const after = messageContent.slice(caret)
      setMessageContent(`${before}@${subject.name} ${after}`)
      setSelectedSubjects((prev) =>
        prev.some((s) => s.ID === subject.ID) ? prev : [...prev, subject]
      )
      setMentionOpen(false)
      requestAnimationFrame(() => textareaRef.current?.focus())
    },
    [messageContent]
  )

  // Handle message submission
  const handleSendMessage = useCallback(() => {
    if (messageContent.trim() === '' && fileList.length === 0) return
    sendMessageMutation.mutate(undefined)
  }, [messageContent, fileList, sendMessageMutation])

  // 停止生成：abort 前端流(立即停止接收) + 通知后端取消本轮生成(停止 LLM、保留已生成部分)
  const handleStop = useCallback(() => {
    abortRef.current?.abort()
    const sid = sessionId || tempNewSessionId.current || newSessionId
    if (sid) void cancelAgentChat(sid)
  }, [sessionId, newSessionId])

  // 生成式 UI(A2UI) 交互：直接以指定文本发送一条新用户消息（供 button onAction 调用）
  const sendText = useCallback(
    (text: string) => {
      const trimmed = (text || '').trim()
      if (!trimmed || isStreamingActive) return
      sendMessageMutation.mutate(trimmed)
    },
    [isStreamingActive, sendMessageMutation]
  )

  useEffect(() => {
    onRegisterSend?.(sendText)
  }, [onRegisterSend, sendText])

  // 注册「填充输入框文本」方法：落地页快捷入口点击后填入起始提示词并聚焦（不发送）。
  useEffect(() => {
    onRegisterSetText?.((text: string) => {
      setMessageContent(text)
      requestAnimationFrame(() => {
        const el = textareaRef.current
        if (el) {
          el.focus()
          el.setSelectionRange(text.length, text.length)
        }
      })
    })
  }, [onRegisterSetText])

  // 注册「设置引用图」方法：生图卡点「引用」后把该图带进输入框上方并聚焦(不发送)。
  useEffect(() => {
    onRegisterQuote?.((url: string, label?: string) => {
      if (!url) return
      setQuotedImage({ url, label })
      requestAnimationFrame(() => textareaRef.current?.focus())
    })
  }, [onRegisterQuote])

  // 注册「设置引用文本」方法：消息列表选中文字点「引用」后带进输入框上方并聚焦(不发送)。
  useEffect(() => {
    onRegisterQuoteText?.((text: string) => {
      const trimmed = (text || '').trim()
      if (!trimmed) return
      setQuotedText(trimmed)
      requestAnimationFrame(() => textareaRef.current?.focus())
    })
  }, [onRegisterQuoteText])

  // 项目内「开始新对话」：带着首条消息进来时，会话就绪后自动发送一次
  // 注意：sessionId 可能比 initialMessage 晚就绪（ChatContent 异步同步 internalSessionId），
  // 所以 effect 依赖 sessionId，等它非空再发；发出后回调父级清空，避免重发。
  const initialSentRef = useRef(false)
  useEffect(() => {
    if (initialSentRef.current) return
    const text = (initialMessage || '').trim()
    // 全新对话(?new=true)没有 sessionId，但 agent 就绪后 sendText 自己会建会话——
    // 所以 sessionId 或 agent 任一就绪即可发(定时任务「和 AI 一起创建」走这条)。
    if (text && (sessionId || agent?.uuid)) {
      initialSentRef.current = true
      sendText(text)
      onInitialMessageSent?.()
    }
  }, [initialMessage, sessionId, agent, sendText, onInitialMessageSent])

  // Handle keyboard shortcuts
  const handleKeyDown = useCallback(
    (e: React.KeyboardEvent<HTMLTextAreaElement>) => {
      // 斜杠面板打开时，键盘自己处理：上下移动高亮、Enter 选中、Esc 关闭，不触发发送
      if (slashOpen && slashItemsCount > 0) {
        if (e.key === 'ArrowDown') {
          e.preventDefault()
          setSlashHighlight((i) => Math.min(i + 1, slashItemsCount - 1))
          return
        }
        if (e.key === 'ArrowUp') {
          e.preventDefault()
          setSlashHighlight((i) => Math.max(i - 1, 0))
          return
        }
        if (e.key === 'Enter' && !e.shiftKey) {
          e.preventDefault()
          const idx = Math.min(slashHighlight, slashItemsCount - 1)
          const fileOffset = slashShowFile ? 1 : 0
          if (slashShowFile && idx === 0) {
            handleSlashPickFile()
          } else {
            const skill = slashSkills[idx - fileOffset]
            if (skill) handleSlashPickSkill(skill.name)
          }
          return
        }
        if (e.key === 'Escape') {
          e.preventDefault()
          setSlashOpen(false)
          return
        }
      }
      // @下拉打开时，键盘自己处理：上下在「专家+主体」合并列表上移动高亮、Enter 选中、Esc 关闭，不触发发送
      if (mentionOpen && mentionItemsCount > 0) {
        if (e.key === 'ArrowDown') {
          e.preventDefault()
          setMentionHighlight((i) => Math.min(i + 1, mentionItemsCount - 1))
          return
        }
        if (e.key === 'ArrowUp') {
          e.preventDefault()
          setMentionHighlight((i) => Math.max(i - 1, 0))
          return
        }
        if (e.key === 'Enter' && !e.shiftKey) {
          e.preventDefault()
          const idx = Math.min(mentionHighlight, mentionItemsCount - 1)
          if (idx < filteredExperts.length) {
            handleSelectExpert(filteredExperts[idx])
          } else {
            const subject = filteredSubjects[idx - filteredExperts.length]
            if (subject) handleSelectSubject(subject)
          }
          return
        }
        if (e.key === 'Escape') {
          e.preventDefault()
          setMentionOpen(false)
          return
        }
      }
      if (e.key === 'Enter' && !e.shiftKey) {
        e.preventDefault()
        handleSendMessage()
      }
    },
    [
      handleSendMessage,
      mentionOpen,
      mentionItemsCount,
      filteredExperts,
      filteredSubjects,
      mentionHighlight,
      handleSelectExpert,
      handleSelectSubject,
      slashOpen,
      slashItemsCount,
      slashHighlight,
      slashShowFile,
      slashSkills,
      handleSlashPickFile,
      handleSlashPickSkill,
    ]
  )

  // Auto-resize textarea
  useEffect(() => {
    const textarea = textareaRef.current
    if (textarea) {
      textarea.style.height = 'auto'
      // 文本超过最大高度后不再增高，改为内部滚动（与 max-h-[360px] 一致）
      const newHeight = Math.min(textarea.scrollHeight, 360)
      textarea.style.height = `${newHeight}px`
    }
  }, [messageContent])

  // 输入框默认拿焦点：进入会话/切换会话后光标就在输入框里。
  // 否则语音输入(听写)对着页面说半天，字一个都进不来。
  useEffect(() => {
    if (focusExpandable) return
    const el = textareaRef.current
    if (!el) return
    // 让位给移动端：小屏自动聚焦会顶起软键盘，遮住半屏对话
    if (window.matchMedia('(max-width: 767px)').matches) return
    const t = setTimeout(() => {
      const active = document.activeElement as HTMLElement | null
      // 用户已经在别处输入(搜索框/弹窗)就别抢焦点
      if (
        active &&
        active !== document.body &&
        (active.tagName === 'INPUT' ||
          active.tagName === 'TEXTAREA' ||
          active.isContentEditable)
      ) {
        return
      }
      textareaRef.current?.focus()
    }, 120)
    return () => clearTimeout(t)
  }, [focusExpandable, sessionId])

  // 空闲时随手敲字/语音听写也能直接进输入框：页面没有其他输入焦点时，
  // 捕获可打印字符的按键并把焦点交给输入框（该键本身仍会落进 textarea）。
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.metaKey || e.ctrlKey || e.altKey) return
      if (e.key.length !== 1) return // 仅可打印字符，放过 Tab/Esc/方向键等
      const active = document.activeElement as HTMLElement | null
      if (
        active &&
        (active.tagName === 'INPUT' ||
          active.tagName === 'TEXTAREA' ||
          active.isContentEditable)
      ) {
        return
      }
      // 有弹层(Dialog/Sheet/Popover)打开时不抢焦点
      if (document.querySelector('[data-state="open"][role="dialog"]')) return
      // 用户正在选中文本(准备复制)时不抢
      if (!window.getSelection()?.isCollapsed) return
      textareaRef.current?.focus()
    }
    document.addEventListener('keydown', onKeyDown)
    return () => document.removeEventListener('keydown', onKeyDown)
  }, [])

  useEffect(() => {
    // 档位随「agent + 生效模型的档位体系」恢复/校验：
    // 从持久化里取该 agent 上次选的档位，与当前体系(GPT三档 vs Claude力度档)匹配才恢复，否则回落普通。
    // 这样落地页→会话切换、刷新、模型来回切都不会丢用户选择。
    const stored = readStoredReasoningMode(agent.uuid)
    setReasoningMode(() => {
      if (effectiveClaudeEffortSupported) {
        // Claude 力度档默认「高」(用户未选过时)：日常任务质量明显更好，可随时手动调低
        return stored && CLAUDE_REASONING_MODES.includes(stored) ? stored : 'high'
      }
      if (effectiveReasoningEffortSupported) {
        return stored === 'standard' || stored === 'deep' ? stored : 'off'
      }
      return 'off'
    })
  }, [agent.uuid, effectiveReasoningEffortSupported, effectiveClaudeEffortSupported])

  // 用户显式改档位：立即生效 + 按 agent 持久化
  const handleReasoningModeChange = useCallback(
    (mode: ReasoningMode) => {
      setReasoningMode(mode)
      writeStoredReasoningMode(agent.uuid, mode)
    },
    [agent.uuid]
  )

  // Cleanup debounce timer on unmount
  useEffect(() => {
    return () => {
      if (scrollDebounceRef.current) {
        clearTimeout(scrollDebounceRef.current)
      }
      onStreamingChange?.(false)
    }
  }, [onStreamingChange])

  const hasComposerDraft =
    messageContent.trim().length > 0 ||
    fileList.length > 0 ||
    Boolean(quotedImage) ||
    Boolean(quotedText) ||
    Boolean(targetExpert) ||
    selectedSubjects.length > 0 ||
    selectedSkillNames.length > 0 ||
    selectedMcpIDs.length > 0
  const composerExpanded =
    !focusExpandable ||
    isComposerExpanded ||
    hasComposerDraft ||
    streaming ||
    isDragging ||
    plusMenuOpen ||
    slashOpen ||
    mentionOpen ||
    createProjectOpen

  return (
    <>
      {/* 窗口级拖拽落区：拖文件到页面任意处即高亮，松手即上传 */}
      {isWindowDragging && (
        <div className="fixed inset-0 z-[100] flex items-center justify-center bg-background/70 backdrop-blur-sm animate-in fade-in-0 duration-150">
          <div className="flex flex-col items-center gap-4 rounded-3xl border-2 border-dashed border-primary/60 bg-card/80 px-12 py-10 shadow-2xl animate-in zoom-in-95 duration-200">
            <div className="rounded-2xl bg-primary/10 p-5">
              <PaperclipIcon className="h-12 w-12 text-primary animate-bounce" />
            </div>
            <div className="text-center">
              <p className="text-lg font-semibold text-foreground">松开即可添加到对话</p>
              <p className="mt-1 text-sm text-muted-foreground">支持图片、视频、音频和文档</p>
            </div>
          </div>
        </div>
      )}
      <div className="flex w-full justify-center">
        <div
          ref={containerRef}
        data-composer-state={composerExpanded ? 'expanded' : 'compact'}
        className={cn(
          'chat-input-container relative w-full max-w-5xl border border-border/50 transition-[border-radius,box-shadow,background-color] duration-200 motion-reduce:transition-none',
          composerExpanded ? 'rounded-2xl' : 'rounded-full shadow-sm',
          isDragging
            ? 'bg-accent/20 shadow-xl ring-2 ring-primary ring-offset-2 ring-offset-background scale-[1.02]'
            : 'bg-card/80 backdrop-blur-sm border border-border/50 hover:border-border/70',
          'focus-within:shadow-lg'
        )}
        onClick={() => setIsComposerExpanded(true)}
        onFocusCapture={() => setIsComposerExpanded(true)}
        onBlurCapture={(event) => {
          const nextTarget = event.relatedTarget
          if (!nextTarget || !event.currentTarget.contains(nextTarget as Node)) {
            setIsComposerExpanded(false)
          }
        }}
        onDragEnter={handleDragEnter}
        onDragLeave={handleDragLeave}
        onDragOver={handleDragOver}
        onDrop={handleDrop}
      >
        {/* Drag overlay */}
        {isDragging && (
          <div className="absolute inset-0 z-10 flex items-center justify-center rounded-2xl bg-background/90 backdrop-blur-md transition-all duration-200">
            <div className="flex flex-col items-center gap-3 animate-in fade-in-0 zoom-in-95 duration-200">
              <div className="rounded-2xl bg-primary/10 p-4">
                <PaperclipIcon className="h-10 w-10 text-primary animate-pulse" />
              </div>
              <div className="text-center">
                <p className="text-base font-semibold text-foreground">拖拽文件到此处</p>
                <p className="text-sm text-muted-foreground mt-1">
                  支持图片、视频、音频和文档等文件
                </p>
              </div>
            </div>
          </div>
        )}

        {/* File attachments preview */}
        {fileList.length > 0 && (
          <div className="border-b border-border/10 bg-gradient-to-r from-muted/30 to-muted/20 px-4 py-3 backdrop-blur-sm">
            <div className="flex flex-wrap gap-2">
              {fileList.map((file) => (
                <AttachmentInteraction key={file.id} attachment={file} disabled={file.status !== 'success'} onRemove={() => handleFileDelete(file.id)}>
                {file.pastedPreview ? (
                  // PASTED 卡片(类 Claude)：大段粘贴文本的预览卡，不占输入框
                  <div
                    key={file.id}
                    className="group relative w-44 rounded-xl border bg-background/80 p-2.5 shadow-sm"
                  >
                    <p className="line-clamp-4 whitespace-pre-wrap break-all text-[11px] leading-snug text-muted-foreground">
                      {file.pastedPreview}
                    </p>
                    <div className="mt-1.5 flex items-center justify-between">
                      <span className="rounded border bg-background px-1.5 py-0.5 text-[10px] font-semibold tracking-wide text-foreground/70">
                        PASTED
                      </span>
                      {file.status === 'uploading' ? (
                        <Loader2 className="h-3.5 w-3.5 animate-spin text-primary" />
                      ) : file.status === 'error' ? (
                        <Badge variant="destructive" className="h-4 px-1 text-[10px]">失败</Badge>
                      ) : (
                        <Button
                          variant="ghost"
                          size="icon"
                          className="h-5 w-5 rounded opacity-0 transition-opacity hover:bg-destructive/10 hover:text-destructive group-hover:opacity-100"
                          onClick={() => handleFileDelete(file.id)}
                        >
                          <X className="h-3 w-3" />
                        </Button>
                      )}
                    </div>
                  </div>
                ) : (
                <div
                  key={file.id}
                  className="group relative inline-flex items-center gap-2 rounded-xl bg-background/60 px-3 py-2 text-sm shadow-sm transition-all duration-200 hover:bg-background/80 hover:shadow-md hover:scale-[1.02]"
                >
                  {/* File icon or image preview */}
                  <div className="flex h-6 w-6 items-center justify-center overflow-hidden rounded-lg">
                    {file.type.startsWith('image/') ? (
                      <img src={file.url} alt={file.name} className="h-full w-full object-cover" />
                    ) : (
                      <div className="flex h-full w-full items-center justify-center rounded-lg bg-primary/10">
                        {React.createElement(getFileIcon(file.type), {
                          className: 'h-4 w-4 text-primary',
                        })}
                      </div>
                    )}
                  </div>

                  {/* File name */}
                  <span className="max-w-[150px] truncate font-medium text-foreground/90">
                    {file.name}
                  </span>

                  {/* File size */}
                  <span className="text-xs text-muted-foreground">{file.size > 0 ? formatFileSize(file.size) : ''}</span>

                  {/* Status indicators */}
                  {file.status === 'uploading' && (
                    <div className="flex items-center gap-1">
                      <Loader2 className="h-3.5 w-3.5 animate-spin text-primary" />
                      <span className="text-xs text-primary">上传中</span>
                    </div>
                  )}

                  {file.status === 'error' && (
                    <Badge variant="destructive" className="h-5 px-1.5 text-xs">
                      失败
                    </Badge>
                  )}

                  {/* Delete button */}
                  {file.status === 'success' && (
                    <Button
                      variant="ghost"
                      size="icon"
                      className="ml-auto h-6 w-6 rounded-lg opacity-0 transition-all duration-200 hover:bg-destructive/10 hover:text-destructive group-hover:opacity-100"
                      onClick={() => handleFileDelete(file.id)}
                    >
                      <X className="h-3.5 w-3.5" />
                    </Button>
                  )}
                </div>
                )}
                </AttachmentInteraction>
              ))}
            </div>
          </div>
        )}

        {/* 引用图片(对标即梦)：生图卡点「引用」后显示，下一条消息据此改图；点 × 清空 */}
        {quotedImage && (
          <div className="flex items-center gap-2 border-b border-border/10 px-3 py-2">
            <div className="group inline-flex items-center gap-2 rounded-xl bg-background/60 px-2.5 py-1.5 shadow-sm">
              <img
                src={quotedImage.url}
                alt="引用图片"
                className="h-10 w-10 shrink-0 rounded-lg border object-cover"
              />
              <div className="flex flex-col">
                <span className="inline-flex items-center gap-1 text-xs font-medium text-foreground/90">
                  <Quote className="h-3 w-3 text-muted-foreground" />
                  引用图片
                </span>
                {quotedImage.label && (
                  <span className="max-w-[200px] truncate text-[11px] text-muted-foreground">
                    {quotedImage.label}
                  </span>
                )}
              </div>
              <Button
                variant="ghost"
                size="icon"
                className="ml-1 h-6 w-6 rounded-lg hover:bg-destructive/10 hover:text-destructive"
                onClick={() => setQuotedImage(null)}
                title="移除引用"
              >
                <X className="h-3.5 w-3.5" />
              </Button>
            </div>
          </div>
        )}

        {/* 引用文本(Claude Reply 式)：选中消息文字点「引用」后显示，随下一条消息发出；点 × 清空 */}
        {quotedText && (
          <div className="border-b border-border/10 px-3 py-2">
            <div className="flex items-start gap-2 rounded-lg border bg-muted/40 px-3 py-2">
              <div className="w-0.5 self-stretch shrink-0 rounded-full bg-border" />
              <div className="min-w-0 flex-1">
                <span className="mb-0.5 inline-flex items-center gap-1 text-[11px] font-medium text-muted-foreground">
                  <Quote className="h-3 w-3" />
                  引用
                </span>
                <p className="line-clamp-3 whitespace-pre-wrap break-words text-xs leading-relaxed text-foreground/80">
                  {quotedText}
                </p>
              </div>
              <Button
                variant="ghost"
                size="icon"
                className="h-6 w-6 shrink-0 rounded-lg hover:bg-destructive/10 hover:text-destructive"
                onClick={() => setQuotedText(null)}
                title="移除引用"
              >
                <X className="h-3.5 w-3.5" />
              </Button>
            </div>
          </div>
        )}

        {/* @专家：已选中目标专家提示条 */}
        {targetExpert && (
          <div className="flex items-center gap-2 border-b border-border/10 px-3 py-2">
            <span className="text-xs text-muted-foreground">本轮 @ 专家：</span>
            <Badge variant="secondary" className="gap-1 pr-1">
              <AtSign className="h-3 w-3" />
              {targetExpert.name}
              <button
                type="button"
                className="ml-0.5 rounded-full p-0.5 hover:bg-muted-foreground/20"
                onClick={() => {
                  setMessageContent((prev) => prev.replace(`@${targetExpert.name} `, '').replace(`@${targetExpert.name}`, ''))
                  setTargetExpert(null)
                }}
              >
                <X className="h-3 w-3" />
              </button>
            </Badge>
          </div>
        )}

        {/* 已启用技能：chip 展示(「+」菜单勾选 或 斜杠「/」选中均汇聚于此)，点 X 移除 */}
        {selectedSkills.length > 0 && (
          <div className="flex flex-wrap items-center gap-1.5 border-b border-border/10 px-3 py-2">
            {selectedSkills.map((s) => (
              <Badge
                key={s.name}
                variant="secondary"
                className="gap-1 border-primary/20 bg-primary/10 pr-1 text-primary"
                title={s.description || s.name}
              >
                <Sparkles className="h-3 w-3" />
                {s.name}
                <button
                  type="button"
                  className="ml-0.5 rounded-full p-0.5 hover:bg-primary/20"
                  onClick={() => removeSkill(s.name)}
                >
                  <X className="h-3 w-3" />
                </button>
              </Badge>
            ))}
          </div>
        )}

        {/* Input area - 两行布局(类 Claude)：文本框占满第一行(w-full+order-first)，
            其余控件 flex-wrap 到第二行，模型/发送靠右(ml-auto) */}
        <div
          className={cn(
            'flex items-center gap-2 px-3 transition-[padding] duration-200 motion-reduce:transition-none',
            composerExpanded ? 'flex-wrap py-2.5' : 'flex-nowrap py-2'
          )}
        >
          {/* Left side buttons */}
          <div
            className={cn(
              'order-2 flex flex-shrink-0 items-center gap-1',
              focusExpandable && !composerExpanded && 'hidden'
            )}
          >
            {/* 「+」菜单(类 Claude)：文件 / 添加到项目 / 技能 / 连接器 = 悬浮右弹子菜单；联网搜索 = 开关。
                创作台改用输入区内的即梦式竖版上传卡片，隐藏此小「+」（技能走「使用技能」pill、@ 走 @pill） */}
            {!creationTypeSelector && (
            <DropdownMenu open={plusMenuOpen} onOpenChange={setPlusMenuOpen}>
              <DropdownMenuTrigger asChild>
                <Button
                  variant="ghost"
                  size="icon"
                  className="relative h-10 w-10 rounded-xl bg-transparent hover:bg-primary/10 transition-all duration-200 group"
                  disabled={isStreamingActive}
                  title="更多"
                >
                  <Plus className="h-5 w-5 text-muted-foreground transition-colors duration-200 group-hover:text-primary group-hover:scale-110" />
                  <span className="sr-only">更多</span>
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="start" side="top" className="w-60">
                {/* 上传文件 / 图片 */}
                <DropdownMenuItem
                  className="gap-2"
                  onSelect={() => fileInputRef.current?.click()}
                >
                  <PaperclipIcon className="size-4 text-muted-foreground" />
                  <span className="flex flex-col items-start">
                    上传文件 / 图片
                    {usingVisionBridge && (
                      <span className="text-[11px] font-normal text-muted-foreground/70">
                        当前模型不识图，图片将由视觉模型转述后理解
                      </span>
                    )}
                  </span>
                </DropdownMenuItem>

                <DropdownMenuSeparator />

                {/* 添加到项目(右弹子菜单) */}
                <DropdownMenuSub>
                  <DropdownMenuSubTrigger className="gap-2">
                    <Folder className="size-4 text-muted-foreground" />
                    <span className="flex-1">添加到项目</span>
                  </DropdownMenuSubTrigger>
                  <DropdownMenuPortal>
                    <DropdownMenuSubContent className="max-h-72 w-56 overflow-y-auto">
                      {sessionId ? (
                        <>
                          {projects.length === 0 && (
                            <div className="px-2 py-1.5 text-sm text-muted-foreground">
                              暂无项目
                            </div>
                          )}
                          {projects.map((p) => {
                            const active = p.ID === projectID
                            return (
                              <DropdownMenuItem
                                key={p.ID}
                                className="gap-2"
                                disabled={moveToProjectMutation.isPending}
                                onSelect={() => {
                                  if (!active) moveToProjectMutation.mutate(p.ID)
                                }}
                              >
                                <Folder className="size-4 shrink-0 text-muted-foreground" />
                                <span className="flex-1 truncate">{p.name}</span>
                                {active && <Check className="size-4 shrink-0 text-primary" />}
                              </DropdownMenuItem>
                            )
                          })}
                          <DropdownMenuSeparator />
                          <DropdownMenuItem
                            className="gap-2"
                            onSelect={() => setCreateProjectOpen(true)}
                          >
                            <FolderPlus className="size-4 text-muted-foreground" />
                            新建项目
                          </DropdownMenuItem>
                        </>
                      ) : (
                        <div className="px-2 py-1.5 text-xs text-muted-foreground">
                          发送首条消息后即可加入项目
                        </div>
                      )}
                    </DropdownMenuSubContent>
                  </DropdownMenuPortal>
                </DropdownMenuSub>

                {/* 技能(Skills)：会话级临时启用，右弹清单多选，勾选叠加到 agent 配置之上 */}
                <DropdownMenuSub>
                  <DropdownMenuSubTrigger className="gap-2">
                    <Sparkles className="size-4 text-muted-foreground" />
                    <span className="flex-1">技能</span>
                    {selectedSkillNames.length > 0 && (
                      <Badge
                        variant="secondary"
                        className="mr-1 h-5 rounded-full px-1.5 text-[11px] font-medium"
                      >
                        {selectedSkillNames.length}
                      </Badge>
                    )}
                  </DropdownMenuSubTrigger>
                  <DropdownMenuPortal>
                    <DropdownMenuSubContent className="max-h-72 w-56 overflow-y-auto">
                      {availableSkills.length === 0 ? (
                        <div className="px-2 py-1.5 text-xs text-muted-foreground">
                          暂无可用技能
                        </div>
                      ) : (
                        availableSkills.map((s) => (
                          <DropdownMenuCheckboxItem
                            key={s.ID ?? s.name}
                            checked={selectedSkillNames.includes(s.name)}
                            onCheckedChange={() => toggleSkill(s.name)}
                            onSelect={(e) => e.preventDefault()}
                            title={s.description || s.name}
                          >
                            <span className="truncate">{s.name}</span>
                          </DropdownMenuCheckboxItem>
                        ))
                      )}
                    </DropdownMenuSubContent>
                  </DropdownMenuPortal>
                </DropdownMenuSub>

                {/* 连接器(Connectors / MCP)：会话级临时启用，右弹清单多选 */}
                <DropdownMenuSub>
                  <DropdownMenuSubTrigger className="gap-2">
                    <Blocks className="size-4 text-muted-foreground" />
                    <span className="flex-1">连接器</span>
                    {selectedMcpIDs.length > 0 && (
                      <Badge
                        variant="secondary"
                        className="mr-1 h-5 rounded-full px-1.5 text-[11px] font-medium"
                      >
                        {selectedMcpIDs.length}
                      </Badge>
                    )}
                  </DropdownMenuSubTrigger>
                  <DropdownMenuPortal>
                    <DropdownMenuSubContent className="max-h-72 w-56 overflow-y-auto">
                      {availableMcps.length === 0 ? (
                        <div className="px-2 py-1.5 text-xs text-muted-foreground">
                          暂无可用连接器
                        </div>
                      ) : (
                        availableMcps.map((m) => (
                          <DropdownMenuCheckboxItem
                            key={m.ID}
                            checked={selectedMcpIDs.includes(m.ID)}
                            onCheckedChange={() => toggleMcp(m.ID)}
                            onSelect={(e) => e.preventDefault()}
                            title={m.description || m.name}
                          >
                            <span className="truncate">{m.name}</span>
                          </DropdownMenuCheckboxItem>
                        ))
                      )}
                    </DropdownMenuSubContent>
                  </DropdownMenuPortal>
                </DropdownMenuSub>

                {/* 联网搜索(Web search)：知乎 global_search；勾选态浏览器缓存为新对话默认值。
                    对齐 Claude：对号放在右侧(故用 DropdownMenuItem 手动放 Check，而非左侧指示的 CheckboxItem) */}
                <DropdownMenuItem
                  className="gap-2"
                  onSelect={(e) => {
                    e.preventDefault()
                    toggleWebSearch()
                  }}
                >
                  <Globe className="size-4 text-muted-foreground" />
                  <span className="flex-1">联网搜索</span>
                  {webSearchOn && <Check className="size-4 text-primary" />}
                </DropdownMenuItem>

                {/* 代码沙箱 / 浏览器：默认开启且需要时自动调用(对齐 Claude)，不作为可见开关暴露——
                    面板在 AI 实际操作浏览器时自动打开(见 use-chat-sse)，无需手动入口。 */}
              </DropdownMenuContent>
            </DropdownMenu>
            )}

            {/* 当前会话已归属某项目：只显示文件夹图标；悬浮显示项目名，点击可移出 */}
            {currentProject && (
              <Popover>
                <Tooltip>
                  <TooltipTrigger asChild>
                    <PopoverTrigger asChild>
                      <Button
                        variant="ghost"
                        size="icon"
                        className="relative h-10 w-10 rounded-xl bg-primary/10 hover:bg-primary/15 transition-all duration-200"
                        title=""
                      >
                        <Folder className="h-5 w-5 text-primary" />
                        <span className="sr-only">{currentProject.name}</span>
                      </Button>
                    </PopoverTrigger>
                  </TooltipTrigger>
                  <TooltipContent side="top">{currentProject.name}</TooltipContent>
                </Tooltip>
                <PopoverContent align="start" side="top" className="w-56 p-1.5">
                  <div className="flex items-center gap-2 px-2 py-1.5 text-sm">
                    <Folder className="size-4 shrink-0 text-primary" />
                    <span className="flex-1 truncate font-medium">
                      {currentProject.name}
                    </span>
                  </div>
                  <div className="my-1 h-px bg-border" />
                  <button
                    type="button"
                    className={menuItemCls}
                    disabled={moveToProjectMutation.isPending}
                    onClick={() => moveToProjectMutation.mutate(0)}
                  >
                    <X className="size-4 text-muted-foreground" />
                    移出项目
                  </button>
                </PopoverContent>
              </Popover>
            )}

            <Input
              ref={fileInputRef}
              type="file"
              multiple
              className="hidden"
              onChange={handleFileInputChange}
              accept={
                imageUploadBlocked
                  ? CHAT_FILE_ACCEPT_NO_IMAGE
                  : CHAT_FILE_ACCEPT_WITH_IMAGE
              }
            />
            {/* @专家是隐藏用法：不再显示触发按钮，直接在输入框打 @ 即可唤出下拉 */}

            {/* 创作台底排 pills（即梦式：四枚描边胶囊，仅创作台开）：Agent 模式 ⌄ / 自动 / 使用技能 / @ */}
            {creationTypeSelector && (
              <div className="flex items-center gap-2">
                <DropdownMenu>
                  <DropdownMenuTrigger asChild>
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      className="h-9 gap-1.5 rounded-lg border-border px-3 text-sm font-medium text-primary hover:text-primary"
                      disabled={isStreamingActive}
                      title="选择创作类型"
                    >
                      {(() => {
                        const Icon =
                          CREATION_TYPE_OPTIONS.find((o) => o.key === creationMode)?.icon ??
                          Sparkles
                        return <Icon className="h-4 w-4" />
                      })()}
                      <span>{currentCreationTypeLabel}</span>
                      <ChevronDown className="h-3.5 w-3.5 opacity-60" />
                    </Button>
                  </DropdownMenuTrigger>
                  <DropdownMenuContent align="start" side="top" className="w-44">
                    <DropdownMenuLabel className="text-xs font-normal text-muted-foreground">
                      创作类型
                    </DropdownMenuLabel>
                    {CREATION_TYPE_OPTIONS.map((o) => {
                      const Icon = o.icon
                      const checked = o.inChat && o.key === creationMode
                      return (
                        <DropdownMenuItem
                          key={o.key}
                          onSelect={() => handleCreationTypeSelect(o.key)}
                          className={cn('gap-2', checked && 'bg-accent')}
                        >
                          <Icon className="h-4 w-4 text-muted-foreground" />
                          <span className="flex-1">{o.label}</span>
                          {checked && <Check className="h-4 w-4 text-primary" />}
                        </DropdownMenuItem>
                      )
                    })}
                  </DropdownMenuContent>
                </DropdownMenu>

                {/* Agent 模式：自动 / 使用技能 / @；其它模态：显示该模态「专属控件」(对齐即梦底栏随模态变) */}
                {creationMode === 'agent' ? (
                  <>
                    {/* 自动：让创作 Agent 自行判断该出图/出视频还是继续对话 */}
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      className="h-9 gap-1.5 rounded-lg border-border px-3 text-sm text-foreground"
                      onClick={() => setCreationMode('agent')}
                      disabled={isStreamingActive}
                      title="自动：由创作 Agent 判断该生成图片 / 视频，还是继续对话"
                    >
                      <SlidersHorizontal className="h-4 w-4" />
                      自动
                    </Button>

                    {/* 使用技能：等价在行首输入「/」唤出技能面板 */}
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      className="relative h-9 gap-1.5 rounded-lg border-border px-3 text-sm text-muted-foreground"
                      onClick={handleStudioSlashPill}
                      disabled={isStreamingActive}
                      title="使用技能（等同输入 /）"
                    >
                      <span className="relative">
                        <Rocket className="h-4 w-4" />
                        <span
                          className={cn(
                            'absolute -right-0.5 -top-0.5 h-1.5 w-1.5 rounded-full',
                            selectedSkillNames.length > 0 ? 'bg-primary' : 'bg-primary/50'
                          )}
                        />
                      </span>
                      使用技能
                    </Button>

                    {/* @：添加主体 / 呼叫专家（等价输入 @） */}
                    <Button
                      type="button"
                      variant="outline"
                      size="icon"
                      className="h-9 w-9 rounded-lg border-border text-muted-foreground"
                      onClick={handleStudioMentionPill}
                      disabled={isStreamingActive}
                      title="@ 添加主体 / 专家"
                    >
                      <AtSign className="h-4 w-4" />
                    </Button>
                  </>
                ) : (
                  <>
                    {creationMode === 'image' && (
                      <>
                        <ControlPill label="比例" value={imgAspect} options={IMG_ASPECTS} onChange={setImgAspect} disabled={isStreamingActive} />
                        <ControlPill label="数量" value={imgCount} options={IMG_COUNTS} onChange={setImgCount} disabled={isStreamingActive} />
                      </>
                    )}
                    {creationMode === 'video' && (
                      <>
                        <ControlPill label="比例" value={vidAspect} options={VID_ASPECTS} onChange={setVidAspect} disabled={isStreamingActive} />
                        <ControlPill label="时长" value={vidDuration} options={VID_DURATIONS} onChange={setVidDuration} disabled={isStreamingActive} />
                      </>
                    )}
                    {creationMode === 'music' && (
                      <ControlPill label="时长" value={musicDuration} options={MUSIC_DURATIONS} onChange={setMusicDuration} disabled={isStreamingActive} />
                    )}
                    {creationMode === 'voice' && (
                      <ControlPill label="音色" value={voiceId} options={VOICE_PRESETS} onChange={setVoiceId} disabled={isStreamingActive} />
                    )}
                    {/* 数字人：形象由工具自动选取(或对话内指定形象名称)，暂不放下拉 */}
                  </>
                )}
              </div>
            )}
          </div>

          {/* Message input container - 第一行全宽 */}
          <div
            className={cn(
              'relative flex min-w-0',
              composerExpanded ? 'order-first w-full' : 'order-1 flex-1',
              creationTypeSelector ? 'items-start' : 'items-center'
            )}
          >
            {focusExpandable && !composerExpanded && (
              <span className="flex size-10 shrink-0 items-center justify-center text-muted-foreground" aria-hidden>
                <Bot className="size-5" />
              </span>
            )}
            {/* 创作台：即梦式竖版上传卡片（点开文件选择器上传参考图/视频），置于文本框左侧 */}
            {creationTypeSelector && (
              <button
                type="button"
                onClick={() => fileInputRef.current?.click()}
                disabled={isStreamingActive}
                className="mr-3 mt-0.5 flex h-16 w-12 shrink-0 -rotate-6 items-center justify-center rounded-lg border border-border/60 bg-background text-muted-foreground/50 shadow-sm transition-all hover:-rotate-3 hover:border-border hover:text-primary disabled:cursor-not-allowed disabled:opacity-50"
                title="上传参考图 / 视频"
              >
                {/* 卡片倾斜，「+」反向旋转保持竖直（对齐即梦） */}
                <Plus className="h-4 w-4 rotate-6" strokeWidth={1.75} />
              </button>
            )}
            {/* 斜杠命令面板(外层 Popover，锚在输入框容器)：与 @ 浮层互斥，二者不会同时打开 */}
            <Popover open={slashOpen} onOpenChange={setSlashOpen}>
              <PopoverAnchor asChild>
                <div className="relative min-w-0 flex-1">
                  {/* 创作台：即梦式富占位，空输入时覆盖在文本框上，不拦截输入。
                      Agent 模式含填色 @ 胶囊；其余模态显示该模态的示例(占位随模态变，对齐即梦)。 */}
                  {creationTypeSelector && !messageContent && (
                    <div className="pointer-events-none absolute inset-0 flex items-start px-2 py-1.5 text-base text-muted-foreground/60">
                      {creationMode === 'agent' ? (
                        <span className="leading-[1.6]">
                          输入想法、剧本或上传参考，支持 “/” 使用技能，
                          <span className="mx-1 inline-block h-[18px] w-[18px] rounded-full bg-primary text-center align-middle text-[11px] font-medium leading-[18px] text-primary-foreground">
                            @
                          </span>
                          添加主体，和 Agent 一起创作
                        </span>
                      ) : (
                        <span className="leading-[1.6]">{currentCreationPlaceholder}</span>
                      )}
                    </div>
                  )}
                  <Popover open={mentionOpen} onOpenChange={setMentionOpen}>
                    <PopoverAnchor asChild>
                      <Textarea
                        ref={textareaRef}
                  value={messageContent}
                  onChange={handleTextareaChange}
                  onKeyDown={handleKeyDown}
                  onPaste={handlePaste}
                  placeholder={
                    creationTypeSelector
                      ? '' // 创作台用上方富占位（带 @ 胶囊）代替纯文本 placeholder
                      : (placeholderOverride ??
                        // 智能体配置的「输入引导」：告诉用户第一条消息发什么、什么格式
                        (agent?.inputGuide?.trim() ||
                          (hasExperts || hasSubjects
                            ? `输入消息，按 Enter 发送（输入 @ 可指定${hasExperts ? '专家' : ''}${hasExperts && hasSubjects ? '/' : ''}${hasSubjects ? '主体' : ''}）...`
                            : '输入消息，按 Enter 发送...')))
                  }
                  className={cn(
                    'max-h-[360px] w-full resize-none overflow-y-auto border-0 bg-transparent px-2 text-base shadow-none transition-[min-height,padding] duration-200 motion-reduce:transition-none focus:outline-none focus:ring-0 focus-within:ring-0 focus-visible:ring-0 placeholder:text-muted-foreground/60',
                    composerExpanded ? 'min-h-[112px] py-2' : 'min-h-[40px] py-1.5'
                  )}
                  rows={1}
                  disabled={isStreamingActive}
                />
              </PopoverAnchor>
              <PopoverContent
                className="w-72 p-0"
                align="start"
                side="top"
                onOpenAutoFocus={(e) => {
                  // 保持焦点在输入框，键盘交互通过 Command 的 cmdk 全局监听处理
                  e.preventDefault()
                }}
              >
                <Command shouldFilter={false}>
                  {mentionQuery ? (
                    <div className="border-b px-3 py-2 text-xs text-muted-foreground">
                      匹配 “{mentionQuery}”
                    </div>
                  ) : null}
                  <CommandList>
                    <CommandEmpty>无匹配项</CommandEmpty>
                    {filteredExperts.length > 0 && (
                      <CommandGroup heading={hasSubjects ? '专家' : undefined}>
                        {filteredExperts.map((expert, idx) => (
                          <CommandItem
                            key={expert.uuid}
                            value={expert.name}
                            onSelect={() => handleSelectExpert(expert)}
                            onMouseEnter={() => setMentionHighlight(idx)}
                            className={cn(
                              'gap-2',
                              idx === mentionHighlight && 'bg-accent'
                            )}
                          >
                            <Avatar className="h-6 w-6">
                              {expert.avatar && expert.avatar.startsWith('http') ? (
                                <AvatarImage src={expert.avatar} alt={expert.name} />
                              ) : null}
                              <AvatarFallback className="text-xs">
                                {expert.avatar && !expert.avatar.startsWith('http') ? (
                                  expert.avatar
                                ) : (
                                  <Bot className="h-3 w-3" />
                                )}
                              </AvatarFallback>
                            </Avatar>
                            <span className="truncate">{expert.name}</span>
                          </CommandItem>
                        ))}
                      </CommandGroup>
                    )}
                    {/* @主体：选中后作为生图垫图参照(1:1 忠实还原)，与专家共用一个 @ 浮层 */}
                    {filteredSubjects.length > 0 && (
                      <CommandGroup heading={hasExperts ? '主体' : undefined}>
                        {filteredSubjects.map((subject, idx) => {
                          const gIdx = filteredExperts.length + idx
                          return (
                            <CommandItem
                              key={`subject-${subject.ID}`}
                              value={`subject-${subject.name}`}
                              onSelect={() => handleSelectSubject(subject)}
                              onMouseEnter={() => setMentionHighlight(gIdx)}
                              className={cn(
                                'gap-2',
                                gIdx === mentionHighlight && 'bg-accent'
                              )}
                            >
                              <Avatar className="h-6 w-6 rounded-md">
                                {subject.coverUrl ? (
                                  <AvatarImage
                                    src={subject.coverUrl}
                                    alt={subject.name}
                                    className="object-cover"
                                  />
                                ) : null}
                                <AvatarFallback className="rounded-md text-xs">
                                  <ImageIcon className="h-3 w-3" />
                                </AvatarFallback>
                              </Avatar>
                              <span className="truncate">{subject.name}</span>
                              <span className="ml-auto text-xs text-muted-foreground">主体</span>
                            </CommandItem>
                          )
                        })}
                      </CommandGroup>
                    )}
                  </CommandList>
                </Command>
              </PopoverContent>
                  </Popover>
                </div>
              </PopoverAnchor>
              {/* 斜杠命令面板内容：增加文件 + 可启用技能，键盘/鼠标皆可选 */}
              <PopoverContent
                className="w-72 p-0"
                align="start"
                side="top"
                onOpenAutoFocus={(e) => e.preventDefault()}
              >
                <Command shouldFilter={false}>
                  <CommandList>
                    <CommandEmpty>无匹配项</CommandEmpty>
                    {slashShowFile && (
                      <CommandGroup>
                        <CommandItem
                          value="add-files"
                          onSelect={handleSlashPickFile}
                          onMouseEnter={() => setSlashHighlight(0)}
                          className={cn('gap-2', slashHighlight === 0 && 'bg-accent')}
                        >
                          <PaperclipIcon className="size-4 text-muted-foreground" />
                          <span className="flex flex-col items-start">
                            <span>增加文件 / 图片</span>
                            <span className="text-[11px] text-muted-foreground">
                              打开文件选择器
                            </span>
                          </span>
                        </CommandItem>
                      </CommandGroup>
                    )}
                    {slashSkills.length > 0 && (
                      <CommandGroup heading="技能">
                        {slashSkills.map((s, idx) => {
                          const gIdx = (slashShowFile ? 1 : 0) + idx
                          return (
                            <CommandItem
                              key={s.ID ?? s.name}
                              value={`skill-${s.name}`}
                              onSelect={() => handleSlashPickSkill(s.name)}
                              onMouseEnter={() => setSlashHighlight(gIdx)}
                              className={cn('gap-2', gIdx === slashHighlight && 'bg-accent')}
                              title={s.description || s.name}
                            >
                              <Sparkles className="size-4 text-muted-foreground" />
                              <span className="flex-1 truncate">{s.name}</span>
                            </CommandItem>
                          )
                        })}
                      </CommandGroup>
                    )}
                  </CommandList>
                  <div className="border-t px-3 py-1.5 text-xs text-muted-foreground">
                    / {slashQuery || '输入以筛选'}
                  </div>
                </Command>
              </PopoverContent>
            </Popover>
          </div>

          {/* 右侧控件组：创作模式 + 思考模式 + 模型选择器 + 发送，靠右(ml-auto)。
              创作台(creationTypeSelector)把创作类型/自动/技能/@ 挪到左侧 pills，右侧只留发送，
              并隐藏思考/模型选择器（对齐即梦：模型由创作 Agent 自动选择）。 */}
          <div
            className={cn(
              'order-3 ml-auto flex flex-shrink-0 items-center gap-1.5',
              focusExpandable && !composerExpanded && 'hidden'
            )}
          >
            {/* 图片模式 toggle：仅非创作台且配置了生图模型的 agent 显示（创作台走左侧下拉） */}
            {!creationTypeSelector && imageGenEnabled && (
              <Button
                type="button"
                variant={creationMode === 'image' ? 'secondary' : 'ghost'}
                size="sm"
                className={cn(
                  'h-8 gap-1 rounded-lg px-2 text-sm',
                  creationMode === 'image' ? 'text-foreground' : 'text-muted-foreground'
                )}
                onClick={() => setCreationMode((m) => (m === 'image' ? 'agent' : 'image'))}
                disabled={isStreamingActive}
                title={
                  creationMode === 'image'
                    ? '图片模式：本轮直接生成图片（点击切回 Agent 模式）'
                    : 'Agent 模式（点击切换为图片模式，直接出图）'
                }
              >
                <ImageIcon className="h-4 w-4" />
                {creationMode === 'image' ? '图片模式' : null}
              </Button>
            )}
            {/* 模型+思考力度组合选择器（仿 Claude 客户端）：模型列表 + Effort 子菜单，
                触发器显示「模型名 · 档位」；未切换模型时展示当前默认模型；创作台隐藏 */}
            {!creationTypeSelector && (
              <ModelEffortSelector
                value={selectedModelId}
                onChange={handleModelChange}
                fallbackModel={defaultModel}
                reasoningMode={reasoningMode}
                onReasoningModeChange={handleReasoningModeChange}
                reasoningEffortSupported={effectiveReasoningEffortSupported}
                claudeEffortSupported={effectiveClaudeEffortSupported}
                disabled={isStreamingActive}
              />
            )}

            {/* 生成中：显示「停止」按钮可中途取消；否则有文字/附件时显示发送按钮(类 Claude)。
                用 streaming(本地状态 或 缓存里有流式消息)，确保即便输入框重挂也能显示停止。 */}
            {streaming ? (
              <Button
                size="icon"
                className="h-9 w-9 shrink-0 rounded-xl shadow-none transition-transform hover:scale-105 active:scale-95"
                onClick={handleStop}
                title="停止生成"
              >
                <Square className="h-3.5 w-3.5 fill-current" />
                <span className="sr-only">停止生成</span>
              </Button>
            ) : messageContent.trim() || fileList.length > 0 ? (
              <Button
                size="icon"
                className="h-9 w-9 shrink-0 rounded-xl shadow-none transition-transform hover:scale-105 active:scale-95"
                onClick={handleSendMessage}
                disabled={fileList.some((f) => f.status === 'uploading')}
                title="发送"
              >
                <ArrowUp className="h-4 w-4" />
                <span className="sr-only">发送消息</span>
              </Button>
            ) : (
              // 创作台：空输入时也常驻一个禁用发送圈（对齐即梦）
              creationTypeSelector && (
                <Button
                  size="icon"
                  disabled
                  className="h-9 w-9 shrink-0 rounded-xl bg-muted text-muted-foreground shadow-none hover:bg-muted"
                  title="请先输入内容"
                >
                  <ArrowUp className="h-4 w-4" />
                  <span className="sr-only">发送消息</span>
                </Button>
              )
            )}
          </div>
          {focusExpandable && !composerExpanded && (
            <Button
              type="button"
              variant="ghost"
              size="icon"
              className="order-3 size-10 shrink-0 rounded-full text-muted-foreground"
              onClick={() => {
                setIsComposerExpanded(true)
                requestAnimationFrame(() => textareaRef.current?.focus())
              }}
              aria-label="展开输入工具"
            >
              <SlidersHorizontal className="size-4" />
            </Button>
          )}
        </div>
      </div>
      </div>

      {/* 新建项目：居中弹窗(类 Claude「Create a project」)，建好后自动把当前会话加入 */}
      <Dialog open={createProjectOpen} onOpenChange={setCreateProjectOpen}>
        <DialogContent className="sm:max-w-[480px]">
          <DialogHeader>
            <DialogTitle className="text-xl">新建项目</DialogTitle>
          </DialogHeader>
          <div className="space-y-4 py-2">
            <div className="space-y-1.5">
              <label className="block text-sm font-medium">你在做什么项目？</label>
              <Input
                autoFocus
                value={newProjectName}
                onChange={(e) => setNewProjectName(e.target.value)}
                placeholder="给项目起个名字"
                onKeyDown={(e) => {
                  if (e.key === 'Enter' && !e.shiftKey) {
                    e.preventDefault()
                    submitCreateProject()
                  }
                }}
              />
            </div>
            <div className="space-y-1.5">
              <label className="block text-sm font-medium">想达成什么目标？</label>
              <Textarea
                value={newProjectDesc}
                onChange={(e) => setNewProjectDesc(e.target.value)}
                placeholder="描述项目、目标、主题等…（选填）"
                className="min-h-[96px] resize-none"
              />
            </div>
          </div>
          <DialogFooter>
            <Button
              variant="outline"
              onClick={() => setCreateProjectOpen(false)}
              disabled={createProjectMutation.isPending}
            >
              取消
            </Button>
            <Button onClick={submitCreateProject} disabled={!newProjectName.trim() || createProjectMutation.isPending}>
              {createProjectMutation.isPending ? (
                <Loader2 className="mr-2 size-4 animate-spin" />
              ) : null}
              创建项目
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  )
}
