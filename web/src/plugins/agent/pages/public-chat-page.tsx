/**
 * PublicChatPage - 公开对话页面
 * 匿名用户通过分享链接访问 Agent 的入口页面
 * URL: /agent/share?code={agentUUID}
 *
 * 这是一个独立的全屏页面，不使用主应用的 Layout
 */
import { useState, useCallback } from "react";
import { useSearchParams } from "react-router-dom";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Button } from "@/components/ui/button";
import { PublicChatContent } from "../components/public-chat-content";
import { AlertCircle, Loader2 } from "lucide-react";
import { getPublicAgentInfo } from "../api/public-chat";

// Error state component
function ErrorState({ message }: { message: string }) {
  return (
    <div className="flex-1 flex items-center justify-center">
      <div className="text-center p-8 max-w-md">
        <AlertCircle size={48} className="mx-auto text-destructive mb-4" />
        <h2 className="text-xl font-semibold mb-2 text-destructive">
          访问失败
        </h2>
        <p className="text-muted-foreground mb-6">{message}</p>
        <Button variant="outline" onClick={() => window.location.reload()}>
          重新加载
        </Button>
      </div>
    </div>
  );
}

export function PublicChatPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const shareCode = searchParams.get("code");
  const sessionIdFromUrl = searchParams.get("sessionId");

  const [selectedSessionId, setSelectedSessionId] = useState<string | null>(
    sessionIdFromUrl
  );
  const queryClient = useQueryClient();

  // 获取公开 Agent 信息
  const {
    data: agentData,
    isLoading: isLoadingAgent,
    error: agentError,
  } = useQuery({
    queryKey: ["publicAgentInfo", shareCode],
    queryFn: () => getPublicAgentInfo(shareCode!),
    enabled: !!shareCode,
    staleTime: 1000 * 60 * 5,
    retry: 1,
  });

  // Handle session created callback from chat content
  const handleSessionCreated = useCallback(
    (newSessionId: string) => {
      setSelectedSessionId(newSessionId);
      setSearchParams({ code: shareCode!, sessionId: newSessionId });
      queryClient.invalidateQueries({ queryKey: ["publicSessions", shareCode] });
    },
    [shareCode, setSearchParams, queryClient]
  );

  // No share code provided
  if (!shareCode) {
    return (
      <div className="min-h-screen bg-background flex items-center justify-center">
        <ErrorState message="缺少分享码参数" />
      </div>
    );
  }

  // Loading agent info
  if (isLoadingAgent) {
    return (
      <div className="min-h-screen bg-background flex items-center justify-center">
        <div className="flex flex-col items-center gap-4">
          <Loader2 className="h-10 w-10 animate-spin text-primary" />
          <p className="text-muted-foreground">加载中...</p>
        </div>
      </div>
    );
  }

  // Agent error
  if (agentError) {
    return (
      <div className="min-h-screen bg-background flex items-center justify-center">
        <ErrorState message="该 Agent 不存在或未开放公开访问" />
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-background flex flex-col">
      {/* 简洁的顶部标题栏 */}
      <header className="border-b bg-background/95 backdrop-blur supports-[backdrop-filter]:bg-background/60">
        <div className="container flex h-14 max-w-screen-2xl items-center px-4">
          <div className="flex items-center gap-3">
            {agentData?.avatar && (
              <span className="text-2xl">{agentData.avatar}</span>
            )}
            <div>
              <h1 className="text-lg font-semibold">
                {agentData?.name || "AI 助手"}
              </h1>
              {agentData?.description && (
                <p className="text-xs text-muted-foreground line-clamp-1">
                  {agentData.description}
                </p>
              )}
            </div>
          </div>
        </div>
      </header>

      {/* 聊天内容区域 */}
      <main className="flex-1 flex flex-col overflow-hidden">
        <PublicChatContent
          shareCode={shareCode}
          sessionId={selectedSessionId}
          onSessionCreated={handleSessionCreated}
        />
      </main>
    </div>
  );
}
