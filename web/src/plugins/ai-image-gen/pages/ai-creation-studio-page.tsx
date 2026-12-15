import { useEffect, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import {
  AlertCircle,
  FolderOpen,
  Coins,
  Image as ImageIcon,
  Loader2,
  Sparkles,
  Video,
  Wand2,
} from 'lucide-react'

import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { getCreationAgent } from '@/plugins/agent/api'
import { getOrganizationPointBalance } from '@/plugins/organizational/api/points'
import { StandaloneChatPage } from '@/plugins/agent/pages/standalone-chat-page'
import { useAuthStore } from '@/store/auth.store'

import { ImageMode } from '../components/creation-studio/image-mode'
import { VideoMode } from '../components/creation-studio/video-mode'
import { WorksGallery } from '../components/creation-studio/works-gallery'

/**
 * AI 创作台（即梦式图标栏独立应用）
 *
 * 最左一条细图标栏切换多个区块：创作(对话) / 生成(表单) / 资产(作品库) /
 * 主体 / 灵感 / 画布。各区块组装现有能力组件，图标栏视觉对齐即梦（细栏+图标+小字），
 * 配色统一走项目 token。菜单已配 layoutMode=blank，本页占满整个视口。
 */

// 主体并入「资产」内的顶部 tab（生成历史 / 主体），对齐即梦；细图标栏只保留 创作/生成/资产。
type SectionKey = 'chat' | 'generate' | 'assets'

const SECTIONS: { key: SectionKey; label: string; icon: typeof Sparkles }[] = [
  { key: 'chat', label: '创作', icon: Sparkles },
  { key: 'generate', label: '生成', icon: Wand2 },
  { key: 'assets', label: '资产', icon: FolderOpen },
]

/** 积分余额小胶囊（还有几分）：读当前组织积分余额，浮在对话区右上角。 */
const PointsBalanceChip = () => {
  const user = useAuthStore((state) => state.user)
  const ownerKey = user?.org_id ? `org:${user.org_id}` : `user:${user?.ID ?? 0}`
  const { data: balance, isLoading } = useQuery({
    queryKey: ['creationStudioPointBalance', ownerKey],
    queryFn: () => getOrganizationPointBalance(),
    staleTime: 1000 * 30,
  })
  return (
    <span
      className="inline-flex items-center gap-1.5 rounded-full border bg-card px-3 py-1.5 text-[12.5px] font-semibold text-foreground shadow-sm"
      title="当前组织积分余额"
    >
      <Coins className="h-3.5 w-3.5 text-primary" />
      积分
      <b className="tabular-nums">{isLoading ? '…' : (balance ?? 0).toLocaleString()}</b>
    </span>
  )
}

/** 创作(对话)：绑定固定「创作 Agent」，懒创建拿 uuid 后渲染带会话列表的对话工作台。 */
const ChatSection = ({
  onOpenAssets,
}: {
  onOpenAssets: () => void
}) => {
  const user = useAuthStore((state) => state.user)
  const ownerKey = user?.org_id ? `org:${user.org_id}` : `user:${user?.ID ?? 0}`
  const {
    data: agent,
    isLoading,
    error,
  } = useQuery({
    queryKey: ['creationAgent', ownerKey],
    queryFn: getCreationAgent,
    staleTime: 1000 * 60 * 5,
    retry: 1,
  })

  if (isLoading) {
    return (
      <div className="flex h-full flex-1 items-center justify-center">
        <div className="flex flex-col items-center gap-3 text-muted-foreground">
          <Loader2 className="h-8 w-8 animate-spin" />
          <p className="text-sm">正在准备创作台…</p>
        </div>
      </div>
    )
  }

  if (error || !agent?.uuid) {
    const message =
      error instanceof Error && error.message
        ? error.message
        : '创作 Agent 尚未就绪，请先在「模型管理」配置默认对话模型 / 图片模型。'
    return (
      <div className="flex h-full flex-1 items-center justify-center p-8">
        <div className="max-w-md text-center">
          <AlertCircle className="mx-auto mb-4 h-12 w-12 text-destructive" />
          <h2 className="mb-2 text-xl font-semibold text-foreground">创作台暂不可用</h2>
          <p className="text-sm text-muted-foreground">{message}</p>
        </div>
      </div>
    )
  }

  return (
    <div className="relative h-full w-full">
      {/* 右上角浮层：积分余额（还有几分）+ 资产库入口 */}
      <div className="absolute right-4 top-3 z-20 flex items-center gap-2">
        <PointsBalanceChip />
        <Button variant="outline" size="sm" className="gap-1.5 rounded-full shadow-sm" onClick={onOpenAssets}>
          <FolderOpen className="h-4 w-4" />
          资产库
        </Button>
      </div>
      <StandaloneChatPage
        mode="internal"
        fixedAgentUUID={agent.uuid}
        embedded
        welcomeTitle="你好，想创作什么？"
        placeholderOverride={'输入想法、剧本或上传参考，支持 "/" 使用技能，@ 添加主体，和 Agent 一起创作'}
      />
    </div>
  )
}

type GenerateMode = 'image' | 'video'

const GENERATE_MODES: { key: GenerateMode; label: string; icon: typeof ImageIcon }[] = [
  { key: 'image', label: '图片', icon: ImageIcon },
  { key: 'video', label: '视频', icon: Video },
]

/** 生成(表单模式)：子 tab 切换图片/视频，渲染对应面板（面板自带左配置/中结果）。
 *  initialMode：外部(如对话区「创作类型」桥接)指定进入时预选的子 tab；变化时同步。 */
const GenerateSection = ({ initialMode }: { initialMode?: GenerateMode }) => {
  const [mode, setMode] = useState<GenerateMode>(initialMode ?? 'image')

  useEffect(() => {
    if (initialMode) setMode(initialMode)
  }, [initialMode])

  return (
    <div className="flex h-full min-h-0 w-full flex-col">
      <div className="flex h-12 shrink-0 items-center gap-1 border-b px-4">
        {GENERATE_MODES.map((m) => {
          const Icon = m.icon
          return (
            <button
              key={m.key}
              type="button"
              onClick={() => setMode(m.key)}
              className={cn(
                'flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm transition-colors',
                mode === m.key
                  ? 'bg-primary/10 font-medium text-primary'
                  : 'text-muted-foreground hover:bg-muted'
              )}
            >
              <Icon className="h-4 w-4" />
              {m.label}
            </button>
          )
        })}
      </div>
      <div className="min-h-0 flex-1">
        {mode === 'image' && <ImageMode />}
        {mode === 'video' && <VideoMode />}
      </div>
    </div>
  )
}

export const AiCreationStudioPage = () => {
  const [activeSection, setActiveSection] = useState<SectionKey>('chat')

  return (
    <div className="ai-creation-studio flex h-[100dvh] w-full overflow-hidden bg-background">
      {/* 最左细图标栏（即梦式：图标 + 小字竖排） */}
      <nav className="flex w-[72px] shrink-0 flex-col items-center gap-1 border-r bg-muted/30 py-3">
        {SECTIONS.map((s) => {
          const Icon = s.icon
          const active = activeSection === s.key
          return (
            <button
              key={s.key}
              type="button"
              onClick={() => setActiveSection(s.key)}
              className={cn(
                'flex w-14 flex-col items-center gap-1 rounded-lg py-2.5 transition-colors',
                active
                  ? 'bg-primary/10 text-primary'
                  : 'text-muted-foreground hover:bg-muted hover:text-foreground'
              )}
            >
              <Icon className="h-5 w-5" />
              <span className="text-[11px] leading-none">{s.label}</span>
            </button>
          )
        })}
      </nav>

      {/* 右侧内容区 */}
      <div className="flex min-w-0 flex-1 flex-col overflow-hidden">
        {activeSection === 'chat' && (
          <ChatSection
            onOpenAssets={() => setActiveSection('assets')}
          />
        )}
        {activeSection === 'generate' && <GenerateSection />}
        {activeSection === 'assets' && <WorksGallery />}
      </div>
    </div>
  )
}

export default AiCreationStudioPage
