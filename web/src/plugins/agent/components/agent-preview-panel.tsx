/**
 * Agent 调试与预览面板
 *
 * 深度复用对话中心同款对话栈（StandaloneChatContent → ChatMessageList + ShadcnChatInput）：
 * 富消息渲染（思维链/工具时间线/Artifacts 卡片/Markdown）、附件、思考档位、@专家、会话级技能等
 * 全部与正式对话一致；仅以 isDebug 建 is_debug 会话（不入会话列表/不入用户记忆）。
 */
import { useState } from 'react'
import { Bot, RotateCcw } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { StandaloneChatContent } from './standalone-chat-content'

interface AgentPreviewPanelProps {
  agentUUID?: string
  agentName?: string
  isCreateMode?: boolean
}

export function AgentPreviewPanel({
  agentUUID,
  isCreateMode = false,
}: AgentPreviewPanelProps) {
  // 重置对话：key 递增强制重挂载 StandaloneChatContent，回到新会话欢迎态
  const [resetKey, setResetKey] = useState(0)
  const [hasSession, setHasSession] = useState(false)

  const isDisabled = isCreateMode || !agentUUID

  return (
    <div className="flex h-full min-h-0 flex-col border-l border-foreground/10 bg-background">
      {/* 头部 */}
      <div className="flex shrink-0 items-center justify-between border-b border-border/50 px-4 py-3">
        <h3 className="font-semibold">调试与预览</h3>
        <Button
          variant="ghost"
          size="icon"
          className="h-8 w-8 text-muted-foreground hover:text-foreground"
          onClick={() => {
            setHasSession(false)
            setResetKey((k) => k + 1)
          }}
          disabled={isDisabled || !hasSession}
          title="重置会话"
        >
          <RotateCcw className="h-4 w-4" />
        </Button>
      </div>

      {/* 对话区：对话中心同款体验 */}
      {isDisabled ? (
        <div className="flex flex-1 flex-col items-center justify-center text-center">
          <div className="mb-4 flex size-12 items-center justify-center rounded-full border border-border/70 bg-background shadow-xs">
            <Bot className="h-5 w-5 text-muted-foreground" />
          </div>
          <p className="text-sm text-muted-foreground">
            {isCreateMode ? '请先创建 Agent 后再进行调试' : '请先保存 Agent 后再进行调试'}
          </p>
        </div>
      ) : (
        <div className="flex min-h-0 flex-1 flex-col">
          <StandaloneChatContent
            key={resetKey}
            agentUUID={agentUUID}
            mode="internal"
            isDebug
            initialSessionId={null}
            onSessionCreated={() => setHasSession(true)}
          />
        </div>
      )}
    </div>
  )
}
