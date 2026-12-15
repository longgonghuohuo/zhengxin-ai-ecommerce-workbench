/**
 * PublicChatContent - 公开对话内容组件
 * 用于匿名用户通过分享链接与 Agent 对话
 */
import { PublicChatInput } from './public-chat-input'
import { ChatMessageList } from './chat-message-list'
import { ChatHeader } from './chat-header'
import { PublicSharePasswordGate } from './public-share-password-gate'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { getPublicAgentInfo, getPublicMessages, createPublicSession } from '../api/public-chat'
import useArtifactStore from '../store/use-artifact-store'
import { useEffect, useCallback, useState, useRef, useMemo } from 'react'
import { toast } from 'sonner'
import { Loader2, MessageSquarePlus, AlertCircle } from 'lucide-react'
import { Button } from '@/components/ui/button'

interface PublicChatContentProps {
  shareCode: string
  sessionId: string | null
  onSessionCreated?: (sessionId: string) => void
}

interface ChatHeaderAgentInfo {
  ID: number
  name: string
  avatar?: string | null
  uuid: string
  title?: string
}

export function PublicChatContent({
  shareCode,
  sessionId,
  onSessionCreated,
}: PublicChatContentProps) {
  const { setCurrentSession } = useArtifactStore()
  const queryClient = useQueryClient()
  const [internalSessionId, setInternalSessionId] = useState<string | null>(sessionId)
  // 口令门：通过校验后暂存口令（state + sessionStorage，按分享码隔离）
  const sharePwKey = `agent_share_pw_${shareCode}`
  const [unlockPassword, setUnlockPassword] = useState<string>(
    () => sessionStorage.getItem(sharePwKey) || ''
  )
  const isScrollingRef = useRef<boolean>(false)
  const [isCreatingSession, setIsCreatingSession] = useState(false)
  const [isStreamingActive, setIsStreamingActive] = useState(false)

  // Initialize the current session
  useEffect(() => {
    if (internalSessionId) {
      setCurrentSession(internalSessionId)
    }
  }, [internalSessionId, setCurrentSession])

  // Utility function to scroll chat to bottom
  const scrollChatToBottom = useCallback(() => {
    if (isScrollingRef.current) return
    isScrollingRef.current = true

    requestAnimationFrame(() => {
      const scrollArea = document.querySelector('.chat-message-list-scroll-area')
      if (scrollArea) {
        const { scrollTop, scrollHeight, clientHeight } = scrollArea as HTMLElement
        const isNearBottom = scrollHeight - scrollTop - clientHeight < 150

        if (isNearBottom) {
          scrollArea.scrollTop = scrollArea.scrollHeight
        }
      }

      setTimeout(() => {
        isScrollingRef.current = false
      }, 50)
    })
  }, [])

  // 当 props 中的 sessionId 变化时更新内部状态
  useEffect(() => {
    if (sessionId) {
      setInternalSessionId(sessionId)
      const timer = setTimeout(scrollChatToBottom, 300)
      return () => clearTimeout(timer)
    }
    return undefined
  }, [sessionId, scrollChatToBottom])

  // Add effect to scroll to bottom when messages are loaded
  useEffect(() => {
    if (internalSessionId) {
      const scrollTimer = setTimeout(scrollChatToBottom, 500)
      return () => clearTimeout(scrollTimer)
    }
    return undefined
  }, [internalSessionId, scrollChatToBottom])

  // 处理会话创建成功的回调函数
  const handleSessionCreated = useCallback(
    (newSessionId: string) => {
      if (!newSessionId || typeof newSessionId !== 'string' || newSessionId.trim() === '') {
        console.error('Invalid session ID received:', newSessionId)
        toast.error('Invalid session ID received')
        return
      }

      setInternalSessionId(newSessionId)
      setCurrentSession(newSessionId)

      if (onSessionCreated) {
        onSessionCreated(newSessionId)
      }

      // 刷新会话数据
      queryClient.invalidateQueries({ queryKey: ['publicSessions', shareCode] })
    },
    [onSessionCreated, queryClient, setCurrentSession, shareCode]
  )

  // 获取公开 Agent 信息
  const {
    data: agentData,
    isLoading: isLoadingAgent,
    error: agentError,
  } = useQuery({
    queryKey: ['publicAgentInfo', shareCode],
    queryFn: () => getPublicAgentInfo(shareCode),
    enabled: !!shareCode,
    staleTime: 1000 * 60 * 5, // 5 minutes
    retry: 1,
  })

  // 获取会话消息历史
  useQuery({
    queryKey: ['publicChatMessages', internalSessionId],
    queryFn: async () => {
      if (!internalSessionId) return []
      return getPublicMessages(internalSessionId)
    },
    enabled: !!internalSessionId && !isStreamingActive,
    staleTime: 0, // Always refetch
  })

  // 创建新会话
  const handleCreateSession = useCallback(async () => {
    if (!shareCode || isCreatingSession) return

    setIsCreatingSession(true)
    try {
      const result = await createPublicSession(shareCode, unlockPassword || undefined)
      if (result.sessionId) {
        handleSessionCreated(result.sessionId)
        toast.success('会话创建成功')
      }
    } catch (error: unknown) {
      console.error('Failed to create session:', error)
      toast.error(error instanceof Error ? error.message : '创建会话失败')
    } finally {
      setIsCreatingSession(false)
    }
  }, [shareCode, unlockPassword, isCreatingSession, handleSessionCreated])

  // 获取要显示的 agent 信息
  const agentDisplayInfo = useMemo<ChatHeaderAgentInfo>(() => {
    if (agentData) {
      return {
        ID: 0,
        name: agentData.name || 'Agent',
        avatar: agentData.avatar,
        uuid: agentData.uuid,
      }
    }
    return {
      ID: 0,
      name: 'Agent',
      avatar: null,
      uuid: shareCode,
    }
  }, [agentData, shareCode])

  // 加载状态
  if (isLoadingAgent) {
    return (
      <div className="flex flex-col h-full items-center justify-center bg-muted/10">
        <div className="flex flex-col items-center gap-2">
          <Loader2 className="h-8 w-8 animate-spin text-primary" />
          <p className="text-muted-foreground">加载中...</p>
        </div>
      </div>
    )
  }

  // 错误状态
  if (agentError) {
    return (
      <div className="flex flex-col h-full items-center justify-center bg-muted/10">
        <div className="flex flex-col items-center gap-4 text-center px-4">
          <AlertCircle className="h-12 w-12 text-destructive" />
          <div>
            <h3 className="text-lg font-semibold text-destructive">访问失败</h3>
            <p className="text-muted-foreground mt-1">该 Agent 不存在或未开放公开访问</p>
          </div>
          <Button variant="outline" onClick={() => window.location.reload()}>
            重新加载
          </Button>
        </div>
      </div>
    )
  }

  // 口令门：需要口令且未放行、本地未暂存口令时先拦截
  if (agentData?.requiresPassword && !agentData?.unlocked && !unlockPassword) {
    return (
      <PublicSharePasswordGate
        shareCode={shareCode}
        agentName={agentData?.name}
        agentAvatar={agentData?.avatar}
        onUnlocked={(password) => {
          setUnlockPassword(password)
          sessionStorage.setItem(sharePwKey, password)
        }}
      />
    )
  }

  // 没有会话时显示创建会话界面
  if (!internalSessionId) {
    return (
      <div className="flex flex-col h-full">
        <ChatHeader agent={agentDisplayInfo} />
        <div className="flex-1 flex flex-col items-center justify-center bg-muted/10">
          <div className="flex flex-col items-center gap-6 text-center px-4">
            {/* Agent Avatar */}
            <div className="w-20 h-20 rounded-full bg-primary/10 flex items-center justify-center">
              {agentData?.avatar ? (
                agentData.avatar.startsWith('http') ||
                agentData.avatar.startsWith('/') ||
                agentData.avatar.length > 10 ? (
                  <img
                    src={agentData.avatar}
                    alt={agentData.name}
                    className="w-full h-full rounded-full object-cover"
                  />
                ) : (
                  <span className="text-4xl">{agentData.avatar}</span>
                )
              ) : (
                <MessageSquarePlus className="h-10 w-10 text-primary" />
              )}
            </div>

            <div>
              <h2 className="text-xl font-semibold">{agentData?.name || 'Agent'}</h2>
              {agentData?.description && (
                <p className="text-muted-foreground mt-2 max-w-md">{agentData.description}</p>
              )}
            </div>

            <Button
              size="lg"
              onClick={handleCreateSession}
              disabled={isCreatingSession}
              className="gap-2"
            >
              {isCreatingSession ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : (
                <MessageSquarePlus className="h-4 w-4" />
              )}
              开始对话
            </Button>
          </div>
        </div>
      </div>
    )
  }

  // 有会话时显示聊天界面
  return (
    <div className="flex-1 flex flex-col bg-muted/10 relative">
      <ChatHeader agent={agentDisplayInfo}>
        <Button
          variant="ghost"
          size="sm"
          onClick={handleCreateSession}
          disabled={isCreatingSession}
          className="flex items-center gap-2"
        >
          {isCreatingSession ? (
            <Loader2 className="h-4 w-4 animate-spin" />
          ) : (
            <MessageSquarePlus className="size-5" />
          )}
          新建聊天
        </Button>
      </ChatHeader>

      <div className="flex-1 overflow-hidden">
        <div className="flex flex-col h-full w-full">
          <div className="flex-1 overflow-y-auto flex flex-row">
            <ChatMessageList
              sessionId={internalSessionId || ''}
              agent={agentDisplayInfo}
              showAvatar={false}
              queryKey={['publicChatMessages', internalSessionId]}
              allowDelete={false}
            />
          </div>
          <PublicChatInput
            sessionId={internalSessionId || ''}
            agent={agentDisplayInfo}
            shareCode={shareCode}
            password={unlockPassword || undefined}
            onSessionIdCreated={handleSessionCreated}
            onStreamingChange={setIsStreamingActive}
          />
        </div>
      </div>
    </div>
  )
}
