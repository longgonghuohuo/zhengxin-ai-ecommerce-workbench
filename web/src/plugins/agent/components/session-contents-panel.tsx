import { useMemo } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Code2,
  Download,
  FileText,
  GitBranch,
  Globe,
  FileCode2,
  FileIcon,
  Music,
  Video,
  X,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import useArtifactStore, {
  STREAMING_ARTIFACT_KEY,
} from "../store/use-artifact-store";
import { fetchChatMessages } from "../utils/message-history-query";
import {
  artifactTypeLabel,
  downloadArtifactContent,
} from "../utils/artifacts";
import { extractSessionContent } from "../utils/session-content";
import type { AgentMessage } from "../types/message";

function artifactIcon(type?: string): typeof Code2 {
  const t = (type || "").toLowerCase();
  if (t === "text/html") return Globe;
  if (t === "application/vnd.react") return Code2;
  if (t === "application/vnd.mermaid") return GitBranch;
  if (t === "image/svg+xml") return FileCode2;
  if (t === "text/markdown") return FileText;
  return Code2;
}

// SessionContentsPanel 右侧「对话内容」目录：上半造物列表 + 下半上传文件网格(类 Claude)。
export function SessionContentsPanel({ sessionId }: { sessionId: string }) {
  const queryClient = useQueryClient();
  const openArtifact = useArtifactStore((s) => s.openArtifact);
  const setArtifactsVisible = useArtifactStore((s) => s.setArtifactsVisible);
  const openFilePreview = useArtifactStore((s) => s.openFilePreview);
  // 直接订阅本会话的造物 map：增减/新版本时自动重渲染
  const sessionArtifacts = useArtifactStore((s) =>
    s.currentSessionId ? s.artifactsBySession[s.currentSessionId] : undefined
  );

  // 造物：最新在前(store 内按 hydrate/created_at 升序，reverse 得最新优先)
  const artifacts = useMemo(
    () =>
      Object.values(sessionArtifacts || {})
        .filter((a) => a.id !== STREAMING_ARTIFACT_KEY && a.artifactId)
        .reverse(),
    [sessionArtifacts]
  );

  // 上传文件：复用会话消息历史缓存(与 ChatMessageList 同 key)
  const { data: messages } = useQuery({
    queryKey: ["chatMessages", sessionId],
    queryFn: () => fetchChatMessages(queryClient, sessionId),
    enabled: !!sessionId,
    staleTime: 30 * 1000,
  });
  const contentItems = useMemo(
    () => extractSessionContent(messages as AgentMessage[] | undefined),
    [messages]
  );

  const downloadAll = () => {
    artifacts.forEach((a, i) => {
      // 错开触发，规避浏览器对连续下载的拦截
      window.setTimeout(
        () =>
          downloadArtifactContent({
            title: a.title,
            content: a.content,
            type: a.type,
            language: a.language,
          }),
        i * 250
      );
    });
  };

  const isEmpty = artifacts.length === 0 && contentItems.length === 0;

  return (
    <div className="flex h-full flex-col bg-background">
      {/* Header */}
      <div className="flex items-center justify-between gap-2 border-b border-border px-4 py-2.5">
        <span className="text-sm font-medium">对话内容</span>
        <Button
          variant="ghost"
          size="icon"
          className="h-8 w-8"
          title="关闭"
          onClick={() => setArtifactsVisible(false)}
        >
          <X className="h-4 w-4" />
        </Button>
      </div>

      <div className="min-h-0 flex-1 overflow-y-auto px-4 py-4">
        {isEmpty && (
          <div className="flex h-full flex-col items-center justify-center gap-3 text-center text-muted-foreground">
            <FileCode2 className="h-10 w-10 text-muted-foreground/40" />
            <p className="text-sm">本对话暂无造物或上传文件</p>
          </div>
        )}

        {/* 造物 */}
        {artifacts.length > 0 && (
          <section className="mb-6">
            <div className="mb-2 flex items-center justify-between">
              <h3 className="text-sm font-semibold text-foreground">造物</h3>
              <button
                type="button"
                onClick={downloadAll}
                className="flex items-center gap-1 text-xs text-muted-foreground transition-colors hover:text-foreground"
              >
                <Download className="h-3.5 w-3.5" />
                全部下载
              </button>
            </div>
            <div className="space-y-2">
              {artifacts.map((a) => {
                const Icon = artifactIcon(a.type);
                return (
                  <button
                    key={a.artifactId}
                    type="button"
                    onClick={() => openArtifact(a.artifactId!)}
                    className="group flex w-full items-center gap-3 rounded-xl border bg-card px-2.5 py-2 text-left transition hover:border-primary/40 hover:bg-accent/50"
                  >
                    <div className="flex h-11 w-11 shrink-0 items-center justify-center rounded-lg bg-muted text-muted-foreground">
                      <Icon className="h-5 w-5" />
                    </div>
                    <div className="min-w-0 flex-1">
                      <div className="truncate text-sm font-medium">
                        {a.title || "造物"}
                      </div>
                      <div className="truncate text-xs text-muted-foreground">
                        {artifactTypeLabel(a.type, a.language)}
                        {a.version ? ` · v${a.version}` : ""}
                      </div>
                    </div>
                  </button>
                );
              })}
            </div>
          </section>
        )}

        {/* 内容(上传文件) */}
        {contentItems.length > 0 && (
          <section>
            <h3 className="mb-2 text-sm font-semibold text-foreground">内容</h3>
            <div className="grid grid-cols-2 gap-2">
              {contentItems.map((c, i) => (
                <button
                  key={`${c.url}-${i}`}
                  type="button"
                  title={c.name}
                  onClick={() => openFilePreview({ url: c.url, name: c.name })}
                  className={cn(
                    "group relative aspect-[4/3] overflow-hidden rounded-lg border bg-muted/40 transition hover:border-primary/40"
                  )}
                >
                  {c.kind === "image" ? (
                    <img
                      src={c.url}
                      alt={c.name}
                      loading="lazy"
                      className="h-full w-full object-cover"
                    />
                  ) : (
                    <div className="flex h-full flex-col items-center justify-center gap-1.5 p-2 text-muted-foreground">
                      {c.kind === "audio" ? (
                        <Music className="h-6 w-6" />
                      ) : c.kind === "video" ? (
                        <Video className="h-6 w-6" />
                      ) : (
                        <FileIcon className="h-6 w-6" />
                      )}
                      <span className="line-clamp-2 break-all text-center text-[11px] leading-tight">
                        {c.name}
                      </span>
                    </div>
                  )}
                </button>
              ))}
            </div>
          </section>
        )}
      </div>
    </div>
  );
}
