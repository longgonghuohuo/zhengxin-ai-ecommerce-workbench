import { ChatInput } from "./chat-input";
import { ShareChatDialog } from "./share-chat-dialog";
import { ChatMessageList, type UIAgentMessage } from "./chat-message-list";
import { extractQuestionFromUI } from "./chat-ui-view";
import { AgentQuestionPanel } from "./agent-question-panel";
import { ChatHeader } from "./chat-header";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import {
  getAgentById,
  type AgentResponse as Agent,
  getAgentSessionBySessionID,
  type SessionResponse as AgentSession,
  getStoredUserInfo,
  getProjectList,
  getSessionArtifacts,
  updateAgentSession,
  type Project,
} from "../api";
import {
  ResizableHandle,
  ResizablePanel,
  ResizablePanelGroup,
} from "@/components/ui/resizable";
import useArtifactStore, { STREAMING_ARTIFACT_KEY } from "../store/use-artifact-store";
import useChatBridgeStore from "../store/use-chat-bridge-store";
import { ArtifactPanel, type ArtifactPanelCapabilities } from "./artifact-panel";
import { BrowserLivePanel } from "./browser-live-panel";
import { SessionContentsPanel } from "./session-contents-panel";
import { ScheduledTaskChatPanel } from "./scheduled-task-chat-panel";
import { listScheduledTasks } from "../api/scheduled-task";
import { FilePreviewPanel } from "./file-preview-panel";
import { setArtifactActionHandler } from "../utils/artifact-action-bus";
import { markSessionRead } from "../api/session";
import { extractSessionContent } from "../utils/session-content";
import { fetchChatMessages } from "../utils/message-history-query";
import type { AgentMessage } from "../types/message";
import { getAllModels } from "@/plugins/model-manager/api/model-new";
import { useEffect, useCallback, useState, useRef, useMemo } from "react";
import ReactMarkdown from "react-markdown";
import { useNavigate } from "react-router-dom";
import { toast } from "sonner";
import { getWorkbench } from "../api/workbench";
import { WorkbenchPanel, AgentAvatar } from "./workbench-panel";
import {
  Share2,
  Sparkles,
  PenLine,
  GraduationCap,
  Code2,
  Coffee,
  PanelRight,
  CalendarClock,
  Home,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { cn } from '@/lib/utils'

// 新对话落地页的快捷入口：点击把起始提示词填进输入框（不发送），用户接着补充。
const WELCOME_QUICK_ACTIONS: {
  key: string;
  label: string;
  icon: typeof PenLine;
  prompt: string;
}[] = [
  { key: "write", label: "写作", icon: PenLine, prompt: "帮我写一篇" },
  { key: "learn", label: "学习", icon: GraduationCap, prompt: "用通俗易懂的方式给我讲讲" },
  { key: "code", label: "写代码", icon: Code2, prompt: "帮我写一段代码：" },
  { key: "life", label: "生活", icon: Coffee, prompt: "我想" },
];

interface ChatContentProps {
  sessionId: string | null;
  agentUUID?: string;
  isNew?: boolean;
  onSessionCreated?: (sessionId: string) => void;
  /** 项目内「开始新对话」带来的首条消息，透传给输入框自动发送一次 */
  initialMessage?: string;
  /** 首条消息发出后回调（父级清空 initialMessage） */
  onInitialMessageSent?: () => void;
  showAvatar?: boolean;
  /** 落地页(isWelcome)是否显示工作台区块（我的智能体/分组网格/AI工具）。
   *  仅后台 ChatPage 打开；独立分享页(StandaloneChatPage)保持纯落地页。 */
  showWorkbench?: boolean;
  /** 落地页欢迎标题覆盖：传入则覆盖 agent 名/问候语(创作台传「你好，想创作什么？」)；不传保持原样。 */
  welcomeTitle?: string;
  /** 嵌入业务已经在外层明确当前对象时，隐藏落地页重复的身份标题。 */
  hideWelcomeHeader?: boolean;
  /** 输入框 placeholder 覆盖：透传给 ChatInput(创作台传即梦文案)；不传保持原有逻辑。 */
  placeholderOverride?: string;
  /** 即梦式「创作类型」下拉开关：透传给 ChatInput；默认关，仅创作台开启。 */
  creationTypeSelector?: boolean;
  /** 「创作类型」选中非对话工具(音乐/配音/数字人/动作模仿)时的回调：透传给 ChatInput。 */
  onCreationTypeToForm?: (
    mode: "music" | "voice" | "digital-human" | "action"
  ) => void;
  /** 右侧 artifact 面板的可选能力(编辑/批注)：由挂载方按需开启，不传 = 只读预览。
   *  让业务画布(如内容创作画布)自带「可编辑+可标注文档」体验，而对话中心保持只读。 */
  artifactCapabilities?: ArtifactPanelCapabilities;
  /** 新对话预挂的技能名（落地页点技能卡进来时带上）；已有会话以会话自身保存的技能为准。 */
  initialSkillNames?: string[];
}

export function ChatContent({
  sessionId,
  agentUUID,
  isNew,
  initialSkillNames,
  onSessionCreated,
  showAvatar = false,
  initialMessage,
  onInitialMessageSent,
  showWorkbench = false,
  welcomeTitle,
  hideWelcomeHeader = false,
  placeholderOverride,
  creationTypeSelector,
  onCreationTypeToForm,
  artifactCapabilities,
}: ChatContentProps) {
  const {
    artifactsVisible,
    setArtifactsVisible,
    setCurrentArtifactId,
    setCurrentSession,
    hydrateSessionArtifacts,
    getCurrentSessionArtifacts,
    panelView,
    openContents,
    openTaskPanel,
  } = useArtifactStore();
  const queryClient = useQueryClient();
  const [internalSessionId, setInternalSessionId] = useState<string | null>(
    sessionId
  );
  // 当前会话若是某个定时任务的专属会话 → 头部显示任务面板入口(与侧栏共享缓存 key)
  const { data: scheduledTaskList } = useQuery({
    queryKey: ["agentScheduledTasks"],
    queryFn: listScheduledTasks,
    staleTime: 60_000,
  });
  const scheduledTask = useMemo(
    () =>
      internalSessionId
        ? (scheduledTaskList ?? []).find((t) => t.sessionID === internalSessionId) ?? null
        : null,
    [scheduledTaskList, internalSessionId]
  );
  // Add a ref to track scrolling status
  const isScrollingRef = useRef<boolean>(false);
  // Add refreshing state
  const [shareOpen, setShareOpen] = useState(false);

  // Initialize the current session
  useEffect(() => {
    if (internalSessionId) {
      setCurrentSession(internalSessionId);
    }
  }, [internalSessionId, setCurrentSession]);

  // Hydrate artifacts(刷新不丢)：会话加载时从后端拉取该会话所有 artifact 的当前版本写入 store。
  useEffect(() => {
    if (!internalSessionId) return;
    let cancelled = false;
    getSessionArtifacts(internalSessionId)
      .then((rows) => {
        if (cancelled || !rows.length) return;
        hydrateSessionArtifacts(internalSessionId, rows);
      })
      .catch(() => {
        /* 静默：拉不到 artifacts 不影响聊天 */
      });
    return () => {
      cancelled = true;
    };
  }, [internalSessionId, hydrateSessionArtifacts]);

  // Utility function to scroll chat to bottom
  const scrollChatToBottom = useCallback(() => {
    // If already scrolling, skip to prevent infinite loops
    if (isScrollingRef.current) return;

    isScrollingRef.current = true;

    // Find scroll area in ChatMessageList and scroll it
    requestAnimationFrame(() => {
      const scrollArea = document.querySelector(
        ".chat-message-list-scroll-area"
      );
      if (scrollArea) {
        const { scrollTop, scrollHeight, clientHeight } =
          scrollArea as HTMLElement;
        // Only scroll if we're already near the bottom or if this is the initial load
        const isNearBottom = scrollHeight - scrollTop - clientHeight < 150;

        if (isNearBottom) {
          scrollArea.scrollTop = scrollArea.scrollHeight;
        }
      }

      // Reset the scrolling flag after a short delay
      setTimeout(() => {
        isScrollingRef.current = false;
      }, 50);
    });
  }, []);

  // 当 props 中的 sessionId 变化时更新内部状态
  // 注意：ChatPage 在「已有会话」与「新对话」之间切换时复用同一个 ChatContent 实例（无 key），
  // 内部 internalSessionId 不会自动重置。因此必须显式处理「从某个已有会话切到新对话(sessionId 变 null)」
  // 的场景——否则点「新建对话」后页面仍停留在旧会话。
  const prevSessionIdProp = useRef<string | null>(sessionId);
  useEffect(() => {
    const prev = prevSessionIdProp.current;
    prevSessionIdProp.current = sessionId;

    if (sessionId) {
      // 进入/切换到某个已有会话
      setInternalSessionId(sessionId);
      const timer = setTimeout(scrollChatToBottom, 300);
      return () => clearTimeout(timer);
    }

    // sessionId 变为空：仅当「之前确实停在某个会话」时才重置（用户点了新建对话）。
    // prev 本就为空的情况（一开始就是新对话 / 新对话流式中内部刚建好会话）不动 internalSessionId，
    // 避免把刚创建的会话 id 误清空导致首条回复丢失。
    if (prev) {
      setInternalSessionId(null);
    }
    return undefined;
  }, [sessionId, scrollChatToBottom]);

  // Add effect to scroll to bottom when messages are loaded
  useEffect(() => {
    // Scroll to bottom on initial load
    if (internalSessionId) {
      const scrollTimer = setTimeout(scrollChatToBottom, 500);
      return () => clearTimeout(scrollTimer);
    }
    return undefined; // Explicitly return undefined when sessionId is not provided
  }, [internalSessionId, scrollChatToBottom]);

  // 处理会话创建成功的回调函数
  const handleSessionCreated = useCallback(
    (newSessionId: string) => {
      // 验证会话ID格式
      if (
        !newSessionId ||
        typeof newSessionId !== "string" ||
        newSessionId.trim() === ""
      ) {
        console.error("Invalid session ID received:", newSessionId);
        toast.error("Invalid session ID received");
        return;
      }

      // 设置内部 sessionID 状态
      setInternalSessionId(newSessionId);

      // Set the session in the artifact store
      setCurrentSession(newSessionId);

      // 通知父组件
      if (onSessionCreated) {
        onSessionCreated(newSessionId);
      }

      // 刷新会话数据
      queryClient.invalidateQueries({ queryKey: ["agentSessions"] });
    },
    [onSessionCreated, queryClient, setCurrentSession]
  );

  // 刷新聊天内容

  // 标记是否显示会话消息（有会话ID或有agentUUID+isNew）
  const shouldShowChat = useMemo(() => {
    // 有会话ID，直接显示聊天
    if (internalSessionId) return true;

    // 有agentUUID且isNew=true，显示空聊天界面以便用户输入首条消息
    if (agentUUID && isNew === true) return true;

    return false;
  }, [internalSessionId, agentUUID, isNew]);

  // 切换会话 / 进入新对话(internalSessionId 变为 null)时都要关闭并清空 artifact 面板，
  // 否则上一个会话的 artifact 会残留在「新对话」里(去掉 if 守卫即覆盖 null 情况)。
  // 注意：新对话流式中 SSE 的 artifact 事件晚于 session id 落定，面板会在事件到达时重新打开，不受影响。
  useEffect(() => {
    setArtifactsVisible(false);
    setCurrentArtifactId(null);
  }, [internalSessionId, setArtifactsVisible, setCurrentArtifactId]);

  // 会话数据查询 - 仅当有会话ID时才进行查询
  const {
    data: sessionData,
    isLoading: isLoadingSession,
    error: sessionError,
  } = useQuery({
    queryKey: ["agentSession", internalSessionId],
    queryFn: async () => {
      if (!internalSessionId) {
        throw new Error("No sessionId provided");
      }
      return getAgentSessionBySessionID({ sessionID: internalSessionId });
    },
    enabled: !!internalSessionId, // 只有当有会话ID时才启用查询
  });

  const agentUuidFromSession = sessionData?.agentUUID;

  // Agent数据查询 - 使用会话中的agentUUID或直接传入的agentUUID
  const activeAgentUuid = agentUuidFromSession || agentUUID;

  const {
    data: agentData,
    isLoading: isLoadingAgent,
    error: agentError,
  } = useQuery({
    queryKey: ["agent", activeAgentUuid],
    queryFn: async () => {
      if (!activeAgentUuid) {
        throw new Error("No agentUUID provided");
      }
      return getAgentById(activeAgentUuid);
    },
    enabled: !!activeAgentUuid, // 只有当有agentUUID时才启用查询
  });

  // 预加载Agent信息
  const agent: Agent | undefined = agentData;

  // LLM 模型清单(缓存)：用于判断当前接待者模型是否支持视觉(图片输入)。
  // 不支持视觉时，输入框直接禁用图片上传并提示，而不是上传后报 400。
  const { data: llmModels } = useQuery({
    queryKey: ["llmModels", "vision"],
    queryFn: () => getAllModels("llm"),
    staleTime: 5 * 60 * 1000,
  });

  // 创建临时的agent信息，用于新会话
  const tempAgentInfo = useMemo(() => {
    if (agent) {
      return {
        ID: agent.ID!,
        name: agent.name || "Unknown Agent",
        avatar: agent.avatar,
        uuid: agent.uuid || agent.ID!.toString(),
      };
    }

    // 如果还没有加载完agent数据，但有agentUUID，创建临时信息
    if (agentUUID) {
      return {
        ID: 0, // 临时ID
        name: "Agent", // 临时名称
        avatar: null,
        uuid: agentUUID,
      };
    }

    return null;
  }, [agent, agentUUID]);

  const session: AgentSession | undefined = sessionData;
  const userInfo = getStoredUserInfo();

  // 项目会话：host 是项目组长(占位 agentUUID 只是建会话用的，不是真接待者)。
  const isProjectSession = !!session?.projectID;

  // 项目列表(与 ChatInput 共用同一缓存 key)：项目会话头部需要展示「项目名 / 对话标题」。
  const { data: projectListData } = useQuery({
    queryKey: ["projectList", "chat-input"],
    queryFn: () => getProjectList({ page: 1, pageSize: 100 }),
    staleTime: 60 * 1000,
    enabled: isProjectSession,
  });
  const currentProject = isProjectSession
    ? (projectListData?.list as Project[] | undefined)?.find(
        (p) => p.ID === session?.projectID
      )
    : undefined;
  const projectName: string | undefined = currentProject?.name;

  // 当前会话默认生效的模型：项目会话→组长模型(leaderLLMID)，否则→ agent 模型(llmID)。
  // 传给输入框的模型选择器作为「未切换时」的兜底展示。
  const effectiveModelId = isProjectSession
    ? currentProject?.leaderLLMID
    : agent?.llmID;
  const defaultModel =
    effectiveModelId != null
      ? (llmModels ?? []).find(
          (m) => String(m.id) === String(effectiveModelId)
        ) ?? null
      : null;

  // 接待者模型是否支持视觉：仅当显式查到 vision === false 才判定为「不支持」并拦截上传，
  // 查不到模型/字段缺失时按支持处理(undefined)，避免误伤。
  // 用「本会话实际生效模型」(项目→组长模型，否则→agent 模型)，项目会话不会误判。
  const visionSupported = useMemo<boolean | undefined>(() => {
    if (effectiveModelId == null || !llmModels?.length) return undefined;
    const model = llmModels.find((m) => String(m.id) === String(effectiveModelId));
    if (!model) return undefined;
    return model.vision !== false;
  }, [effectiveModelId, llmModels]);

  // 头部只显示「对话标题」；新对话(无标题)时退回「新对话」。
  const sessionTitle = session?.title?.trim() || "";

  // 头部信息：所有会话(含普通 agent)都只显示对话标题，不显示接待者头像与副标题。
  // 仅项目会话保留「项目名 / 对话标题」前缀。
  const agentDisplayInfo = {
    ID: agent?.ID ?? tempAgentInfo?.ID ?? 0,
    name: sessionTitle || "新对话",
    // 项目会话主标题前缀的项目名(ChatHeader 据此渲染「项目名 / 对话标题」)
    projectName,
    // 不再显示接待者副标题
    title: undefined,
    // 任何会话都不显示头像
    avatar: undefined,
    hideAvatar: true,
    uuid:
      (isProjectSession ? agent?.uuid || "project-leader" : agent?.uuid) ||
      agent?.ID?.toString() ||
      tempAgentInfo?.uuid ||
      "",
    // 模型是否支持视觉(图片输入)：false→输入框禁用上传并提示
    visionSupported,
    // 生图模型(mm_model DB ID)：非空 → 输入框显示 @主体/图片模式入口
    imageGenLLMID: agent?.imageGenLLMID ?? null,
    // 输入引导：具体智能体会话中作为输入框 placeholder（项目会话不透传，组长无此配置）
    inputGuide: isProjectSession ? null : agent?.inputGuide ?? null,
  };

  // 生成式 UI(A2UI)：ChatInput 注册「直接发送文本」方法，UI button 点击时调用
  const sendTextRef = useRef<((text: string) => void) | null>(null);
  const handleUIAction = useCallback((action: string) => {
    sendTextRef.current?.(action);
  }, []);

  // 进入某个会话就清掉它的未读小圆点（后台生成/拆解跑完时点亮的那个）。
  // 放在 ChatContent 而不是侧栏点击处：从深链、分享链接、刷新等任何入口进来都算"看过了"。
  useEffect(() => {
    if (!internalSessionId) return
    void markSessionRead(internalSessionId)
      .then(() => queryClient.invalidateQueries({ queryKey: ["agentSessions"] }))
      .catch(() => {})
  }, [internalSessionId, queryClient]);

  // 造物里的按钮也要能「说一句话」（如候选清单点「就选这条」）。造物面板在右栏、
  // 跟输入框互不相识，所以走一个极小的动作通道：这里注册发送器，造物侧 import 后直接调。
  useEffect(() => setArtifactActionHandler((text) => sendTextRef.current?.(text)), []);

  // 落地页快捷入口：ChatInput 注册「填充输入框文本」方法，点击 chip 时调用（填入不发送）
  const setInputTextRef = useRef<((text: string) => void) | null>(null);
  const handleQuickAction = useCallback((prompt: string) => {
    setInputTextRef.current?.(prompt);
  }, []);

  // 引用生图卡：ChatInput 注册「设置引用图」方法，点击图卡「引用」时调用
  //（把该图带进输入框上方作引用图，等用户输入指令后随消息发出据此改图）。
  const quoteImageRef = useRef<((url: string, label?: string) => void) | null>(
    null
  );
  const handleQuoteImage = useCallback((url: string, label?: string) => {
    quoteImageRef.current?.(url, label);
  }, []);

  // 选中即引用(Claude Reply 式)：ChatInput 注册「设置引用文本」方法，
  // 消息列表选中文字点「引用」时调用（文本作为引用块带进输入框，随下一条消息发出）。
  const quoteTextRef = useRef<((text: string) => void) | null>(null);
  const handleQuoteText = useCallback((text: string) => {
    quoteTextRef.current?.(text);
  }, []);

  // 聊天桥消费：让对话之外的组件(业务画布的素材/文档面板)把文本送进输入框。
  //  fill → 填入输入框不发送(「在对话中引用」)；send → 立即作为一条消息发送(「让 AI 改这段」)。
  // 通用能力，/agent/conversations 无人 push 即无副作用。
  const bridgeFill = useChatBridgeStore((s) => s.fill);
  const bridgeSend = useChatBridgeStore((s) => s.send);
  const clearBridgeFill = useChatBridgeStore((s) => s.clearFill);
  const clearBridgeSend = useChatBridgeStore((s) => s.clearSend);
  useEffect(() => {
    if (!bridgeFill) return;
    setInputTextRef.current?.(bridgeFill.text);
    clearBridgeFill();
  }, [bridgeFill, clearBridgeFill]);
  useEffect(() => {
    if (!bridgeSend) return;
    sendTextRef.current?.(bridgeSend.text);
    clearBridgeSend();
  }, [bridgeSend, clearBridgeSend]);

  // 流式状态 + 首条消息已发标记：
  //  - firstSent：发送即离开落地页切到对话视图（不等 session_info 回包——模型思考久时不能卡在落地页，
  //    乐观用户消息在 ['chatMessages',''] 缓存里，切换后立即可见）
  //  - streamingActive：流式进行中不显示 AI 提问面板（等本轮完全结束才浮出，
  //    避免思考没结束用户就点选导致新旧两轮并发、状态错乱——对齐 Claude 的"问完暂停等答"语义）
  const [streamingActive, setStreamingActive] = useState(false);
  const [firstSent, setFirstSent] = useState(false);
  useEffect(() => {
    // 回到新对话(点「新建对话」/切 agent)时复位，重新显示落地页
    if (isNew) setFirstSent(false);
  }, [isNew, agentUUID]);
  const handleStreamingChange = useCallback((s: boolean) => {
    setStreamingActive(s);
    if (s) setFirstSent(true);
  }, []);

  // 新对话落地页：brand-new 空会话（有 agentUUID + isNew、尚未创建会话且还没发过首条消息），
  // 渲染类 Claude 的居中问候 + 居中输入框 + 快捷入口，而非「顶部空列表 + 底部输入框」。
  const isWelcome = !internalSessionId && !!agentUUID && isNew === true && !firstSent;
  // 落地页对话对象是「具体智能体」（非通用助手兜底）时，问候区换成该智能体的头像+名称+简介，
  // 让「点了卡片就是在跟它聊」有明确反馈。
  const DEFAULT_AGENT_UUID = "00000000-0000-0000-0000-00000000a9e7";
  const welcomeAgent =
    isWelcome && agent && agent.uuid && agent.uuid !== DEFAULT_AGENT_UUID
      ? agent
      : null;
  // 配了开场白的智能体：这一屏就是「一段已经开场的对话」，不该再挂智能体宫格。
  // 宫格是通用落地页的「挑一个智能体开始」入口——用户已经点进某个智能体、对方也已经开口了，
  // 底下再铺一墙别的智能体既喧宾夺主，也让人分不清自己到底在哪儿。
  // 用 showWorkbenchGrid 统一替换原来的 showWorkbench：请求、留白、宫格三处必须同时收敛，
  // 少改一处就会出现「不渲染却仍在请求」或「留白按有宫格算」的错位。
  const showWorkbenchGrid = showWorkbench && !welcomeAgent?.openingRemark?.trim();

  // 有开场白时，这一屏按【对话页版式】渲染：消息在上、输入框钉在底部——
  // 也就是「就像刚有人发过一条消息，然后进到这个页面」的样子，而不是输入框浮在中间的落地页。
  // 但【仍然不建会话】：用户可能只是点进来看看，建空会话会把侧栏堆满（真会话在他发出第一条时才建，
  // 那时后端把同一段开场白落成第一条助手消息，见 chat.go persistOpeningRemark）。
  // isWelcome 之外再分出一个【版式】开关：有开场白时，这一屏要和「已有历史的对话页」长得一模一样
  //（消息区 + 底部输入框），落地页那套（大头像大标题、快捷入口、智能体宫格）一个都不能出现——
  // 两套同时渲染就是上一版那个「上面一条气泡、中间又冒出大标题」的乱局。
  const openingRemarkText = welcomeAgent?.openingRemark?.trim() || "";
  const openingBubble = openingRemarkText ? (
    <div data-testid="agent-opening-remark" className="flex w-full items-start gap-3">
      <AgentAvatar
        avatar={welcomeAgent?.avatar}
        name={welcomeAgent?.name}
        className="size-8 shrink-0 rounded-lg text-lg"
      />
      <div className="min-w-0 flex-1">
        <p className="mb-1 text-xs text-muted-foreground">
          {welcomeAgent?.name || "智能体"}
        </p>
        <div className="prose prose-sm max-w-none rounded-2xl rounded-tl-sm border bg-card px-4 py-3 dark:prose-invert">
          <ReactMarkdown>{openingRemarkText}</ReactMarkdown>
        </div>
      </div>
    </div>
  ) : null;
  const greeting = useMemo(() => {
    const h = new Date().getHours();
    if (h < 5) return "夜深了";
    if (h < 11) return "上午好";
    if (h < 13) return "中午好";
    if (h < 18) return "下午好";
    return "晚上好";
  }, []);
  const welcomeName = userInfo?.nickName || userInfo?.username || "";

  const navigate = useNavigate();
  // 工作台聚合数据：仅落地页且开启工作台时才发请求
  const { data: workbenchData, isLoading: isLoadingWorkbench } = useQuery({
    queryKey: ["agentWorkbench"],
    queryFn: getWorkbench,
    enabled: isWelcome && showWorkbenchGrid,
    staleTime: 60 * 1000,
  });
  // 点工作台的智能体卡 = 以该 agent 开新对话：复用 ChatPage「分组头 + 新建」的同一机制
  // (?agentUUID=xxx&new=true，type-first，首条消息发出时才真正创建会话)，不另造会话创建流。
  const handleWorkbenchStartChat = useCallback(
    (uuid: string) => {
      navigate(`/agent/conversations?agentUUID=${uuid}&new=true`);
    },
    [navigate]
  );

  // 点技能卡 = 开一个新对话并把该技能预挂上（等价于用户进对话后手打 /技能名）。
  // 技能名可能含空格/中文，必须编码，否则带 & 或 # 的名字会截断 query。
  const handleWorkbenchStartSkill = useCallback(
    (skillName: string) => {
      navigate(
        `/agent/conversations?skillName=${encodeURIComponent(skillName)}&new=true`
      );
    },
    [navigate]
  );

  // 双击头部标题重命名：更新后同步会话详情 + 左侧侧边栏列表
  const renameMutation = useMutation({
    mutationFn: (title: string) =>
      updateAgentSession({ sessionID: internalSessionId!, title }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["agentSessions"] });
      queryClient.invalidateQueries({
        queryKey: ["agentSession", internalSessionId],
      });
      toast.success("已重命名");
    },
    onError: () => toast.error("重命名失败"),
  });

  // 头部「对话内容」按钮：本会话有造物或上传文件时显示，点击打开右侧目录面板(造物列表 + 文件)。
  const hasArtifacts = Object.keys(getCurrentSessionArtifacts()).some(
    (k) => k !== STREAMING_ARTIFACT_KEY
  );
  // 会话消息历史(与 ChatMessageList 共享缓存 key)：用于判断是否有上传文件 → 决定头部按钮是否出现。
  const { data: historyMessages } = useQuery({
    queryKey: ["chatMessages", internalSessionId],
    queryFn: () => fetchChatMessages(queryClient, internalSessionId!),
    enabled: !!internalSessionId,
    staleTime: 30 * 1000,
  });
  const hasContent =
    extractSessionContent(historyMessages as AgentMessage[] | undefined)
      .length > 0;
  const hasSessionContents = hasArtifacts || hasContent;

  // AI 提问面板(Claude 式)：找最后一条「用户尚未回复」的 question ui 消息，
  // 渲染在输入框正上方(等宽)；用户回复(出现新用户消息)或点 × 后消失。
  const [dismissedQuestionKey, setDismissedQuestionKey] = useState<
    string | number | null
  >(null);
  useEffect(() => setDismissedQuestionKey(null), [internalSessionId]);
  const activeQuestion = useMemo(() => {
    const msgs = (historyMessages as UIAgentMessage[] | undefined) || [];
    for (let i = msgs.length - 1; i >= 0; i--) {
      const m = msgs[i];
      if (m.role === "user") return null;
      if (m.isUI) {
        const q = extractQuestionFromUI(m.ui);
        if (q) return { key: (m.ID ?? i) as string | number, q };
      }
    }
    return null;
  }, [historyMessages]);
  const questionPanel =
    activeQuestion && activeQuestion.key !== dismissedQuestionKey && !streamingActive ? (
      <AgentQuestionPanel
        question={activeQuestion.q}
        onSubmit={(t) => sendTextRef.current?.(t)}
        onDismiss={() => setDismissedQuestionKey(activeQuestion.key)}
        className="mb-2"
      />
    ) : null;
  const contentsPanelOpen = artifactsVisible && panelView === "contents";
  const taskPanelOpen = artifactsVisible && panelView === "task";
  const toggleContents = useCallback(() => {
    if (contentsPanelOpen) setArtifactsVisible(false);
    else openContents();
  }, [contentsPanelOpen, openContents, setArtifactsVisible]);

  // 没有会话ID且没有agent信息时显示空状态
  if (!shouldShowChat) {
    return (
      <div className="flex flex-col h-full items-center justify-center bg-muted/10 text-muted-foreground">
        Select or start a chat
      </div>
    );
  }

  // 从会话加载数据时显示加载状态
  if (internalSessionId && (isLoadingSession || isLoadingAgent)) {
    return (
      <div className="flex flex-col h-full items-center justify-center bg-muted/10">
        <div className="flex flex-col items-center gap-2">
          <div className="w-8 h-8 border-t-2 border-primary rounded-full animate-spin"></div>
          <p className="text-muted-foreground">Loading Chat...</p>
        </div>
      </div>
    );
  }

  // 会话本身加载失败才是致命错误；仅助理查询失败（如智能体已被删除）降级为只读查看历史，
  // 否则删除智能体会让它名下所有历史会话/造物变成点不开的死数据。
  if (internalSessionId && sessionError) {
    console.error("Error loading chat:", { sessionError });
    return (
      <div className="flex flex-col h-full items-center justify-center bg-muted/10 text-destructive">
        加载会话失败
      </div>
    );
  }
  // 助理已不可用（被删除/无权访问）：历史可读，禁发新消息
  const agentMissing = !!internalSessionId && !isLoadingAgent && !!agentError;

  return (
    // min-w-0 + overflow-x-hidden：造物面板/宽内容的 min-content 不得把 main 撑出视口(小屏自适应)
    <div className="flex-1 flex flex-col min-h-0 min-w-0 overflow-x-hidden bg-muted/10 relative">
      <ChatHeader
        agent={agentDisplayInfo}
        onRenameTitle={
          internalSessionId ? (t) => renameMutation.mutate(t) : undefined
        }
      >
        {internalSessionId && scheduledTask && (
          <Button
            variant="ghost"
            size="icon"
            onClick={() => {
              if (taskPanelOpen) setArtifactsVisible(false);
              else openTaskPanel();
            }}
            title="定时任务(运行记录 / 工作文件夹)"
            className={cn(taskPanelOpen && "bg-accent text-foreground")}
          >
            <CalendarClock className="size-5" />
            <span className="sr-only">定时任务</span>
          </Button>
        )}
        {internalSessionId && hasSessionContents && (
          <Button
            variant="ghost"
            size="icon"
            onClick={toggleContents}
            title="对话内容（造物 / 文件）"
            className={cn(contentsPanelOpen && "bg-accent text-foreground")}
          >
            <PanelRight className="size-5" />
            <span className="sr-only">对话内容</span>
          </Button>
        )}
        {internalSessionId && (
          <Button
            variant="ghost"
            size="icon"
            onClick={() => setShareOpen(true)}
            title="分享对话"
          >
            <Share2 className="size-5" />
            <span className="sr-only">分享对话</span>
          </Button>
        )}
        {/* 右上角常驻「主页」：对话中心是脱壳全屏应用，从顶栏回到智能体管理主站
            （原右下角悬浮球已移除，回主站动线统一收在右上角） */}
        <Button
          variant="ghost"
          size="sm"
          onClick={() => navigate("/agent/list")}
          title="回到主页"
          className="gap-1.5 text-muted-foreground hover:text-foreground"
        >
          <Home className="size-4" />
          主页
        </Button>
      </ChatHeader>

      <div className="flex-1 min-h-0 overflow-hidden">
        {artifactsVisible ? (
          <ResizablePanelGroup direction="horizontal">
            <ResizablePanel
              defaultSize={60}
              minSize={40}
              className="flex min-w-0 flex-col"
            >
              <div className="flex-1 overflow-y-auto w-full">
                <ChatMessageList
                  sessionId={internalSessionId || ""}
                  agent={agentDisplayInfo}
                  showAvatar={showAvatar}
                  onUIAction={handleUIAction}
                  onQuoteImage={handleQuoteImage}
                  onQuoteText={handleQuoteText}
                />
              </div>
              {questionPanel && (
                <div className="mx-auto w-full max-w-5xl px-4 sm:px-6">
                  {questionPanel}
                </div>
              )}
              {agentMissing ? (
                // 智能体已删除：只读模式（与无面板分支一致）
                <div className="mx-auto mb-4 w-full max-w-5xl px-4 sm:px-6">
                  <div className="rounded-lg border border-dashed px-4 py-3 text-center text-sm text-muted-foreground">
                    该智能体已被删除，此对话仅可查看历史记录
                  </div>
                </div>
              ) : (
                <ChatInput
                  sessionId={internalSessionId || ""}
                  agent={agentDisplayInfo}
                  projectID={session?.projectID ?? undefined}
                  defaultModel={defaultModel}
                  sessionModelId={session?.llmID ?? undefined}
                  sessionSkillNames={session?.sessionSkillNames ?? initialSkillNames}
                  sessionMcpIDs={session?.sessionMcpIDs ?? undefined}
                  webSearchEnabled={session?.webSearchEnabled ?? undefined}
                  onSessionIdCreated={handleSessionCreated}
                  onStreamingChange={handleStreamingChange}
                  onRegisterSend={(fn) => (sendTextRef.current = fn)}
                  onRegisterSetText={(fn) => (setInputTextRef.current = fn)}
                  onRegisterQuote={(fn) => (quoteImageRef.current = fn)}
                  onRegisterQuoteText={(fn) => (quoteTextRef.current = fn)}
                  initialMessage={initialMessage}
                  onInitialMessageSent={onInitialMessageSent}
                  placeholderOverride={placeholderOverride}
                  creationTypeSelector={creationTypeSelector}
                  onCreationTypeToForm={onCreationTypeToForm}
                />
              )}
            </ResizablePanel>

            <ResizableHandle withHandle />
            <ResizablePanel defaultSize={40} minSize={30} className="min-w-0">
              {panelView === "task" && scheduledTask ? (
                <ScheduledTaskChatPanel task={scheduledTask} />
              ) : panelView === "contents" ? (
                <SessionContentsPanel sessionId={internalSessionId || ""} />
              ) : panelView === "file" ? (
                <FilePreviewPanel />
              ) : panelView === "browser" ? (
                <BrowserLivePanel />
              ) : (
                <ArtifactPanel capabilities={artifactCapabilities} />
              )}
            </ResizablePanel>
          </ResizablePanelGroup>
        ) : (
          // 新对话(isWelcome) 与已有对话共用同一个 ChatInput 实例(key 固定)，
          // 避免首条消息流式过程中 onSessionIdCreated 触发布局切换导致输入框卸载、SSE 中断。
          <div className="flex flex-col h-full w-full">
            {isWelcome ? (
              openingBubble ? (
                // 有开场白：占满的消息区（唯一一条就是开场白），输入框自然被推到底部
                // 容器与 ChatMessageList 逐项对齐（max-w-5xl / px-4 sm:px-6 / pt-4），
                // 这样用户发出第一条后由真实列表接管时，这条开场白的位置不会跳动
                <div className="flex-1 min-h-0 overflow-y-auto">
                  <div className="mx-auto w-full max-w-5xl px-4 pb-4 pt-4 sm:px-6">
                    {openingBubble}
                  </div>
                </div>
              ) : showWorkbenchGrid ? (
                // 落地页(带工作台)：顶部固定留白，输入组上移，下方留给工作台滚动区
                <div className="flex-none h-12 sm:h-20" />
              ) : (
                // 落地页(无工作台，如独立分享页)：顶部弹性留白保持输入组垂直居中
                <div className="flex-1 min-h-0" />
              )
            ) : (
              <div className="flex-1 min-h-0 overflow-hidden">
                <ChatMessageList
                  sessionId={internalSessionId || ""}
                  agent={agentDisplayInfo}
                  showAvatar={showAvatar}
                  onUIAction={handleUIAction}
                  onQuoteImage={handleQuoteImage}
                  onQuoteText={handleQuoteText}
                />
              </div>
            )}

            <div
              className={cn(
                "mx-auto w-full px-4 sm:px-6",
                isWelcome && !openingBubble ? "max-w-3xl" : "max-w-5xl pb-4"
              )}
            >
              {isWelcome && !openingBubble && !hideWelcomeHeader &&
                (welcomeTitle ? (
                  // 欢迎标题覆盖(创作台即梦式)：只居中一行大字标题，不带头像/简介
                  <div className="mb-7 flex flex-col items-center gap-3 text-center">
                    <h1 className="font-serif text-3xl font-medium tracking-tight text-foreground sm:text-4xl">
                      {welcomeTitle}
                    </h1>
                  </div>
                ) : welcomeAgent ? (
                  // 没配开场白的智能体：保留落地页排版（头像 + 名称 + 简介）
                  <div className="mb-7 flex flex-col items-center gap-3 text-center">
                    <AgentAvatar
                      avatar={welcomeAgent.avatar}
                      name={welcomeAgent.name}
                      className="size-14 rounded-2xl text-3xl"
                    />
                    <h1 className="font-serif text-3xl font-medium tracking-tight text-foreground sm:text-4xl">
                      {welcomeAgent.name || "未命名智能体"}
                    </h1>
                    {welcomeAgent.description && (
                      <p className="max-w-lg text-sm leading-relaxed text-muted-foreground line-clamp-2">
                        {welcomeAgent.description}
                      </p>
                    )}
                  </div>
                ) : (
                  <div className="mb-7 flex items-center justify-center gap-3 text-center">
                    <Sparkles className="size-7 shrink-0 text-primary" />
                    <h1 className="font-serif text-3xl font-medium tracking-tight text-foreground sm:text-4xl">
                      {greeting}
                      {welcomeName ? `，${welcomeName}` : ""}
                    </h1>
                  </div>
                ))}
              {questionPanel}
              {agentMissing ? (
                // 智能体已删除：只读模式，不渲染输入框（此场景无流式，不受 ChatInput 实例保持约束）
                <div className="mb-4 rounded-lg border border-dashed px-4 py-3 text-center text-sm text-muted-foreground">
                  该智能体已被删除，此对话仅可查看历史记录
                </div>
              ) : (
                <ChatInput
                  key="chat-input"
                  sessionId={internalSessionId || ""}
                  agent={agentDisplayInfo}
                  projectID={session?.projectID ?? undefined}
                  defaultModel={defaultModel}
                  sessionModelId={session?.llmID ?? undefined}
                  sessionSkillNames={session?.sessionSkillNames ?? initialSkillNames}
                  sessionMcpIDs={session?.sessionMcpIDs ?? undefined}
                  webSearchEnabled={session?.webSearchEnabled ?? undefined}
                  onSessionIdCreated={handleSessionCreated}
                  onStreamingChange={handleStreamingChange}
                  onRegisterSend={(fn) => (sendTextRef.current = fn)}
                  onRegisterSetText={(fn) => (setInputTextRef.current = fn)}
                  onRegisterQuote={(fn) => (quoteImageRef.current = fn)}
                  onRegisterQuoteText={(fn) => (quoteTextRef.current = fn)}
                  initialMessage={initialMessage}
                  onInitialMessageSent={onInitialMessageSent}
                  placeholderOverride={placeholderOverride}
                  creationTypeSelector={creationTypeSelector}
                  onCreationTypeToForm={onCreationTypeToForm}
                />
              )}
              {isWelcome && !openingBubble && !welcomeAgent && (
                <div className="mt-4 flex flex-wrap items-center justify-center gap-2">
                  {WELCOME_QUICK_ACTIONS.map((a) => {
                    const Icon = a.icon;
                    return (
                      <Button
                        key={a.key}
                        variant="outline"
                        size="sm"
                        className="rounded-full text-muted-foreground hover:text-foreground"
                        onClick={() => handleQuickAction(a.prompt)}
                      >
                        <Icon className="mr-1.5 size-4" />
                        {a.label}
                      </Button>
                    );
                  })}
                </div>
              )}
            </div>

            {/* 落地页底部：带工作台时为可滚动的工作台区块；否则保持对称弹性留白(垂直居中)。
                注意：只替换 spacer 的内容，ChatInput 仍留在原父节点(key="chat-input" 实例不卸载)。 */}
            {isWelcome && !openingBubble &&
              (showWorkbenchGrid ? (
                <div className="flex-1 min-h-0 overflow-y-auto">
                  <WorkbenchPanel
                    data={workbenchData}
                    isLoading={isLoadingWorkbench}
                    onStartChat={handleWorkbenchStartChat}
                    onStartSkill={handleWorkbenchStartSkill}
                  />
                </div>
              ) : (
                <div className="flex-1 min-h-0" />
              ))}
          </div>
        )}
      </div>

      {internalSessionId && (
        <ShareChatDialog
          open={shareOpen}
          onOpenChange={setShareOpen}
          sessionId={internalSessionId}
        />
      )}
    </div>
  );
}
