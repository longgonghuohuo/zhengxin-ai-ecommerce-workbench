import { AttachmentInteraction } from './attachment-interaction';
import MessageContent from "./chat-message-content";
import { UIAgentMessage } from "./chat-message-list";
import type { MessageStep } from "../types";
import { Artifact } from "../types/artifacts";
import { memo, useState } from "react";
import { ChatThoughtChain } from "./chat-thought-chain";
import ReasoningChain from "./reasoning-chain";
import { ThoughtTimeline } from "./thought-timeline";
import { Copy, User, Bot, X, RotateCcw, Sparkle, FileText } from "lucide-react";
import useArtifactStore from "../store/use-artifact-store";
import { deriveFileMeta, isPastedTextFile, PastedTextCard } from "./file-preview-panel";
import { toast } from "sonner";
import { cn } from '@/lib/utils'
import { copyText } from "@/lib/clipboard";
import { Button } from "@/components/ui/button";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import {
  Dialog,
  DialogContent,
} from "@/components/ui/dialog";
import { renderMessageActions } from "../utils/message-action-registry";

export const ChatMessage = memo(
  ({
    message,
    sessionId,
    setArtifactsVisible,
    setCurrentArtifact,
    messageStartTime,
    showAvatar = false,
    onRegenerate,
    onRegenerateImage,
    onQuoteImage,
    hasActiveStream = false,
    allowPluginActions = true,
  }: {
    message: UIAgentMessage;
    sessionId: string;
    setArtifactsVisible: (visible: boolean) => void;
    setCurrentArtifact: (artifact: Artifact) => void;
    messageStartTime?: number;
    showAvatar?: boolean;
    /** 重新生成：仅最后一条 AI 消息传入，点击后重发上一条用户消息 */
    onRegenerate?: () => void;
    /** 生图工具「重新生成」：以图卡的 prompt 重新发一条消息(时间线内每张图卡各自可用) */
    onRegenerateImage?: (prompt: string) => void;
    /** 生图图卡「引用」：把该图 URL 带进输入框上方作引用图，下一条消息据此改图 */
    onQuoteImage?: (url: string, label?: string) => void;
    /** 会话中是否有消息正在流式生成：流式期间其他消息不显示静态收尾 sparkle */
    hasActiveStream?: boolean;
    /** 私有会话可加载插件消息操作，公开分享页保持关闭 */
    allowPluginActions?: boolean;
  }) => {
    const [previewImage, setPreviewImage] = useState<string | null>(null);
    // 文件附件点击 → 右侧面板即开即览(类 Claude)
    const openFilePreview = useArtifactStore((s) => s.openFilePreview);

    const handleCopyMessage = async (content: string) => {
      if (await copyText(content)) {
        toast.success("已复制到剪贴板");
      } else {
        toast.error("复制失败，请手动复制");
      }
    };

    // 格式化完整时间
    const formatFullTime = (dateStr: string) => {
      const date = new Date(dateStr);
      return date.toLocaleString("zh-CN", {
        year: "numeric",
        month: "2-digit",
        day: "2-digit",
        hour: "2-digit",
        minute: "2-digit",
      });
    };

    // 提取图片内容
    const imageItems = message.multi_content?.filter(
      (item) => item.type === "image_url"
    ) || [];

    // 提取非图片内容
    const otherItems = message.multi_content?.filter(
      (item) => item.type !== "image_url"
    ) || [];

    // 执行时间线：当消息带有有序 steps（推理/工具按发生顺序），用 ThoughtTimeline 统一穿插渲染，
    // 取代分开的「推理链 ReasoningChain + 工具链 ChatThoughtChain」。没有 steps 的旧消息回退到原渲染。
    const rawSteps = message.steps;

    // 「工具后答复被当成 reasoning」兜底(配合后端修正，覆盖 live/旧数据)：
    // content 空白 + 末步是 reasoning + 其前有动作步(工具/造物) + 已结束 → 把末尾 reasoning 当作答复正文，
    // 从时间线移除，避免出现第二个「已思考」、并让答复正常按 markdown 渲染。
    let displaySteps = rawSteps;
    let promotedContent: string | null = null;
    if (
      !message.isUser &&
      !message.isStreaming &&
      Array.isArray(rawSteps) &&
      rawSteps.length >= 2
    ) {
      const last = rawSteps[rawSteps.length - 1];
      const blank =
        !message.content ||
        message.content.trim() === "" ||
        message.content === "正在思考中...";
      const hadAction = rawSteps
        .slice(0, -1)
        .some((s) => s.type === "tool" || s.type === "artifact");
      if (
        blank &&
        last.type === "reasoning" &&
        (last.text?.trim()?.length ?? 0) > 0 &&
        hadAction
      ) {
        promotedContent = last.text;
        displaySteps = rawSteps.slice(0, -1);
      }
    }

    const steps = displaySteps;
    const hasSteps = !message.isUser && Array.isArray(steps) && steps.length > 0;
    // steps 含 text 步：正文已由 ThoughtTimeline 按发生顺序穿插渲染，下方不再重复渲染 content
    const hasTextStep =
      hasSteps && (steps as MessageStep[]).some((s) => s.type === "text");

    const effectiveContent = promotedContent ?? message.content;
    // 空气泡收口：content 为空或纯空白(" "/空字符串)的 assistant 消息，不渲染那条空文本气泡。
    const isBlankContent = !effectiveContent || effectiveContent.trim() === "";
    // 是否有文字内容
    const hasTextContent = !isBlankContent && effectiveContent !== "正在思考中...";
    // 「✳ 思考中」占位是否可见(内容还全空时)：可见期间底部不再重复渲染跳动 sparkle
    const showThinkingPlaceholder = !!(
      message.isLoading &&
      !hasSteps &&
      (isBlankContent || message.content === "正在思考中...")
    );
    // 渲染答复用的消息(把提升后的正文塞回 content；清掉原来的空白 multi_content,
    // 否则 MessageContent 会优先渲染那条 " " 而不是提升后的正文)
    const contentMessage = promotedContent
      ? { ...message, content: promotedContent, multi_content: [] }
      : message;
    // 旧数据回退：没有 steps 时流式/工具链走 ChatThoughtChain
    const showLegacyToolChain =
      !hasSteps &&
      !message.isUser &&
      (message.isStreaming ||
        !!(
          message.extra &&
          (message.extra.tools ||
            message.extra.toolCalls ||
            message.extra.currentToolCall)
        ));
    // 文字内容块是否真的有东西可渲染：steps 含 text 步时正文已在时间线内穿插，
    // 这个包裹块会渲染成空 div，白占一截 flex gap(消息尾部出现大空行)——直接不渲染。
    const showContentBlock =
      showThinkingPlaceholder ||
      showLegacyToolChain ||
      (!isBlankContent && !hasTextStep);

    return (
      <>
        <div
          data-annotation-message-id={!message.isUser ? message.messageID : undefined}
          className={cn(
            "flex w-full group/message",
            message.isUser ? "justify-end" : "justify-start"
          )}
        >
          <div
            className={cn(
              "flex gap-2 items-start",
              message.isUser ? "flex-row-reverse max-w-[85%]" : "flex-row w-full"
            )}
          >
            {/* Avatar */}
            {showAvatar && (
              <Avatar className="flex-shrink-0 w-8 h-8 mt-0.5">
                <AvatarFallback
                  className={cn(
                    "text-xs",
                    message.isUser
                      ? "bg-primary text-primary-foreground"
                      : "bg-secondary text-secondary-foreground"
                  )}
                >
                  {message.isUser ? (
                    <User className="w-4 h-4" />
                  ) : (
                    <Bot className="w-4 h-4" />
                  )}
                </AvatarFallback>
              </Avatar>
            )}

            {/* Message Content Container */}
            <div className={cn(
              "flex flex-col gap-2 min-w-0",
              message.isUser ? "items-end max-w-[600px]" : "items-start w-full"
            )}>
              {/* 多 agent：历史还原，当前作答 agent 标签（与 SSE 实时一致） */}
              {!message.isUser && message.agentName && (
                <span className="inline-flex w-fit items-center gap-1 rounded-md bg-primary/10 px-2 py-0.5 text-xs font-medium text-primary">
                  <Bot className="h-3 w-3" />
                  {message.agentName}
                </span>
              )}

              {/* AI 回复常驻整条复制入口：放在时间线和普通 Markdown 之前，始终位于回复右上角。 */}
              {!message.isUser && !message.isStreaming && hasTextContent && (
                <div className="flex w-full justify-end">
                  <Tooltip>
                    <TooltipTrigger asChild>
                      <Button
                        variant="ghost"
                        size="sm"
                        className="h-7 gap-1 px-2 text-xs text-muted-foreground hover:bg-muted hover:text-foreground"
                        onClick={() => void handleCopyMessage(effectiveContent)}
                        aria-label="复制整条回复"
                      >
                        <Copy className="h-3.5 w-3.5" />
                        复制
                      </Button>
                    </TooltipTrigger>
                    <TooltipContent side="bottom" className="text-xs">
                      复制整条回复
                    </TooltipContent>
                  </Tooltip>
                </div>
              )}

              {/* 执行时间线（类 Claude）：有 steps 时统一穿插渲染推理 + 工具，置于答复文本之前 */}
              {hasSteps && (
                <ThoughtTimeline
                  steps={steps!}
                  isStreaming={message.isStreaming}
                  contentStarted={hasTextContent}
                  onRegenerate={onRegenerateImage}
                  onQuote={onQuoteImage}
                  toolProgress={message.extra?.currentToolCall}
                />
              )}

              {/* DeepSeek Reasoning Chain - Show before main message for assistant
                  （仅在没有 steps 时回退渲染；有 steps 时推理已并入时间线） */}
              {!hasSteps && !message.isUser && message.extra?.reasoningContent && (
                <ReasoningChain
                  reasoningContent={message.extra.reasoningContent}
                />
              )}

              {/* 图片气泡 - 方形缩略图 */}
              {imageItems.length > 0 && (
                <div className={cn(
                  "flex flex-wrap gap-2",
                  message.isUser ? "justify-end" : "justify-start"
                )}>
                  {imageItems.map((item, index) => {
                    const imageUrl = item.image_url?.url || item.image_url?.URL;
                    return (
                      <AttachmentInteraction key={index} attachment={{ url: imageUrl || '', name: item.name || '图片', type: 'image/png' }}>
                      <div
                        className="w-32 h-32 rounded-lg overflow-hidden cursor-pointer hover:opacity-90 transition-opacity border border-border shadow-sm"
                        onClick={() => setPreviewImage(imageUrl || null)}
                      >
                        <img
                          src={imageUrl}
                          alt={item.name || "图片"}
                          className="w-full h-full object-cover"
                        />
                      </div>
                      </AttachmentInteraction>
                    );
                  })}
                </div>
              )}

              {/* 文字内容：AI 无气泡纯文本(Claude 风格)，用户保留浅灰气泡；
                  没有实际可渲染内容(如正文已并入时间线)时整块不渲染，避免空 div 撑出空行 */}
              {showContentBlock && (
                <div
                  className={cn(
                    "relative min-w-0",
                    message.isUser
                      ? "rounded-2xl px-4 py-2.5 bg-muted text-foreground overflow-hidden"
                      : "w-full text-foreground leading-relaxed",
                    message.isToolLoadingPlaceholder && "animate-pulse"
                  )}
                >
                  {/* Loading State：内容还空着(占位)时显示类 Claude 的「✳ 思考中」——
                      品牌星标跳动 + 灰字，正文一到就切换为流式内容 */}
                  {showThinkingPlaceholder ? (
                    <div className="flex items-center gap-2 py-1" aria-label="生成中">
                      <Sparkle className="h-4 w-4 animate-claude-spark text-primary fill-primary/15" />
                      <span className="text-sm text-muted-foreground/70">思考中</span>
                    </div>
                  ) : (
                    <>
                      {/* Thought Chain for Assistant Messages
                          （仅在没有 steps 时回退；有 steps 时工具已并入上方时间线） */}
                      {!hasSteps &&
                        !message.isUser &&
                        (message.isStreaming ||
                          (message.extra &&
                            (message.extra.tools ||
                              message.extra.toolCalls ||
                              message.extra.currentToolCall))) && (
                          <ChatThoughtChain
                            message={message}
                            startTime={messageStartTime}
                          />
                        )}
                      {/* Message Content：空白内容不渲染空文本气泡(收口)；
                          steps 含 text 步时正文已在时间线内按序穿插，这里不再重复 */}
                      {!isBlankContent && !hasTextStep && (
                        <MessageContent
                          message={contentMessage}
                          sessionId={sessionId}
                          setArtifactsVisible={setArtifactsVisible}
                          setCurrentArtifact={setCurrentArtifact}
                        />
                      )}
                    </>
                  )}
                </div>
              )}

              {/* 其他附件（音频、文件等） */}
              {otherItems.length > 0 && (
                <div className="flex flex-col gap-2">
                  {otherItems.map((item, index) => {
                    const media = item[item.type] as { url?: string; URL?: string } | undefined;
                    const url = media?.url || media?.URL || '';
                    const name = deriveFileMeta(url, item.name).name;
                    const wrap = (child: React.ReactNode) => <AttachmentInteraction key={index} attachment={{ url, name, type: item.type === 'audio_url' ? 'audio/mpeg' : item.type === 'video_url' ? 'video/mp4' : 'application/octet-stream' }}>{child}</AttachmentInteraction>;
                    switch (item.type) {
                      case "video_url":
                        return wrap(<video src={url} controls className="w-64 rounded-lg" />);
                      case "audio_url":
                        return wrap(
                          <audio
                            key={index}
                            src={item.audio_url?.url || item.audio_url?.URL}
                            controls
                            className="w-64 h-10"
                          />
                        );
                      case "file_url": {
                        const fileUrl = item.file_url?.url || item.file_url?.URL || "";
                        // 存量附件分片可能没有 name：从 URL 兜底解析(解码中文+去时间戳前缀)
                        const meta = deriveFileMeta(fileUrl, item.name);
                        const fileName = meta.name;
                        const ext = meta.ext.toUpperCase();
                        // 粘贴文本附件：走 Claude 式 PASTED 预览卡，不按普通文件展示
                        if (isPastedTextFile(fileName)) {
                          return wrap(<PastedTextCard url={fileUrl} name={fileName} />);
                        }
                        return wrap(
                          // 文件卡片(类 Claude)：点击在右侧面板即开即览(PDF/图片/文本)，不再只是下载链接
                          <button
                            key={index}
                            type="button"
                            onClick={() => openFilePreview({ url: fileUrl, name: fileName })}
                            className="flex w-fit max-w-full items-center gap-3 rounded-xl border bg-background px-3.5 py-2.5 text-left shadow-sm transition-colors hover:bg-muted/50"
                          >
                            <div className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-primary/10">
                              <FileText className="size-4.5 text-primary" />
                            </div>
                            <div className="min-w-0">
                              <div className="truncate text-sm font-medium text-foreground">{fileName}</div>
                              <div className="text-xs text-muted-foreground">
                                {ext ? `${ext} · ` : ""}点击预览
                              </div>
                            </div>
                          </button>
                        );
                      }
                      default:
                        return null;
                    }
                  })}
                </div>
              )}

              {/* 操作行：通用动作保持 Claude 式 hover；需要被发现的插件动作可标记为常驻。 */}
              {!message.isStreaming &&
                (hasTextContent ||
                  message.isUser ||
                  (!message.isUser && allowPluginActions && !!message.messageID)) && (
                <div
                  className={cn(
                    "flex items-center gap-0.5 transition-opacity h-7 [&:has([data-persistent-message-action])]:opacity-100",
                    // AI 最后一条常驻显示，其余 hover 显现
                    onRegenerate
                      ? "opacity-100"
                      : "opacity-0 group-hover/message:opacity-100",
                    message.isUser ? "flex-row-reverse" : "flex-row"
                  )}
                >
                  {message.isUser && (
                    <Tooltip>
                      <TooltipTrigger asChild>
                        <Button
                          variant="ghost"
                          size="icon"
                          className="h-7 w-7 rounded-lg text-muted-foreground hover:text-foreground hover:bg-muted"
                          onClick={() => void handleCopyMessage(effectiveContent)}
                          aria-label="复制消息"
                        >
                          <Copy className="h-3.5 w-3.5" />
                        </Button>
                      </TooltipTrigger>
                      <TooltipContent side="bottom" className="text-xs">
                        复制
                      </TooltipContent>
                    </Tooltip>
                  )}

                  {!message.isUser && onRegenerate && (
                    <Tooltip>
                      <TooltipTrigger asChild>
                        <Button
                          variant="ghost"
                          size="icon"
                          className="h-7 w-7 rounded-lg text-muted-foreground hover:text-foreground hover:bg-muted"
                          onClick={onRegenerate}
                        >
                          <RotateCcw className="h-3.5 w-3.5" />
                        </Button>
                      </TooltipTrigger>
                      <TooltipContent side="bottom" className="text-xs">
                        重新生成
                      </TooltipContent>
                    </Tooltip>
                  )}

                  {!message.isUser &&
                    allowPluginActions &&
                    renderMessageActions({ sessionId, message })}

                  <Tooltip>
                    <TooltipTrigger asChild>
                      <span className="ml-1 select-none text-[11px] text-muted-foreground/70 cursor-default">
                        {formatFullTime(message.CreatedAt)}
                      </span>
                    </TooltipTrigger>
                    <TooltipContent side="bottom" className="text-xs">
                      发送时间
                    </TooltipContent>
                  </Tooltip>
                </div>
              )}

              {/* 末条 AI 消息收尾：品牌 sparkle icon（类 Claude）。
                  流式期间(含纯思考阶段)在消息收尾处持续跳动——即「思考结尾」的位置；
                  生成结束停跳、静态收尾在最新一条上。别的消息在流式时不显示静态标。 */}
              {!message.isUser &&
                ((message.isStreaming && !showThinkingPlaceholder) ||
                  (!message.isStreaming && !hasActiveStream && onRegenerate && hasTextContent)) && (
                  <div className="mt-1.5 flex items-center" aria-hidden>
                    <Sparkle
                      className={cn(
                        "h-5 w-5 text-primary fill-primary/15 drop-shadow-sm",
                        message.isStreaming && "animate-claude-spark"
                      )}
                    />
                  </div>
                )}
            </div>
          </div>
        </div>

        {/* 图片预览 Dialog */}
        <Dialog open={!!previewImage} onOpenChange={() => setPreviewImage(null)}>
          <DialogContent className="max-w-4xl p-0 bg-transparent border-none">
            <Button
              variant="ghost"
              size="icon"
              className="absolute top-2 right-2 z-50 bg-black/50 hover:bg-black/70 text-white rounded-full"
              onClick={() => setPreviewImage(null)}
            >
              <X className="h-4 w-4" />
            </Button>
            {previewImage && (
              <img
                src={previewImage}
                alt="预览"
                className="w-full h-auto max-h-[80vh] object-contain rounded-lg"
              />
            )}
          </DialogContent>
        </Dialog>
      </>
    );
  },
  (prevProps, nextProps) => {
    // Only re-render when content changes or streaming/tool status changes
    return (
      prevProps.message.content === nextProps.message.content &&
      prevProps.message.agentName === nextProps.message.agentName &&
      prevProps.message.isStreaming === nextProps.message.isStreaming &&
      JSON.stringify(prevProps.message.extra) ===
        JSON.stringify(nextProps.message.extra) &&
      JSON.stringify(prevProps.message.steps) ===
        JSON.stringify(nextProps.message.steps) &&
      JSON.stringify(prevProps.message.multi_content) ===
        JSON.stringify(nextProps.message.multi_content) &&
      prevProps.showAvatar === nextProps.showAvatar &&
      prevProps.hasActiveStream === nextProps.hasActiveStream &&
      prevProps.allowPluginActions === nextProps.allowPluginActions &&
      // 仅关心「是否可重新生成」是否变化（避免内联函数 identity 抖动导致频繁重渲染）
      !!prevProps.onRegenerate === !!nextProps.onRegenerate
    );
  }
);

ChatMessage.displayName = "ChatMessage";
