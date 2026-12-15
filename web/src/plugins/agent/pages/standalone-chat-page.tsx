/**
 * StandaloneChatPage - 独立聊天页面 (ChatGPT 风格)
 * 全屏布局，不使用主应用的 Layout
 * 包含左侧对话历史列表 + 右侧聊天内容
 *
 * 支持两种模式：
 * - /agent/chat?id={uuid} - 内部模式（已登录用户）
 * - /agent/share?code={uuid} - 公开模式（匿名用户）
 */
import React, { useState, useCallback, useEffect, useMemo, useRef } from 'react'
import { useSearchParams } from 'react-router-dom'
import { useQuery, useMutation, useQueryClient, useInfiniteQuery } from '@tanstack/react-query'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import {
  AlertCircle,
  Loader2,
  Plus,
  Calendar,
  Bot,
  PanelLeftClose,
  PanelLeft,
} from 'lucide-react'
import { cn } from '@/lib/utils'
import { copyText } from '@/lib/clipboard'
import { toast } from 'sonner'

// Components
import { ChatContent } from '../components/chat-content'
import { StandaloneChatContent } from '../components/standalone-chat-content'
import { PublicSharePasswordGate } from '../components/public-share-password-gate'
import { ConversationList } from '../components/conversation-list'
import {
  ChatSidebarProvider,
  ChatSidebar as ChatSidebarComponent,
  ChatSidebarContent,
  ChatSidebarHeader,
  ChatSidebarFooter,
  ChatSidebarInset,
  useChatSidebar,
} from '@/components/ui/chat-sidebar'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
  DialogFooter,
} from '@/components/ui/dialog'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'

// Internal APIs
import {
  getAgentById,
  getAgentSessionList,
  deleteAgentSession,
  updateAgentSession,
  createSessionShare,
} from '../api'

// Public APIs
import { getPublicAgentInfo, getPublicSessions } from '../api/public-chat'

interface StandaloneChatPageProps {
  mode: 'internal' | 'public'
  /** 固定绑定的 agentUUID（内部模式）：传入则覆盖 URL 参数，用于「AI 创作台」等固定 agent 的入口。 */
  fixedAgentUUID?: string
  /** 嵌入模式：本页被放进 MainLayout 菜单页内(如 AI 创作台)时用 h-full 撑满外层定高容器，
   *  而非独立全屏路由的 h-[100dvh]（否则会溢出顶栏高度）。 */
  embedded?: boolean
  /** 落地页欢迎标题覆盖：透传给 ChatContent(创作台传「你好，想创作什么？」)。 */
  welcomeTitle?: string
  /** 隐藏落地页中重复的智能体身份标题。 */
  hideWelcomeHeader?: boolean
  /** 输入框 placeholder 覆盖：透传给 ChatContent(创作台传即梦文案)。 */
  placeholderOverride?: string
  /** 即梦式「创作类型」下拉开关：透传给 ChatContent；默认关，仅创作台开启。 */
  creationTypeSelector?: boolean
  /** 「创作类型」选中非对话工具(音乐/配音/数字人/动作模仿)时的回调：透传给 ChatContent。 */
  onCreationTypeToForm?: (mode: 'music' | 'voice' | 'digital-human' | 'action') => void
  /** 会话列表中追加业务元数据（例如提示词版本）。 */
  sessionMetaByID?: Record<string, { badge: string; meta?: string }>
  /** 覆盖会话栏标题；传入时不再重复展示智能体头像、名称和“历史会话”。 */
  conversationSidebarTitle?: string
  /** 由嵌入业务自己控制对话可见性时，禁用通用外链分享。 */
  disableSessionShare?: boolean
  /** 嵌入模式的会话侧栏宽度。 */
  sidebarWidth?: string
}

const TODAY_LABEL = '今天'
const YESTERDAY_LABEL = '昨天'
const WEEKDAY_LABELS = ['星期日', '星期一', '星期二', '星期三', '星期四', '星期五', '星期六']

// Helper to get date group
const getDateGroup = (timestamp: number): string => {
  const today = new Date()
  today.setHours(0, 0, 0, 0)

  const yesterday = new Date(today)
  yesterday.setDate(yesterday.getDate() - 1)

  const dateObj = new Date(timestamp)
  dateObj.setHours(0, 0, 0, 0)

  if (dateObj.getTime() === today.getTime()) {
    return TODAY_LABEL
  }

  if (dateObj.getTime() === yesterday.getTime()) {
    return YESTERDAY_LABEL
  }

  const diffTime = Math.abs(today.getTime() - dateObj.getTime())
  const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24))

  if (diffDays < 7) {
    return dateObj.toLocaleDateString('zh-CN', { weekday: 'long' })
  }

  return dateObj.toLocaleDateString('zh-CN', {
    month: 'short',
    day: 'numeric',
  })
}

// Helper to format display time
const displayTime = (timestamp: number): string => {
  const now = Date.now()
  const diff = now - timestamp

  const seconds = Math.floor(diff / 1000)
  const minutes = Math.floor(seconds / 60)
  const hours = Math.floor(minutes / 60)
  const days = Math.floor(hours / 24)

  if (seconds < 30) return '刚刚'
  if (minutes < 1) return `${seconds}秒前`
  if (hours < 1) return `${minutes}分钟前`
  if (days < 1) return `${hours}小时前`
  if (days === 1) return YESTERDAY_LABEL
  if (days < 7) return `${days}天前`

  const date = new Date(timestamp)
  return date.toLocaleDateString('zh-CN', { month: 'short', day: 'numeric' })
}

// Sidebar component
function ChatSidebar({
  agentName,
  agentAvatar,
  conversationSidebarTitle,
  conversationItems,
  selectedSessionId,
  handleActiveChange,
  handleStartNewChat,
  handleDeleteSession,
  handleRenameSession,
  handleShareSession,
  handlePinSession,
  isLoadingSessions,
  mode,
  hasNextPage,
  isFetchingNextPage,
  onLoadMore,
}: {
  agentName: string
  agentAvatar?: string | null
  conversationSidebarTitle?: string
  conversationItems: any[]
  selectedSessionId: string | null
  handleActiveChange: (sessionId: string) => void
  handleStartNewChat: () => void
  handleDeleteSession?: (sessionId: string) => void
  handleRenameSession?: (sessionId: string, newTitle: string) => void
  handleShareSession?: (sessionId: string) => void
  handlePinSession?: (sessionId: string, isPinned: boolean) => void
  isLoadingSessions: boolean
  mode: 'internal' | 'public'
  hasNextPage?: boolean
  isFetchingNextPage?: boolean
  onLoadMore?: () => void
}) {
  const { state, toggleSidebar } = useChatSidebar()
  const isCollapsed = state === 'collapsed'
  const scrollAreaRef = useRef<HTMLDivElement>(null)

  // Handle scroll to load more
  const handleScroll = useCallback(
    (event: React.UIEvent<HTMLDivElement>) => {
      const target = event.target as HTMLDivElement
      const { scrollTop, scrollHeight, clientHeight } = target

      // Load more when scrolled to bottom (with 100px threshold)
      if (scrollHeight - scrollTop - clientHeight < 100) {
        if (hasNextPage && !isFetchingNextPage && onLoadMore) {
          onLoadMore()
        }
      }
    },
    [hasNextPage, isFetchingNextPage, onLoadMore]
  )

  // Groupable configuration for date-based grouping
  const groupableConfig = useMemo(() => {
    return {
      sort: (a: string, b: string): number => {
        const dateOrder = [TODAY_LABEL, YESTERDAY_LABEL]
        const aIndex = dateOrder.indexOf(a)
        const bIndex = dateOrder.indexOf(b)

        if (aIndex !== -1 && bIndex !== -1) {
          return aIndex - bIndex
        } else if (aIndex !== -1) {
          return -1
        } else if (bIndex !== -1) {
          return 1
        }

        const aWeekdayIndex = WEEKDAY_LABELS.indexOf(a)
        const bWeekdayIndex = WEEKDAY_LABELS.indexOf(b)

        if (aWeekdayIndex !== -1 && bWeekdayIndex !== -1) {
          return aWeekdayIndex - bWeekdayIndex
        } else if (aWeekdayIndex !== -1) {
          return -1
        } else if (bWeekdayIndex !== -1) {
          return 1
        }

        try {
          const dateA = new Date(a)
          const dateB = new Date(b)
          if (!isNaN(dateA.getTime()) && !isNaN(dateB.getTime())) {
            return dateB.getTime() - dateA.getTime()
          }
        } catch (e) {
          // Ignore parsing errors
        }

        return a.localeCompare(b) > 0 ? -1 : 1
      },
      title: (group: string, { components: { GroupTitle } }: any) => (
        <GroupTitle>
          <div className="flex items-center space-x-2 px-2 py-1 text-xs text-muted-foreground">
            <Calendar className="h-3 w-3" />
            <span>{group}</span>
          </div>
        </GroupTitle>
      ),
    }
  }, [])

  return (
    <div className="h-full flex flex-col">
      {/* Header with Agent info and toggle button */}
      <ChatSidebarHeader className="border-b border-border/50 flex-shrink-0">
        <div
          className={cn('flex items-center gap-3 px-3 py-3', isCollapsed && 'justify-center px-0')}
        >
          {!conversationSidebarTitle &&
            (agentAvatar ? (
              <span className="text-2xl shrink-0">{agentAvatar}</span>
            ) : (
              <div className="w-8 h-8 rounded-full bg-muted flex items-center justify-center shrink-0">
                <Bot className="h-4 w-4 text-muted-foreground" />
              </div>
            ))}
          {!isCollapsed && (
            <>
              <div className="min-w-0 flex-1">
                <h2 className="text-sm font-semibold truncate">
                  {conversationSidebarTitle || agentName}
                </h2>
                {!conversationSidebarTitle && (
                  <p className="text-xs text-muted-foreground">
                    {mode === 'public' ? '公开对话' : '历史会话'}
                  </p>
                )}
              </div>
              {/* Toggle button - only show when expanded */}
              <Tooltip>
                <TooltipTrigger asChild>
                  <Button
                    variant="ghost"
                    size="icon"
                    className="h-8 w-8 shrink-0"
                    onClick={toggleSidebar}
                  >
                    <PanelLeftClose className="h-4 w-4" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent side="right">收起侧边栏</TooltipContent>
              </Tooltip>
            </>
          )}
        </div>
        {/* Toggle button when collapsed - separate row for better alignment */}
        {isCollapsed && (
          <div className="flex justify-center pb-2">
            <Tooltip>
              <TooltipTrigger asChild>
                <Button variant="ghost" size="icon" className="h-8 w-8" onClick={toggleSidebar}>
                  <PanelLeft className="h-4 w-4" />
                </Button>
              </TooltipTrigger>
              <TooltipContent side="right">展开侧边栏</TooltipContent>
            </Tooltip>
          </div>
        )}
      </ChatSidebarHeader>

      {/* Conversation list with scroll */}
      <ChatSidebarContent className="flex-1 min-h-0">
        <div ref={scrollAreaRef} className="scrollbar-hover h-full px-2 overflow-y-auto" onScroll={handleScroll}>
          {isLoadingSessions ? (
            <div className="text-center py-4 text-muted-foreground">
              {!isCollapsed && (
                <div className="flex items-center justify-center gap-2">
                  <Loader2 className="h-4 w-4 animate-spin" />
                  <span>加载中...</span>
                </div>
              )}
            </div>
          ) : conversationItems.length === 0 ? (
            <div className="text-center py-4 text-muted-foreground">
              {!isCollapsed && '暂无对话记录'}
            </div>
          ) : (
            !isCollapsed && (
              <>
                <ConversationList
                  items={conversationItems}
                  activeKey={selectedSessionId || undefined}
                  onActiveChange={handleActiveChange}
                  onDelete={mode === 'internal' ? handleDeleteSession : undefined}
                  onRename={mode === 'internal' ? handleRenameSession : undefined}
                  onShare={handleShareSession}
                  onPin={mode === 'internal' ? handlePinSession : undefined}
                  groupable={groupableConfig}
                  styles={{
                    item: {
                      padding: '10px',
                      borderRadius: '4px',
                      margin: '4px 0',
                    },
                  }}
                />
                {/* Load more indicator */}
                {isFetchingNextPage && (
                  <div className="flex items-center justify-center py-3">
                    <Loader2 className="h-4 w-4 animate-spin text-muted-foreground" />
                  </div>
                )}
                {hasNextPage && !isFetchingNextPage && (
                  <div className="text-center py-2">
                    <Button
                      variant="ghost"
                      size="sm"
                      className="text-xs text-muted-foreground"
                      onClick={onLoadMore}
                    >
                      加载更多
                    </Button>
                  </div>
                )}
              </>
            )
          )}
        </div>
      </ChatSidebarContent>

      {/* Footer with New Chat button */}
      <ChatSidebarFooter className="border-t border-border/50 p-2 flex-shrink-0">
        <div className="flex flex-col gap-2">
          <Tooltip>
            <TooltipTrigger asChild>
              <Button
                variant="ghost"
                className={cn(
                  'hover:bg-muted/50 w-full',
                  isCollapsed ? 'justify-center' : 'justify-start'
                )}
                title="开始新对话"
                onClick={handleStartNewChat}
              >
                <Plus className="h-5 w-5" />
                {!isCollapsed && <span className="ml-2">新对话</span>}
              </Button>
            </TooltipTrigger>
            {isCollapsed && <TooltipContent side="right">新对话</TooltipContent>}
          </Tooltip>
        </div>
      </ChatSidebarFooter>
    </div>
  )
}

// Empty state component
function EmptyState({
  agentName,
  agentAvatar,
  agentDescription,
}: {
  agentName: string
  agentAvatar?: string | null
  agentDescription?: string | null
}) {
  return (
    <div className="flex-1 flex items-center justify-center bg-muted/10">
      <div className="text-center p-8 max-w-md">
        <div className="w-16 h-16 rounded-full bg-primary/10 flex items-center justify-center mx-auto mb-4">
          {agentAvatar ? (
            <span className="text-3xl">{agentAvatar}</span>
          ) : (
            <Bot className="h-8 w-8 text-primary" />
          )}
        </div>
        <h2 className="text-xl font-semibold mb-2 text-foreground">欢迎使用 {agentName}</h2>
        <p className="text-muted-foreground mb-6">
          {agentDescription || '从左侧选择历史会话，或开始一段新的对话'}
        </p>
      </div>
    </div>
  )
}

// Error state component
function ErrorState({ message, onRetry }: { message: string; onRetry?: () => void }) {
  return (
    <div className="min-h-screen bg-background flex items-center justify-center">
      <div className="text-center p-8 max-w-md">
        <AlertCircle size={48} className="mx-auto text-destructive mb-4" />
        <h2 className="text-xl font-semibold mb-2 text-destructive">访问失败</h2>
        <p className="text-muted-foreground mb-6">{message}</p>
        <div className="flex gap-3 justify-center">
          {onRetry && (
            <Button variant="outline" onClick={onRetry}>
              重试
            </Button>
          )}
          <Button variant="outline" onClick={() => window.close()}>
            关闭页面
          </Button>
        </div>
      </div>
    </div>
  )
}

export function StandaloneChatPage({
  mode,
  fixedAgentUUID,
  embedded,
  welcomeTitle,
  hideWelcomeHeader,
  placeholderOverride,
  creationTypeSelector,
  onCreationTypeToForm,
  sessionMetaByID,
  conversationSidebarTitle,
  disableSessionShare,
  sidebarWidth,
}: StandaloneChatPageProps) {
  const [searchParams, setSearchParams] = useSearchParams()
  const queryClient = useQueryClient()

  // 根据模式获取不同的参数
  // fixedAgentUUID 优先（AI 创作台等固定 agent 入口）；否则内部模式兼容 ?id= 与 ?agentUUID=，公开模式用 ?code=
  const agentUUID =
    mode === 'internal' && fixedAgentUUID
      ? fixedAgentUUID
      : mode === 'public'
        ? searchParams.get('code')
        : searchParams.get('id') || searchParams.get('agentUUID')

  const sessionIdFromUrl = searchParams.get('sessionId')
  const [currentSessionId, setCurrentSessionId] = useState<string | null>(sessionIdFromUrl)
  const [deleteConfirmDialog, setDeleteConfirmDialog] = useState<{
    open: boolean
    sessionId: string | null
    sessionTitle: string | null
  }>({ open: false, sessionId: null, sessionTitle: null })

  // 公开模式口令门：通过校验后暂存口令（state + sessionStorage，按分享码隔离）
  const sharePwKey = agentUUID ? `agent_share_pw_${agentUUID}` : ''
  const [unlockPassword, setUnlockPassword] = useState<string>(() =>
    sharePwKey ? sessionStorage.getItem(sharePwKey) || '' : ''
  )
  const handleUnlocked = useCallback(
    (password: string) => {
      setUnlockPassword(password)
      if (sharePwKey) sessionStorage.setItem(sharePwKey, password)
    },
    [sharePwKey]
  )

  // 同步 URL 中的 sessionId
  useEffect(() => {
    setCurrentSessionId(sessionIdFromUrl ?? null)
  }, [sessionIdFromUrl])

  // 获取 Agent 信息 - 内部模式
  const {
    data: internalAgentData,
    isLoading: isLoadingInternalAgent,
    error: internalAgentError,
    refetch: refetchInternal,
  } = useQuery({
    queryKey: ['agent', agentUUID],
    queryFn: () => getAgentById(agentUUID!),
    enabled: mode === 'internal' && !!agentUUID,
    staleTime: 1000 * 60 * 5,
    retry: 1,
  })

  // 获取 Agent 信息 - 公开模式
  const {
    data: publicAgentData,
    isLoading: isLoadingPublicAgent,
    error: publicAgentError,
    refetch: refetchPublic,
  } = useQuery({
    queryKey: ['publicAgentInfo', agentUUID],
    queryFn: () => getPublicAgentInfo(agentUUID!),
    enabled: mode === 'public' && !!agentUUID,
    staleTime: 1000 * 60 * 5,
    retry: 1,
  })

  // 获取会话列表 - 内部模式（使用无限查询支持分页）
  const PAGE_SIZE = 20
  const {
    data: internalSessionsData,
    isLoading: isLoadingInternalSessions,
    fetchNextPage: fetchNextInternalPage,
    hasNextPage: hasNextInternalPage,
    isFetchingNextPage: isFetchingNextInternalPage,
  } = useInfiniteQuery({
    queryKey: ['agentSessions', agentUUID],
    queryFn: ({ pageParam = 1 }) =>
      getAgentSessionList({ page: pageParam, pageSize: PAGE_SIZE, agentUUID: agentUUID! }),
    enabled: mode === 'internal' && !!agentUUID,
    staleTime: 1000 * 60,
    initialPageParam: 1,
    getNextPageParam: (lastPage, allPages) => {
      const currentPage = allPages.length
      const totalPages = Math.ceil((lastPage.total ?? 0) / PAGE_SIZE)
      return currentPage < totalPages ? currentPage + 1 : undefined
    },
  })

  // 获取会话列表 - 公开模式（公开模式暂不支持分页，一次性获取）
  const { data: publicSessionsData, isLoading: isLoadingPublicSessions } = useQuery({
    queryKey: ['publicSessions', agentUUID],
    queryFn: () => getPublicSessions(agentUUID!),
    enabled: mode === 'public' && !!agentUUID,
    staleTime: 1000 * 60,
  })

  // Delete session mutation (internal mode only)
  const deleteSessionMutation = useMutation({
    mutationFn: (sessionId: string) => deleteAgentSession({ sessionID: sessionId }),
    onSuccess: (_, sessionId) => {
      toast.success('会话已删除')
      if (currentSessionId === sessionId) {
        setCurrentSessionId(null)
        const params = new URLSearchParams()
        if (mode === 'public') {
          params.set('code', agentUUID!)
        } else {
          params.set('id', agentUUID!)
        }
        setSearchParams(params, { replace: true })
      }
      queryClient.invalidateQueries({ queryKey: ['agentSessions', agentUUID] })
    },
    onError: (error: any) => {
      toast.error(`删除会话失败: ${error.message}`)
    },
  })

  // Rename session mutation (internal mode only)
  const renameSessionMutation = useMutation({
    mutationFn: ({ sessionId, newTitle }: { sessionId: string; newTitle: string }) =>
      updateAgentSession({ sessionID: sessionId, title: newTitle }),
    onSuccess: () => {
      toast.success('会话已重命名')
      queryClient.invalidateQueries({ queryKey: ['agentSessions', agentUUID] })
    },
    onError: (error: any) => {
      toast.error(`重命名会话失败: ${error.message}`)
    },
  })

  // Pin session mutation (internal mode only)
  const pinSessionMutation = useMutation({
    mutationFn: ({ sessionId, isPinned }: { sessionId: string; isPinned: boolean }) =>
      updateAgentSession({ sessionID: sessionId, isPinned }),
    onSuccess: (_, { isPinned }) => {
      toast.success(isPinned ? '会话已固定' : '已取消固定')
      queryClient.invalidateQueries({ queryKey: ['agentSessions', agentUUID] })
    },
    onError: (error: any) => {
      toast.error(`操作失败: ${error.message}`)
    },
  })

  const createShareMutation = useMutation({
    mutationFn: (sessionId: string) => createSessionShare({ sessionID: sessionId }),
    onSuccess: async (share) => {
      if (await copyText(share.shareURL)) {
        toast.success('分享链接已复制到剪贴板')
      } else {
        toast.error('复制失败，请手动复制')
      }
    },
    onError: (error: any) => {
      toast.error(`创建分享失败: ${error.message || '请稍后重试'}`)
    },
  })

  // 根据模式选择数据
  const agentData = mode === 'internal' ? internalAgentData : publicAgentData

  // 浏览器标签标题：用 agent 名（放在所有 early return 之前，保证 Hook 顺序稳定）
  useEffect(() => {
    const n = (agentData as { name?: string } | undefined)?.name
    if (n) document.title = n
  }, [agentData])

  const isLoadingAgent = mode === 'internal' ? isLoadingInternalAgent : isLoadingPublicAgent
  const agentError = mode === 'internal' ? internalAgentError : publicAgentError
  const refetch = mode === 'internal' ? refetchInternal : refetchPublic
  const isLoadingSessions =
    mode === 'internal' ? isLoadingInternalSessions : isLoadingPublicSessions
  const canShareSessions = mode === 'internal' && !disableSessionShare

  // Flatten infinite query data for internal mode
  const sessionsData = useMemo(() => {
    if (mode === 'internal') {
      return internalSessionsData?.pages.flatMap((page) => page.list || []) ?? []
    }
    return publicSessionsData ?? []
  }, [mode, internalSessionsData, publicSessionsData])

  // Pagination props (only for internal mode)
  const hasNextPage = mode === 'internal' ? hasNextInternalPage : false
  const isFetchingNextPage = mode === 'internal' ? isFetchingNextInternalPage : false
  const fetchNextPage = mode === 'internal' ? fetchNextInternalPage : undefined

  // Transform sessions to conversation items
  const conversationItems = useMemo(() => {
    if (!sessionsData) return []

    const sessions = Array.isArray(sessionsData) ? sessionsData : []

    // Sort by UpdatedAt or createdAt (pinned items handled by ConversationList)
    const sortedSessions = [...sessions].sort((a: any, b: any) => {
      const timeA = a.UpdatedAt
        ? new Date(a.UpdatedAt).getTime()
        : a.createdAt
          ? new Date(a.createdAt).getTime()
          : 0
      const timeB = b.UpdatedAt
        ? new Date(b.UpdatedAt).getTime()
        : b.createdAt
          ? new Date(b.createdAt).getTime()
          : 0
      return timeB - timeA
    })

    return sortedSessions.map((session: any) => {
      const timestamp = session.UpdatedAt
        ? new Date(session.UpdatedAt).getTime()
        : session.createdAt
          ? new Date(session.createdAt).getTime()
          : Date.now()

      const businessMeta = sessionMetaByID?.[session.sessionID || session.sessionId || '']
      return {
        key: session.sessionID || session.sessionId || '',
        label:
          session.title || `对话 ${(session.sessionID || session.sessionId || '').slice(0, 8)}`,
        timestamp,
        group: getDateGroup(timestamp),
        meta: businessMeta?.meta ?? displayTime(timestamp),
        badge: businessMeta?.badge,
        timeLabel: businessMeta ? displayTime(timestamp) : undefined,
        isPinned: session.isPinned || false,
      }
    })
  }, [sessionMetaByID, sessionsData])

  // Handle session selection
  const handleActiveChange = useCallback(
    (sessionId: string) => {
      setCurrentSessionId(sessionId)
      const params = new URLSearchParams(searchParams)
      params.set('sessionId', sessionId)
      setSearchParams(params, { replace: true })
    },
    [searchParams, setSearchParams]
  )

  // Handle new chat - just clear current session, don't create yet
  // Session will be created when user sends the first message
  const handleStartNewChat = useCallback(() => {
    setCurrentSessionId(null)
    const params = new URLSearchParams()
    if (mode === 'public') {
      params.set('code', agentUUID!)
    } else {
      params.set('id', agentUUID!)
    }
    // Remove sessionId from URL
    setSearchParams(params, { replace: true })
  }, [agentUUID, mode, setSearchParams])

  // 本次会话中「本地新建」的 sessionId 集合：这些还没进服务端列表(首条回复后才刷新)，
  // 不能被下方的「陈旧 sessionId 守卫」误清。
  const locallyCreatedSessionsRef = useRef<Set<string>>(new Set())

  // Handle session created callback from chat content
  // Don't refresh session list here - wait for first AI reply to complete
  const handleSessionCreated = useCallback(
    (newSessionId: string) => {
      locallyCreatedSessionsRef.current.add(newSessionId)
      setCurrentSessionId(newSessionId)
      const params = new URLSearchParams(searchParams)
      params.set('sessionId', newSessionId)
      setSearchParams(params, { replace: true })
      // Note: Don't refresh session list here
      // Session will appear in list after first reply completes with a generated title
    },
    [searchParams, setSearchParams]
  )

  // 公开模式陈旧 sessionId 守卫：URL 里的 ?sessionId= 无条件被当成当前会话，
  // 但匿名会话按 (session_id, end_user_id, is_anonymous) 鉴权。若这个 sessionId 不属于
  // 当前浏览器的匿名身份(常见于「把带 sessionId 的链接转发给别人」/换浏览器/清缓存/会话被删)，
  // 发消息会跳过建会话、直接命中一个查不到的会话 → 后端 400「会话不存在或无权访问」而卡死。
  // 列表加载完后，若当前 sessionId 既不在服务端列表、又不是本地刚建的，则丢弃它回到新对话落地页。
  useEffect(() => {
    if (mode !== 'public') return
    if (isLoadingPublicSessions || publicSessionsData === undefined) return
    if (!currentSessionId) return
    if (locallyCreatedSessionsRef.current.has(currentSessionId)) return
    const owned = publicSessionsData.some(
      (s) => (s.sessionID || s.sessionId) === currentSessionId
    )
    if (owned) return
    // 不属于当前匿名身份：清掉陈旧 sessionId，回到干净的新对话状态
    setCurrentSessionId(null)
    const params = new URLSearchParams()
    params.set('code', agentUUID!)
    setSearchParams(params, { replace: true })
  }, [
    mode,
    isLoadingPublicSessions,
    publicSessionsData,
    currentSessionId,
    agentUUID,
    setSearchParams,
  ])

  // Handle first reply complete - refresh session list（公开模式用旧 StandaloneChatContent 时仍需要）
  const handleFirstReplyComplete = useCallback(() => {
    if (mode === 'public') {
      queryClient.invalidateQueries({ queryKey: ['publicSessions', agentUUID] })
    } else {
      queryClient.invalidateQueries({ queryKey: ['agentSessions', agentUUID] })
    }
  }, [mode, agentUUID, queryClient])

  // Handle delete session
  const handleDeleteSession = useCallback(
    (sessionId: string) => {
      const session = conversationItems.find((item) => item.key === sessionId)
      setDeleteConfirmDialog({
        open: true,
        sessionId,
        sessionTitle: session?.label || '未知对话',
      })
    },
    [conversationItems]
  )

  const confirmDeleteSession = useCallback(() => {
    if (deleteConfirmDialog.sessionId) {
      deleteSessionMutation.mutate(deleteConfirmDialog.sessionId)
      setDeleteConfirmDialog({ open: false, sessionId: null, sessionTitle: null })
    }
  }, [deleteConfirmDialog.sessionId, deleteSessionMutation])

  // Handle rename session
  const handleRenameSession = useCallback(
    (sessionId: string, newTitle: string) => {
      renameSessionMutation.mutate({ sessionId, newTitle })
    },
    [renameSessionMutation]
  )

  // Handle pin session
  const handlePinSession = useCallback(
    (sessionId: string, isPinned: boolean) => {
      pinSessionMutation.mutate({ sessionId, isPinned })
    },
    [pinSessionMutation]
  )

  // Handle share session
  const handleShareSession = useCallback(
    (sessionId: string) => {
      if (!canShareSessions) {
        toast.error('当前模式不支持分享会话')
        return
      }

      createShareMutation.mutate(sessionId)
    },
    [canShareSessions, createShareMutation]
  )

  // 缺少必要参数
  if (!agentUUID) {
    return <ErrorState message={mode === 'public' ? '缺少分享码参数' : '缺少 Agent ID 参数'} />
  }

  // 加载中：骨架贴合对话布局（顶部 Agent 信息 + 几条消息 + 底部输入）
  if (isLoadingAgent) {
    return (
      <div className="flex min-h-screen flex-col bg-background">
        <div className="flex items-center gap-3 border-b px-4 py-3">
          <Skeleton className="size-9 rounded-full" />
          <Skeleton className="h-4 w-32" />
        </div>
        <div className="mx-auto flex w-full max-w-3xl flex-1 flex-col gap-6 px-4 py-8">
          <div className="flex items-start gap-3">
            <Skeleton className="size-8 shrink-0 rounded-full" />
            <div className="flex-1 space-y-2">
              <Skeleton className="h-4 w-3/4" />
              <Skeleton className="h-4 w-1/2" />
            </div>
          </div>
          <div className="flex items-start justify-end gap-3">
            <Skeleton className="h-12 w-2/3 rounded-2xl" />
          </div>
          <div className="flex items-start gap-3">
            <Skeleton className="size-8 shrink-0 rounded-full" />
            <div className="flex-1 space-y-2">
              <Skeleton className="h-4 w-5/6" />
              <Skeleton className="h-4 w-2/3" />
            </div>
          </div>
        </div>
        <div className="mx-auto w-full max-w-3xl px-4 pb-6">
          <Skeleton className="h-14 w-full rounded-2xl" />
        </div>
      </div>
    )
  }

  // 加载错误
  if (agentError) {
    const errorMessage =
      mode === 'public' ? '该 Agent 不存在或未开放公开访问' : 'Agent 不存在或无权访问'

    return <ErrorState message={errorMessage} onRetry={() => refetch()} />
  }

  // 公开模式口令门：需要口令且未放行、且本地未暂存口令时，先拦截
  if (
    mode === 'public' &&
    publicAgentData?.requiresPassword &&
    !publicAgentData?.unlocked &&
    !unlockPassword
  ) {
    return (
      <PublicSharePasswordGate
        shareCode={agentUUID}
        agentName={publicAgentData.name}
        agentAvatar={publicAgentData.avatar}
        onUnlocked={handleUnlocked}
      />
    )
  }

  // Agent 信息
  const agentInfo = {
    name: (agentData as any)?.name || 'AI 助手',
    avatar: (agentData as any)?.avatar,
    description: (agentData as any)?.description,
  }

  return (
    <div className={cn('bg-background overflow-hidden', embedded ? 'h-full' : 'h-[100dvh]')}>
      <ChatSidebarProvider>
        <div
          className="flex h-full w-full bg-muted/50 text-foreground"
          style={{ '--sidebar-width': sidebarWidth ?? '18rem' } as React.CSSProperties}
        >
          {/* Sidebar */}
          <ChatSidebarComponent className="border-r" collapsible="icon">
            <ChatSidebar
              agentName={agentInfo.name}
              agentAvatar={agentInfo.avatar}
              conversationSidebarTitle={conversationSidebarTitle}
              conversationItems={conversationItems}
              selectedSessionId={currentSessionId}
              handleActiveChange={handleActiveChange}
              handleStartNewChat={handleStartNewChat}
              handleDeleteSession={mode === 'internal' ? handleDeleteSession : undefined}
              handleRenameSession={mode === 'internal' ? handleRenameSession : undefined}
              handleShareSession={canShareSessions ? handleShareSession : undefined}
              handlePinSession={mode === 'internal' ? handlePinSession : undefined}
              isLoadingSessions={isLoadingSessions}
              mode={mode}
              hasNextPage={hasNextPage}
              isFetchingNextPage={isFetchingNextPage}
              onLoadMore={fetchNextPage}
            />
          </ChatSidebarComponent>

          {/* Main content：内部模式复用对话中心的 ChatContent(富输入/模型切换/分享/内部滚动/设计精髓)，
              按单 agent 收窄；公开模式仍用匿名专用的 StandaloneChatContent(走 public API，不需登录) */}
          <ChatSidebarInset className="flex flex-col h-full overflow-hidden">
            {mode === 'public' ? (
              <StandaloneChatContent
                agentUUID={agentUUID}
                mode={mode}
                shareCode={agentUUID}
                password={unlockPassword || undefined}
                initialSessionId={currentSessionId}
                onSessionCreated={handleSessionCreated}
                onFirstReplyComplete={handleFirstReplyComplete}
              />
            ) : (
              // 不要按 sessionId 设 key：新对话发首条消息创建会话时 currentSessionId 由 null→新id，
              // 若 key 变会重挂 ChatContent，导致正在流式的输入框被丢弃、停止按钮消失(流变孤儿)。
              // ChatContent 内部已自行同步 sessionId 变化(prevSessionIdProp effect)，无需 key。
              <ChatContent
                agentUUID={agentUUID}
                sessionId={currentSessionId}
                isNew={!currentSessionId}
                onSessionCreated={handleSessionCreated}
                welcomeTitle={welcomeTitle}
                hideWelcomeHeader={hideWelcomeHeader}
                placeholderOverride={placeholderOverride}
                creationTypeSelector={creationTypeSelector}
                onCreationTypeToForm={onCreationTypeToForm}
              />
            )}
          </ChatSidebarInset>
        </div>
      </ChatSidebarProvider>

      {/* Delete Confirmation Dialog */}
      <Dialog
        open={deleteConfirmDialog.open}
        onOpenChange={(open) =>
          setDeleteConfirmDialog({ open, sessionId: null, sessionTitle: null })
        }
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>确认删除会话</DialogTitle>
            <DialogDescription>
              您确定要删除会话 "{deleteConfirmDialog.sessionTitle}" 吗？此操作无法撤销。
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button
              variant="outline"
              onClick={() =>
                setDeleteConfirmDialog({ open: false, sessionId: null, sessionTitle: null })
              }
            >
              取消
            </Button>
            <Button
              variant="destructive"
              onClick={confirmDeleteSession}
              disabled={deleteSessionMutation.isPending}
            >
              {deleteSessionMutation.isPending ? '删除中...' : '删除'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}

// 导出两个预配置的页面组件
export function InternalChatPage() {
  return <StandaloneChatPage mode="internal" />
}

export function PublicChatPageNew() {
  return <StandaloneChatPage mode="public" />
}
