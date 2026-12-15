import React from "react";
import { useState, useEffect, useMemo, useCallback } from "react";
import { useNavigate, useLocation } from "react-router-dom";
import { Button } from "@/components/ui/button";
import { ConversationList, type ConversationItem, type GroupableConfig } from "../components/conversation-list";
import { ScheduledTaskSection } from "../components/scheduled-task-section";
import { ScheduledTasksView } from "../components/scheduled-tasks-view";
import { AgentsView } from "../components/agents-view";
import { AgentConversationTree, type AgentGroup } from "../components/agent-conversation-tree";
import { ChatContent } from "../components/chat-content";
import { Plus, Bot, Calendar, ChevronRight, Search, Folder, MessageSquare, MessageSquarePlus, Sliders, PanelLeft, Clock, LayoutGrid, Settings2, Check } from "lucide-react";
import { cn } from "@/lib/utils";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import {
  getAgentList,
  getDefaultAgent,
  createAgentSession,
  getAgentSessionList,
  deleteAgentSession,
  updateAgentSession,
  getProjectList,
} from "../api";
import { ProjectsView } from "../components/project-hub/projects-view";
import { ProjectDetailView } from "../components/project-hub/project-detail-view";
import { CustomizeView } from "../components/project-hub/customize-view";
import { ArtifactsView } from "../components/artifacts-view";
import useArtifactStore from "../store/use-artifact-store";
import { stripProjectIcon } from "../components/project-hub/project-name";
import { useOrgBranding } from "@/plugins/organizational/hooks/use-org-branding";
import { Skeleton } from "@/components/ui/skeleton";
import { toast } from "sonner";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
  DialogFooter,
} from "@/components/ui/dialog";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuPortal,
  DropdownMenuSeparator,
  DropdownMenuSub,
  DropdownMenuSubContent,
  DropdownMenuSubTrigger,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import {
  CommandDialog,
  CommandInput,
  CommandList,
  CommandEmpty,
  CommandGroup,
  CommandItem,
} from "@/components/ui/command";
import {
  ChatSidebarProvider,
  ChatSidebar as ChatSidebarComponent,
  ChatSidebarContent,
  ChatSidebarFooter,
  ChatSidebarHeader,
  ChatSidebarInset,
  useChatSidebar,
} from "@/components/ui/chat-sidebar";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { useAuthStore } from "@/store/auth.store";

// Helper to get date group
const getDateGroup = (timestamp: number): string => {
  const today = new Date();
  today.setHours(0, 0, 0, 0);

  const yesterday = new Date(today);
  yesterday.setDate(yesterday.getDate() - 1);

  const dateObj = new Date(timestamp);
  dateObj.setHours(0, 0, 0, 0);

  if (dateObj.getTime() === today.getTime()) {
    return "Today";
  } else if (dateObj.getTime() === yesterday.getTime()) {
    return "Yesterday";
  } else {
    const diffTime = Math.abs(today.getTime() - dateObj.getTime());
    const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24));

    if (diffDays < 7) {
      return dateObj.toLocaleDateString(undefined, { weekday: "long" });
    } else {
      return dateObj.toLocaleDateString(undefined, {
        month: "short",
        day: "numeric",
      });
    }
  }
};

// Start New Chat Modal Component
interface StartChatModalProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onSessionCreated: (sessionId: string) => void;
}

function StartChatModal({
  open,
  onOpenChange,
  onSessionCreated,
}: StartChatModalProps) {
  const { data: agentsData, isLoading: isLoadingAgents } = useQuery({
    queryKey: ["agents", { page: 1, pageSize: 100 }],
    queryFn: () => getAgentList({ page: 1, pageSize: 100 }),
    staleTime: 1000 * 60 * 5,
  });
  // 项目也可作为对话对象（组长 + 团队专家），与智能体并列在「开始新对话」里
  const { data: projectsData, isLoading: isLoadingProjects } = useQuery({
    queryKey: ["agentProjectList", { page: 1, pageSize: 100 }],
    queryFn: () => getProjectList({ page: 1, pageSize: 100 }),
    staleTime: 1000 * 60 * 5,
  });
  const [tab, setTab] = useState<"agent" | "project">("agent");
  const queryClient = useQueryClient();

  const createSessionMutation = useMutation({
    mutationFn: createAgentSession,
    onSuccess: (data: { sessionID: string }) => {
      const newSessionId = data.sessionID;
      if (newSessionId) {
        queryClient.invalidateQueries({ queryKey: ["agentSessions"] });
        onSessionCreated(newSessionId);
        onOpenChange(false);
      } else {
        toast.error("Failed to start session: Invalid response.");
      }
    },
    onError: (error) => {
      toast.error(`Failed to start session: ${error.message}`);
    },
  });

  const handleStartChat = (_agentId: number | undefined, agentUUID: string) => {
    if (!agentUUID) return;
    createSessionMutation.mutate({
      agentUUID: agentUUID,
    });
  };

  // 选项目开聊：建一个归属该项目的会话（host=组长，AgentUUID 由后端兜底为通用助手占位）
  const handleStartProject = (projectID: number) => {
    if (!projectID) return;
    createSessionMutation.mutate({ projectID });
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-[425px]">
        <DialogHeader>
          <DialogTitle>开始新对话</DialogTitle>
        </DialogHeader>

        {/* 对象切换：智能体 / 项目 */}
        <div className="flex items-center gap-1">
          <button
            type="button"
            onClick={() => setTab("agent")}
            className={cn(
              "flex items-center gap-1 rounded-md px-2 py-1 text-xs transition-colors",
              tab === "agent"
                ? "bg-foreground/[0.06] font-medium text-foreground"
                : "text-muted-foreground hover:bg-foreground/[0.03] hover:text-foreground"
            )}
          >
            <Bot className="h-3 w-3" />
            智能体
          </button>
          <button
            type="button"
            onClick={() => setTab("project")}
            className={cn(
              "flex items-center gap-1 rounded-md px-2 py-1 text-xs transition-colors",
              tab === "project"
                ? "bg-foreground/[0.06] font-medium text-foreground"
                : "text-muted-foreground hover:bg-foreground/[0.03] hover:text-foreground"
            )}
          >
            <Folder className="h-3 w-3" />
            项目
          </button>
        </div>

        <div className="min-w-0 py-4">
          {tab === "project" ? (
            isLoadingProjects ? (
              <div className="space-y-2">
                {Array.from({ length: 5 }).map((_, i) => (
                  <Skeleton key={i} className="h-12 w-full rounded-md" />
                ))}
              </div>
            ) : !projectsData || projectsData.list.length === 0 ? (
              <p className="text-sm text-muted-foreground">还没有项目，去「项目」里创建一个</p>
            ) : (
              <div className="max-h-[300px] min-w-0 space-y-2 overflow-y-auto overflow-x-hidden pr-1">
                {projectsData.list.map((project, index) => (
                  <Button
                    key={project.ID || project.uuid || index}
                    variant="outline"
                    className="w-full justify-start h-auto p-2"
                    onClick={() => handleStartProject(project.ID)}
                    disabled={createSessionMutation.isPending}
                  >
                    <div className="flex w-full min-w-0 items-center gap-3">
                      <div className="w-8 h-8 rounded-full bg-muted flex items-center justify-center">
                        <Folder className="h-4 w-4 text-muted-foreground" />
                      </div>
                      <div className="min-w-0 flex-1 text-left">
                        <p className="font-medium text-sm truncate">
                          {stripProjectIcon(project.name) || project.name || "未命名项目"}
                        </p>
                        <p className="text-xs text-muted-foreground line-clamp-1 break-all">
                          {project.description?.split("\n")[0] || "组长 + 团队专家协作"}
                        </p>
                      </div>
                    </div>
                  </Button>
                ))}
              </div>
            )
          ) : isLoadingAgents ? (
            <div className="space-y-2">
              {Array.from({ length: 5 }).map((_, i) => (
                <Skeleton key={i} className="h-12 w-full rounded-md" />
              ))}
            </div>
          ) : !agentsData || agentsData.list.length === 0 ? (
            <p>没有可用的agent</p>
          ) : (
            <div className="max-h-[300px] min-w-0 space-y-2 overflow-y-auto overflow-x-hidden pr-1">
                {agentsData.list.map((agent, index) => (
                  <Button
                    key={agent.ID || agent.uuid || index}
                    variant="outline"
                    className="w-full justify-start h-auto p-2"
                    onClick={() => handleStartChat(agent.ID, agent.uuid ?? "")}
                    disabled={createSessionMutation.isPending}
                  >
                    <div className="flex w-full min-w-0 items-center gap-3">
                      {agent.avatar ? (
                        // 检查是否为 emoji
                        agent.avatar.startsWith('http') || agent.avatar.startsWith('/') || agent.avatar.length > 10 ? (
                          <img
                            src={agent.avatar}
                            alt={agent.name ?? ""}
                            className="w-8 h-8 rounded-full object-cover"
                          />
                        ) : (
                          <div className="w-8 h-8 rounded-full bg-muted flex items-center justify-center text-lg">
                            {agent.avatar}
                          </div>
                        )
                      ) : (
                        <div className="w-8 h-8 rounded-full bg-muted flex items-center justify-center">
                          <Bot className="h-4 w-4 text-muted-foreground" />
                        </div>
                      )}
                      <div className="min-w-0 flex-1 text-left">
                        <p className="font-medium text-sm truncate">
                          {agent.name ?? `Agent ${agent.ID || 'Unknown'}`}
                        </p>
                        <p className="text-xs text-muted-foreground line-clamp-1 break-all">
                          {agent.systemPrompt?.split('\n')[0] ?? "暂无提示词"}
                        </p>
                      </div>
                    </div>
                  </Button>
                ))}
            </div>
          )}
        </div>
      </DialogContent>
    </Dialog>
  );
}

type SearchableSession = {
  sessionID?: string | null;
  title?: string | null;
  UpdatedAt?: string | number | null;
};

// 会话搜索弹窗（类 Claude「Search chats and projects」命令面板）：
// 输入即过滤(cmdk 内置)，按日期分组，回车/点击打开会话。
function SessionSearchDialog({
  open,
  onOpenChange,
  sessions,
  onSelect,
}: {
  open: boolean;
  onOpenChange: (v: boolean) => void;
  sessions: SearchableSession[] | undefined;
  onSelect: (sessionId: string) => void;
}) {
  const grouped = useMemo(() => {
    const titled = (sessions ?? []).filter((s) => !!s.title && s.title.trim() !== "");
    const sorted = [...titled].sort(
      (a, b) =>
        new Date(b.UpdatedAt ?? 0).getTime() - new Date(a.UpdatedAt ?? 0).getTime()
    );
    const map: Record<string, { sessionID: string; title: string; meta: string }[]> = {};
    const order: string[] = [];
    for (const s of sorted) {
      const ts = s.UpdatedAt ? new Date(s.UpdatedAt).getTime() : Date.now();
      const g = getDateGroup(ts);
      if (!map[g]) {
        map[g] = [];
        order.push(g);
      }
      map[g].push({
        sessionID: s.sessionID || "",
        title: s.title || "未命名会话",
        meta: displayTime(ts),
      });
    }
    return order.map((g) => ({ group: g, items: map[g] }));
  }, [sessions]);

  return (
    <CommandDialog open={open} onOpenChange={onOpenChange}>
      <CommandInput placeholder="搜索对话和项目…" />
      <CommandList>
        <CommandEmpty>没有匹配的对话</CommandEmpty>
        {grouped.map(({ group, items }) => (
          <CommandGroup key={group} heading={group}>
            {items.map((it) => (
              <CommandItem
                key={it.sessionID}
                value={`${it.title} ${it.sessionID}`}
                onSelect={() => onSelect(it.sessionID)}
                className="gap-2"
              >
                <MessageSquare className="h-4 w-4 shrink-0 text-muted-foreground" />
                <span className="flex-1 truncate">{it.title}</span>
                <span className="ml-2 shrink-0 text-xs text-muted-foreground">
                  {it.meta}
                </span>
              </CommandItem>
            ))}
          </CommandGroup>
        ))}
      </CommandList>
    </CommandDialog>
  );
}

// Helper to format display time for conversation items
const displayTime = (timestamp: number): string => {
  const now = Date.now();
  const diff = now - timestamp;

  const seconds = Math.floor(diff / 1000);
  const minutes = Math.floor(seconds / 60);
  const hours = Math.floor(minutes / 60);
  const days = Math.floor(hours / 24);

  // Get browser language or fallback to Chinese
  const locale = navigator.language || 'zh-CN';
  const isChinese = locale.startsWith('zh');

  if (seconds < 30) return isChinese ? "刚刚" : "just now";
  if (minutes < 1) return `${seconds}${isChinese ? "秒前" : "s"}`;
  if (hours < 1) return `${minutes}${isChinese ? "分钟前" : "m"}`;
  if (days < 1) return `${hours}${isChinese ? "小时前" : "h"}`;
  if (days === 1) return isChinese ? "昨天" : "Yesterday";
  if (days < 7) return `${days}${isChinese ? "天前" : "d"}`;

  const date = new Date(timestamp);
  return date.toLocaleDateString(locale, { month: "short", day: "numeric" });
};

// AllConversationsDialog 全部对话浮层（仿 Claude 的「View all」→ Chats 整页）：
// 居中大面板 + 搜索框 + 全量对话列表（标题左 / 相对时间右），点击即打开会话。
function AllConversationsDialog({
  open,
  onOpenChange,
  items,
  activeKey,
  onOpen,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  items: ConversationItem[];
  activeKey?: string;
  onOpen: (key: string) => void;
}) {
  const [query, setQuery] = useState("");
  const list = useMemo(() => {
    const q = query.trim().toLowerCase();
    return items
      .filter((it) => it.kind !== "project")
      .filter((it) => !q || it.label.toLowerCase().includes(q))
      .sort((a, b) => b.timestamp - a.timestamp);
  }, [items, query]);

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="flex max-h-[80vh] max-w-2xl flex-col gap-4 p-0">
        <DialogHeader className="px-6 pt-6">
          <DialogTitle className="text-xl">全部对话</DialogTitle>
          <DialogDescription className="sr-only">
            浏览并搜索全部历史对话
          </DialogDescription>
        </DialogHeader>
        <div className="px-6">
          <div className="relative">
            <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
            <input
              autoFocus
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="搜索对话…"
              className="w-full rounded-lg border border-border bg-background py-2.5 pl-9 pr-3 text-sm outline-none transition-colors focus:border-foreground/30"
            />
          </div>
        </div>
        <div className="min-h-0 flex-1 overflow-y-auto px-3 pb-4">
          {list.length === 0 ? (
            <div className="py-10 text-center text-sm text-muted-foreground">
              {query ? "没有匹配的对话" : "暂无对话"}
            </div>
          ) : (
            <div className="flex flex-col">
              {list.map((it) => (
                <button
                  key={it.key}
                  type="button"
                  onClick={() => onOpen(it.key)}
                  className={cn(
                    "flex items-center justify-between gap-4 rounded-lg px-3 py-3 text-left transition-colors hover:bg-muted/60",
                    activeKey === it.key && "bg-muted"
                  )}
                >
                  <span className="truncate text-sm font-medium text-foreground">
                    {it.label}
                  </span>
                  <span className="flex-shrink-0 text-xs text-muted-foreground">
                    {it.meta}
                  </span>
                </button>
              ))}
            </div>
          )}
        </div>
      </DialogContent>
    </Dialog>
  );
}

// Sidebar content component
function ChatSidebar({
  searchQuery,
  onOpenSearch,
  conversationItems,
  agentGroups,
  pinnedProjects,
  groupMode,
  onSetGroupMode,
  activityFilter,
  onSetActivityFilter,
  handleOpenAgents,
  isAgentsActive,
  onNewChatWithAgent,
  selectedSessionId,
  handleActiveChange,
  handleStartNewChat,
  handleOpenProjects,
  onOpenProject,
  isProjectsActive,
  handleOpenCustomize,
  isCustomizeActive,
  handleOpenArtifacts,
  isArtifactsActive,
  handleOpenScheduled,
  isScheduledActive,
  handleDeleteSession,
  handleRenameSession,
  handlePinSession,
  isLoadingSessions,
}: {
  searchQuery: string;
  setSearchQuery: (query: string) => void;
  onOpenSearch: () => void;
  conversationItems: ConversationItem[];
  agentGroups: AgentGroup[];
  pinnedProjects: ConversationItem[];
  groupMode: "agent" | "time" | "none";
  onSetGroupMode: (mode: "agent" | "time" | "none") => void;
  activityFilter: "all" | "7d" | "30d";
  onSetActivityFilter: (v: "all" | "7d" | "30d") => void;
  handleOpenAgents: () => void;
  isAgentsActive: boolean;
  onNewChatWithAgent: (agentUUID?: string) => void;
  selectedSessionId: string | null;
  handleActiveChange: (sessionId: string) => void;
  handleStartNewChat: () => void;
  handleOpenProjects: () => void;
  onOpenProject: (uuid: string) => void;
  isProjectsActive: boolean;
  handleOpenCustomize: () => void;
  isCustomizeActive: boolean;
  handleOpenArtifacts: () => void;
  isArtifactsActive: boolean;
  handleOpenScheduled: () => void;
  isScheduledActive: boolean;
  handleDeleteSession: (sessionId: string) => void;
  handleRenameSession: (sessionId: string, newTitle: string) => void;
  handlePinSession: (sessionId: string, isPinned: boolean) => void;
  isLoadingSessions: boolean;
}) {
  const { state, toggleSidebar } = useChatSidebar();
  const isCollapsed = state === "collapsed";
  const [viewAllOpen, setViewAllOpen] = useState(false);
  // Recents 区折叠(记忆)
  const [recentsCollapsed, setRecentsCollapsed] = useState(
    () => localStorage.getItem("agent-conv-recents-collapsed") === "1"
  );
  const onToggleRecentsCollapsed = () =>
    setRecentsCollapsed((v) => {
      localStorage.setItem("agent-conv-recents-collapsed", v ? "0" : "1");
      return !v;
    });
  const navigate = useNavigate();
  // 组织品牌（我的团队·品牌设置），未启用回落系统默认 BRAND
  const branding = useOrgBranding();
  // 左下角「我的」头像入口用：当前登录用户（头像/昵称）
  const user = useAuthStore((s) => s.user);

  // Groupable configuration for date-based grouping
  const groupableConfig = useMemo<GroupableConfig>(() => {
    return {
      sort: (a, b): number => {
        // Specific order for special time groups
        const dateOrder = ["Today", "Yesterday", "just now"];
        const aIndex = dateOrder.indexOf(a);
        const bIndex = dateOrder.indexOf(b);

        // Handle special time groups first
        if (aIndex !== -1 && bIndex !== -1) {
          return aIndex - bIndex; // Compare within our ordered list
        } else if (aIndex !== -1) {
          return -1; // a is in the list, b is not, so a comes first
        } else if (bIndex !== -1) {
          return 1; // b is in the list, a is not, so b comes first
        }

        // Handle weekday names (Monday, Tuesday, etc.)
        const weekdays = [
          "星期日",
          "星期一",
          "星期二",
          "星期三",
          "星期四",
          "星期五",
          "星期六",
        ];
        const aWeekdayIndex = weekdays.indexOf(a);
        const bWeekdayIndex = weekdays.indexOf(b);

        if (aWeekdayIndex !== -1 && bWeekdayIndex !== -1) {
          // Both are weekdays, we want most recent days first (reverse order)
          return aWeekdayIndex - bWeekdayIndex;
        } else if (aWeekdayIndex !== -1) {
          return -1; // Weekdays come before other dates
        } else if (bWeekdayIndex !== -1) {
          return 1; // Other dates come after weekdays
        }

        // For other date formats (like "May 5"), try to compare chronologically
        try {
          const dateA = new Date(a);
          const dateB = new Date(b);

          // If both are valid dates, compare them (newest first)
          if (!isNaN(dateA.getTime()) && !isNaN(dateB.getTime())) {
            return dateB.getTime() - dateA.getTime();
          }
        } catch {
          // Ignore parsing errors
        }

        // Fall back to string comparison
        return a.localeCompare(b) > 0 ? -1 : 1;
      },
      title: (group, { components: { GroupTitle } }) => (
        // 注意：GroupTitle(DefaultGroupTitle) 已带 px-2 py-1 text-xs，这里不要再叠加 padding，
        // 否则日期分组标题会比「Pinned」分组多缩进 8px，导致两者不对齐。
        <GroupTitle>
          <div className="flex items-center space-x-2">
            <Calendar className="h-3 w-3" />
            <span>{group}</span>
          </div>
        </GroupTitle>
      ),
    };
  }, []);

  return (
    <div className="h-full flex flex-col">
      <ChatSidebarHeader className="border-b border-border/50 flex-shrink-0 gap-2 p-2">
        {/* 顶部品牌行：组织品牌中文名(我的团队·品牌设置,回落系统默认) + 搜索图标 + 折叠侧边栏(类 Claude 网页版)。
            点击品牌名跳转智能体管理页。 */}
        <div className={cn("flex items-center", isCollapsed ? "justify-center" : "justify-between")}>
          {!isCollapsed && (
            <button
              type="button"
              onClick={() => navigate("/agent/list")}
              title="智能体管理"
              className="px-1 text-left font-serif text-xl font-semibold tracking-tight transition-colors hover:text-primary"
            >
              {branding.name}
            </button>
          )}
          <div className="flex items-center gap-0.5">
            {!isCollapsed && (
              <Button
                variant="ghost"
                size="icon"
                className="size-8 text-muted-foreground hover:text-foreground"
                title="搜索对话和项目 (⌘K)"
                onClick={onOpenSearch}
              >
                <Search className="h-4 w-4" />
              </Button>
            )}
            <Button
              variant="ghost"
              size="icon"
              className="size-8 text-muted-foreground hover:text-foreground"
              title={isCollapsed ? "展开侧边栏" : "折叠侧边栏"}
              onClick={toggleSidebar}
            >
              <PanelLeft className="h-4 w-4" />
            </Button>
          </div>
        </div>

        {/* 顶部快捷入口：新建对话 / 项目 / 自定义 / 造物。紧凑成一组(gap-0.5 + h-8 px-2)，
            padding 与字号与下方会话列表一行(px-2 py-1.5 / text-sm)对齐。 */}
        <div className={cn("flex flex-col gap-0.5", isCollapsed && "items-center")}>
          <Button
            variant="ghost"
            className={cn(
              "gap-2 text-foreground hover:bg-muted",
              isCollapsed ? "size-8 justify-center px-0" : "h-8 w-full justify-start px-2"
            )}
            title="新建对话（通用助手）"
            onClick={handleStartNewChat}
          >
            <Plus className="h-4 w-4 shrink-0" />
            {!isCollapsed && <span className="truncate">新建对话</span>}
          </Button>

          <Button
            variant="ghost"
            className={cn(
              "gap-2",
              isCollapsed ? "size-8 justify-center px-0" : "h-8 w-full justify-start px-2",
              isAgentsActive
                ? "bg-muted text-foreground font-medium"
                : "text-muted-foreground hover:text-foreground"
            )}
            title="智能体"
            onClick={handleOpenAgents}
          >
            <Bot className="h-4 w-4 shrink-0" />
            {!isCollapsed && <span className="truncate">智能体</span>}
          </Button>

          <Button
            variant="ghost"
            className={cn(
              "gap-2",
              isCollapsed ? "size-8 justify-center px-0" : "h-8 w-full justify-start px-2",
              isProjectsActive
                ? "bg-muted text-foreground font-medium"
                : "text-muted-foreground hover:text-foreground"
            )}
            title="多智能体项目"
            onClick={handleOpenProjects}
          >
            <Folder className="h-4 w-4 shrink-0" />
            {!isCollapsed && <span className="truncate">多智能体项目</span>}
          </Button>

          <Button
            variant="ghost"
            className={cn(
              "gap-2",
              isCollapsed ? "size-8 justify-center px-0" : "h-8 w-full justify-start px-2",
              isScheduledActive
                ? "bg-muted text-foreground font-medium"
                : "text-muted-foreground hover:text-foreground"
            )}
            title="定时任务"
            onClick={handleOpenScheduled}
          >
            <Clock className="h-4 w-4 shrink-0" />
            {!isCollapsed && <span className="truncate">定时任务</span>}
          </Button>

          <Button
            variant="ghost"
            className={cn(
              "gap-2",
              isCollapsed ? "size-8 justify-center px-0" : "h-8 w-full justify-start px-2",
              isCustomizeActive
                ? "bg-muted text-foreground font-medium"
                : "text-muted-foreground hover:text-foreground"
            )}
            title="自定义"
            onClick={handleOpenCustomize}
          >
            <Sliders className="h-4 w-4 shrink-0" />
            {!isCollapsed && <span className="truncate">自定义</span>}
          </Button>

          <Button
            variant="ghost"
            className={cn(
              "gap-2",
              isCollapsed ? "size-8 justify-center px-0" : "h-8 w-full justify-start px-2",
              isArtifactsActive
                ? "bg-muted text-foreground font-medium"
                : "text-muted-foreground hover:text-foreground"
            )}
            title="造物"
            onClick={handleOpenArtifacts}
          >
            <LayoutGrid className="h-4 w-4 shrink-0" />
            {!isCollapsed && <span className="truncate">造物</span>}
          </Button>
        </div>

      </ChatSidebarHeader>

      {/* 分组模式切换已挪进滚动区、置顶区之下（见下方），使置顶始终固定在最上、与视图无关。 */}

      <ChatSidebarContent className="flex-1 min-h-0">
        <div className="scrollbar-hover h-full px-2 pt-5 pb-2 overflow-y-auto">
          {/* 定时任务区(类 Claude Scheduled)：自包含组件(自己拉数据/导航/管理 Sheet) */}
          {!isCollapsed && <ScheduledTaskSection />}
          {isLoadingSessions ? (
            !isCollapsed && (
              <div className="space-y-1.5 px-1 py-1">
                {Array.from({ length: 7 }).map((_, i) => (
                  <Skeleton key={i} className="h-8 w-full rounded-md" />
                ))}
              </div>
            )
          ) : conversationItems.length === 0 && pinnedProjects.length === 0 ? (
            <div className="text-center py-4 text-sm text-muted-foreground">
              {!isCollapsed &&
                (searchQuery ? "没有匹配的对话" : "暂无对话，点击上方新建对话")}
            </div>
          ) : (
            !isCollapsed && (
              <>
                {/* 置顶区：固定在最上、与视图无关（跨「按智能体/按时间」）。复用 ConversationList
                    只喂置顶项 → 仅渲染「置顶」组，右键/重命名/取消置顶等能力自然复用。 */}
                {(pinnedProjects.length > 0 ||
                  conversationItems.some((it) => it.isPinned)) && (
                  <div className="mb-1">
                    <ConversationList
                      items={conversationItems.filter((it) => it.isPinned)}
                      pinnedProjects={pinnedProjects}
                      onOpenProject={onOpenProject}
                      activeKey={selectedSessionId || undefined}
                      onActiveChange={handleActiveChange}
                      onDelete={handleDeleteSession}
                      onRename={handleRenameSession}
                      onPin={handlePinSession}
                    />
                  </div>
                )}

                {/* Recents 头(类 Claude)：灰字标签(点击折叠) + 筛选弹层(分组/最近活跃/重置) */}
                {conversationItems.some((it) => !it.isPinned) && (
                  <div className="group/rec flex items-center justify-between px-2 pt-3 pb-1.5">
                    <button
                      type="button"
                      className="flex flex-1 items-center gap-1 text-left text-xs font-medium text-muted-foreground hover:text-foreground"
                      onClick={onToggleRecentsCollapsed}
                    >
                      <span>Recents</span>
                      <ChevronRight
                        className={cn(
                          "h-3 w-3 opacity-0 transition-transform group-hover/rec:opacity-100",
                          !recentsCollapsed && "rotate-90"
                        )}
                      />
                      {recentsCollapsed && (
                        <span className="text-[10px] font-normal text-muted-foreground/60">
                          {conversationItems.filter((it) => !it.isPinned).length}
                        </span>
                      )}
                    </button>
                    <DropdownMenu>
                      <DropdownMenuTrigger asChild>
                        <button
                          type="button"
                          className="rounded-md p-1 text-muted-foreground transition-colors hover:bg-foreground/[0.05] hover:text-foreground"
                          title="筛选与分组"
                        >
                          <Settings2 className="h-3.5 w-3.5" />
                        </button>
                      </DropdownMenuTrigger>
                      <DropdownMenuContent align="end" className="w-52">
                        <DropdownMenuSub>
                          <DropdownMenuSubTrigger className="gap-2 text-sm">
                            <span className="flex-1">分组</span>
                            <span className="text-xs text-muted-foreground">
                              {groupMode === "agent" ? "按智能体" : groupMode === "time" ? "按日期" : "无"}
                            </span>
                          </DropdownMenuSubTrigger>
                          <DropdownMenuPortal>
                            <DropdownMenuSubContent className="w-36">
                              {([["agent", "按智能体"], ["time", "按日期"], ["none", "无"]] as const).map(([v, label]) => (
                                <DropdownMenuItem key={v} className="gap-2 text-sm" onSelect={() => onSetGroupMode(v)}>
                                  <span className="flex-1">{label}</span>
                                  {groupMode === v && <Check className="h-3.5 w-3.5 text-primary" />}
                                </DropdownMenuItem>
                              ))}
                            </DropdownMenuSubContent>
                          </DropdownMenuPortal>
                        </DropdownMenuSub>
                        <DropdownMenuSub>
                          <DropdownMenuSubTrigger className="gap-2 text-sm">
                            <span className="flex-1">最近活跃</span>
                            <span className="text-xs text-muted-foreground">
                              {activityFilter === "all" ? "全部" : activityFilter === "7d" ? "近7天" : "近30天"}
                            </span>
                          </DropdownMenuSubTrigger>
                          <DropdownMenuPortal>
                            <DropdownMenuSubContent className="w-32">
                              {([["all", "全部"], ["7d", "近7天"], ["30d", "近30天"]] as const).map(([v, label]) => (
                                <DropdownMenuItem key={v} className="gap-2 text-sm" onSelect={() => onSetActivityFilter(v)}>
                                  <span className="flex-1">{label}</span>
                                  {activityFilter === v && <Check className="h-3.5 w-3.5 text-primary" />}
                                </DropdownMenuItem>
                              ))}
                            </DropdownMenuSubContent>
                          </DropdownMenuPortal>
                        </DropdownMenuSub>
                        <DropdownMenuSeparator />
                        <DropdownMenuItem
                          className="text-sm"
                          onSelect={() => {
                            onSetGroupMode("agent");
                            onSetActivityFilter("all");
                          }}
                        >
                          重置默认
                        </DropdownMenuItem>
                      </DropdownMenuContent>
                    </DropdownMenu>
                  </div>
                )}

                {/* 主列表（不含置顶）。两种视图行间距统一为 p-2 + space-y-0.5。Recents 折叠时隐藏。 */}
                {recentsCollapsed ? null : groupMode === "none" ? (
                  <ConversationList
                    items={conversationItems.map((it) => ({ ...it, group: "__flat__" }))}
                    pinnedProjects={pinnedProjects}
                    onOpenProject={onOpenProject}
                    activeKey={selectedSessionId || undefined}
                    onActiveChange={handleActiveChange}
                    onDelete={handleDeleteSession}
                    onRename={handleRenameSession}
                    onPin={handlePinSession}
                    groupable={{ sort: () => 0, title: () => null }}
                    hidePinned
                  />
                ) : groupMode === "agent" ? (
                  <AgentConversationTree
                    groups={agentGroups}
                    pinnedProjects={pinnedProjects}
                    onOpenProject={onOpenProject}
                    activeKey={selectedSessionId || undefined}
                    searchActive={!!searchQuery.trim()}
                    onActiveChange={handleActiveChange}
                    onNewChat={onNewChatWithAgent}
                    onDelete={handleDeleteSession}
                    onRename={handleRenameSession}
                    onPin={handlePinSession}
                    hidePinned
                  />
                ) : (
                  <ConversationList
                    items={conversationItems}
                    pinnedProjects={pinnedProjects}
                    onOpenProject={onOpenProject}
                    activeKey={selectedSessionId || undefined}
                    onActiveChange={handleActiveChange}
                    onDelete={handleDeleteSession}
                    onRename={handleRenameSession}
                    onPin={handlePinSession}
                    groupable={groupableConfig}
                    hidePinned
                  />
                )}

                {/* 查看全部：仿 Claude「View all」——打开全屏可搜索的全部对话列表 */}
                {!recentsCollapsed && conversationItems.some((it) => !it.isPinned) && (
                  <button
                    type="button"
                    onClick={() => setViewAllOpen(true)}
                    className="mt-1 w-full rounded-md px-2 py-1.5 text-left text-xs text-muted-foreground transition-colors hover:bg-muted/60 hover:text-foreground"
                  >
                    查看全部
                  </button>
                )}
              </>
            )
          )}
        </div>
      </ChatSidebarContent>

      {/* 左下角「我的」：个人中心入口（复用管理后台「个人资料」的 /person），
          参考 Gemini / Kimi 把账户类入口固定在侧栏底部，而不是悬浮在内容区上。 */}
      <ChatSidebarFooter className="border-t border-border/50">
        <button
          type="button"
          title="个人中心"
          onClick={() => navigate("/person")}
          className={cn(
            "flex w-full items-center gap-2 rounded-md text-sm text-muted-foreground transition-colors hover:bg-muted hover:text-foreground",
            isCollapsed ? "justify-center p-1.5" : "px-2 py-1.5"
          )}
        >
          <Avatar className="h-6 w-6">
            <AvatarImage src={user?.headerImg} alt={user?.nickName || user?.userName || "我的"} />
            <AvatarFallback className="text-[10px]">
              {(user?.nickName || user?.userName || "我").slice(0, 1).toUpperCase()}
            </AvatarFallback>
          </Avatar>
          {!isCollapsed && <span className="truncate">我的</span>}
        </button>
      </ChatSidebarFooter>

      {/* 全部对话浮层（Claude 式 Chats 页）：标题 + 搜索 + 全量列表，点击即打开会话 */}
      <AllConversationsDialog
        open={viewAllOpen}
        onOpenChange={setViewAllOpen}
        items={conversationItems}
        activeKey={selectedSessionId || undefined}
        onOpen={(key) => {
          handleActiveChange(key);
          setViewAllOpen(false);
        }}
      />

    </div>
  );
}

export function ChatPage() {
  const [searchQuery, setSearchQuery] = useState("");
  const [selectedSessionId, setSelectedSessionId] = useState<string | null>(
    null
  );
  const [isStartChatModalOpen, setIsStartChatModalOpen] = useState(false);
  const [searchOpen, setSearchOpen] = useState(false);
  const [deleteConfirmDialog, setDeleteConfirmDialog] = useState<{
    open: boolean;
    sessionId: string | null;
    sessionTitle: string | null;
  }>({
    open: false,
    sessionId: null,
    sessionTitle: null,
  });
  const navigate = useNavigate();
  const location = useLocation();

  // 获取URL查询参数（支持sessionId、agentUUID、isNew等参数）
  const queryParams = new URLSearchParams(location.search);
  const sessionId = queryParams.get("sessionId");
  // 新建对话路由用 ?new=true，不再把「通用助手」的占位 UUID 暴露在地址栏(很丑)。
  // 仍兼容旧的 ?agentUUID=xxx&isNew=true(指定具体 agent 新建时)。
  const agentUUID = queryParams.get("agentUUID");
  // ?skillName=<urlencoded> 落地页点技能卡进来：新对话预挂该技能（等价于进去手打 /技能名）。
  const skillNameParam = queryParams.get("skillName");
  const isNew =
    queryParams.get("isNew") === "true" || queryParams.get("new") === "true";
  // ?msg=<urlencoded> 新对话的首条消息：让业务插件能直接把用户带进「某个 agent + 一句开场」，
  // 不必各自再造一个对话页（业务插件的深链入口就是这么进来的）。
  const initialMsgParam = queryParams.get("msg");
  // 站内业务插件优先通过路由 state 传首条消息，避免事项原文进入浏览器历史和网关日志。
  // ?msg= 仅保留给无法传 state 的外部深链兼容。
  const initialMsgState =
    typeof (location.state as { initialMessage?: unknown } | null)?.initialMessage === "string"
      ? ((location.state as { initialMessage: string }).initialMessage || "")
      : "";

  const queryClient = useQueryClient();

  // hub 主区视图（类 Claude 单页）：chat 聊天 / projects 项目网格 / project-detail 项目详情。
  // 项目不再是独立后台页，全部收进对话中心内页切换。
  // ?view=scheduled 深链：让工作台等业务插件能直达「定时任务」视图
  const [mainView, setMainView] = useState<
    "chat" | "agents" | "projects" | "project-detail" | "customize" | "artifacts" | "scheduled"
  >(queryParams.get("view") === "scheduled" ? "scheduled" : "chat");
  const [activeProjectUuid, setActiveProjectUuid] = useState<string | null>(null);
  // 项目内「开始新对话」带来的首条消息，进入会话后透传给 ChatContent 自动发送一次
  const [pendingInitialMessage, setPendingInitialMessage] = useState<string>("");

  const { data: sessionsData, isLoading: isLoadingSessions } = useQuery({
    queryKey: ["agentSessions", { page: 1, pageSize: 1000 }],
    queryFn: () => getAgentSessionList({ page: 1, pageSize: 1000 }),
    staleTime: 1000 * 60 * 2,
    select: (data) => {
      return data.list;
    },
  });
  const sessions = sessionsData;

  // Cmd/Ctrl+K 打开会话搜索命令面板
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        setSearchOpen((v) => !v);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  // 通用助手：新对话不选 agent 时的默认兜底（type-first，上来即可打字）
  const { data: defaultAgent } = useQuery({
    queryKey: ["defaultAgent"],
    queryFn: getDefaultAgent,
    staleTime: 1000 * 60 * 10,
    retry: false,
  });

  // 全部 agent：用于「按智能体」分组时解析每个会话所属 agent 的名称/头像。
  const { data: agentsListData } = useQuery({
    queryKey: ["agents", { page: 1, pageSize: 100 }],
    queryFn: () => getAgentList({ page: 1, pageSize: 100 }),
    staleTime: 1000 * 60 * 5,
  });
  const agents = agentsListData?.list;

  // 全部项目：用于把「通过项目进来的会话」按项目名分组 + 侧栏「置顶」区展示置顶的项目。
  // queryKey 与项目页/详情页保持同一前缀 ['agentProjectList']，这样 pin/改名/归档/删除项目时
  // 它们 invalidate(['agentProjectList']) 会一并刷新本查询 → 侧栏置顶区即时更新。
  const { data: projectListData } = useQuery({
    queryKey: ["agentProjectList", { page: 1, pageSize: 100 }],
    queryFn: () => getProjectList({ page: 1, pageSize: 100 }),
    staleTime: 1000 * 60 * 5,
  });
  // projectID(number) -> { name, uuid }
  const projectMap = useMemo(() => {
    const m = new Map<number, { name: string; uuid: string }>();
    (projectListData?.list ?? []).forEach((p) => {
      m.set(p.ID, { name: p.name, uuid: p.uuid });
    });
    return m;
  }, [projectListData]);

  // 置顶的项目：作为「project」类型条目放进侧栏置顶区(带文件夹图标，点击进项目详情)，与置顶会话并列。
  const pinnedProjectItems = useMemo<ConversationItem[]>(() => {
    return (projectListData?.list ?? [])
      .filter((p) => p.isPinned)
      .map((p) => ({
        key: `project:${p.uuid}`,
        label: stripProjectIcon(p.name) || p.name || "未命名项目",
        timestamp: 0,
        group: "Pinned",
        meta: "",
        isPinned: true,
        kind: "project" as const,
        projectUuid: p.uuid,
      }));
  }, [projectListData]);

  // 侧边栏会话分组模式：agent=按智能体(文件夹树，默认) / time=按日期分组 / none=扁平列表。记忆到 localStorage。
  const [groupMode, setGroupMode] = useState<"agent" | "time" | "none">(() => {
    try {
      return (localStorage.getItem("agent-conv-group-mode") as "agent" | "time" | "none") || "agent";
    } catch {
      return "agent";
    }
  });
  const handleSetGroupMode = useCallback((mode: "agent" | "time" | "none") => {
    setGroupMode(mode);
    try {
      localStorage.setItem("agent-conv-group-mode", mode);
    } catch {
      /* ignore */
    }
  }, []);

  // 最近活跃过滤(类 Claude Last activity)：all=全部 / 7d / 30d。记忆到 localStorage；不影响置顶。
  const [activityFilter, setActivityFilter] = useState<"all" | "7d" | "30d">(() => {
    try {
      return (localStorage.getItem("agent-conv-activity") as "all" | "7d" | "30d") || "all";
    } catch {
      return "all";
    }
  });
  const handleSetActivityFilter = useCallback((v: "all" | "7d" | "30d") => {
    setActivityFilter(v);
    try {
      localStorage.setItem("agent-conv-activity", v);
    } catch { /* ignore */ }
  }, []);
  const activityCutoff = useMemo(() => {
    if (activityFilter === "7d") return Date.now() - 7 * 86400_000;
    if (activityFilter === "30d") return Date.now() - 30 * 86400_000;
    return 0;
  }, [activityFilter]);

  // 新建对话实际使用的 agent：URL 指定了就用它，否则用「通用助手」(默认兜底)。
  // 这样地址栏只需 ?new=true，不暴露占位 UUID。
  const newChatAgentUUID = agentUUID || defaultAgent?.uuid || null;

  // 当前激活会话：以 URL 的 ?sessionId 为权威，selectedSessionId(异步 state)只作兜底。
  // 关键：新对话首条消息「内部创建会话」时会 navigate(?sessionId=X)；若渲染条件依赖滞后的
  // selectedSessionId，会出现「URL 已是 ?sessionId(isNew=false) 但 state 仍为 null」的瞬态，
  // 渲染条件判 false → 闪 EmptyState → ChatContent 卸载 → 流被杀、ChatInput 的会话 ref 被重置，
  // 导致后续每条消息都带空 sessionID → 后端每次新建会话(消息互不连续)。直接读 URL 即可消除该竞态。
  const activeSessionId = sessionId || selectedSessionId;

  // Delete session mutation
  const deleteSessionMutation = useMutation({
    mutationFn: (sessionId: string) => {
      return deleteAgentSession({ sessionID: sessionId });
    },
    onSuccess: (_, sessionId) => {
      toast.success("会话已删除");
      // If the deleted session was selected, clear the selection
      if (selectedSessionId === sessionId) {
        setSelectedSessionId(null);
        navigate("/agent/conversations");
      }
      // Refresh the sessions list
      queryClient.invalidateQueries({ queryKey: ["agentSessions"] });
    },
    onError: (error) => {
      toast.error(`删除会话失败: ${error.message}`);
    },
  });

  // Rename session mutation
  const renameSessionMutation = useMutation({
    mutationFn: ({ sessionId, newTitle }: { sessionId: string; newTitle: string }) => {
      return updateAgentSession({
        sessionID: sessionId,
        title: newTitle,
      });
    },
    onSuccess: () => {
      toast.success("会话已重命名");
      // Refresh the sessions list
      queryClient.invalidateQueries({ queryKey: ["agentSessions"] });
    },
    onError: (error) => {
      toast.error(`重命名会话失败: ${error.message}`);
    },
  });

  // Pin / unpin session mutation
  const pinSessionMutation = useMutation({
    mutationFn: ({ sessionId, isPinned }: { sessionId: string; isPinned: boolean }) => {
      return updateAgentSession({
        sessionID: sessionId,
        isPinned,
      });
    },
    onSuccess: (_, { isPinned }) => {
      toast.success(isPinned ? "会话已固定" : "已取消固定");
      queryClient.invalidateQueries({ queryKey: ["agentSessions"] });
    },
    onError: (error) => {
      toast.error(`操作失败: ${error.message}`);
    },
  });


  useEffect(() => {
    if (sessionId) {
      // URL 里有 sessionId
      setSelectedSessionId(sessionId);
      setMainView("chat");
    } else {
      // 无 sessionId(新对话/空状态)：保持 selectedSessionId 为 null。
      // ChatContent 内部的 prevSessionIdProp effect 会在 sessionId 由真值→null 时
      // 重置 internalSessionId，从而清空消息、开一个干净的新对话。
      setSelectedSessionId(null);
    }
  }, [sessionId, agentUUID, isNew]);

  // Transform agent sessions to Conversations format.
  // Pinned sessions carry `isPinned` so ConversationList renders them in the
  // dedicated "已固定" group above the time-grouped "最近" sessions.
  const conversationItems = useMemo<ConversationItem[]>(() => {
    if (!sessions) return []; // Return empty array if sessions is undefined

    // 项目对话也要出现在左侧主侧栏（用户要求）：不再过滤项目会话。
    // 无标题会话也展示(label 兜底「未命名会话」)：标题生成依赖快速模型，一旦失败
    // 会话被隐藏就等于"聊天记录消失"(2026-08-05 事故)。正常链路后端已有标题兜底，
    // 这里能看到「未命名会话」本身就是异常信号，不该藏。
    // Sort sessions by UpdatedAt in descending order (newest first).
    // Create a shallow copy before sorting to avoid mutating the original array.
    const sortedSessions = [...sessions].sort((a, b) => {
      // 未读优先（理由同分组视图：后台跑完不会更新时间戳，光按时间排会越沉越深）
      if (!!a.hasUnread !== !!b.hasUnread) return a.hasUnread ? -1 : 1;
      const timeA = a.UpdatedAt ? new Date(a.UpdatedAt).getTime() : 0;
      const timeB = b.UpdatedAt ? new Date(b.UpdatedAt).getTime() : 0;
      return timeB - timeA; // Descending order
    });

    const keyword = searchQuery.trim().toLowerCase();

    return sortedSessions
      .filter((session) => {
        if (keyword && !(session.title || "").toLowerCase().includes(keyword)) return false;
        // 最近活跃过滤(置顶豁免)
        if (activityCutoff > 0 && !session.isPinned) {
          const ts = session.UpdatedAt ? new Date(session.UpdatedAt).getTime() : 0;
          if (ts < activityCutoff) return false;
        }
        return true;
      })
      .map((session) => {
        const timestamp = session.UpdatedAt
          ? new Date(session.UpdatedAt).getTime()
          : Date.now();

        return {
          key: session.sessionID || "",
          label: session.title || "未命名会话",
          timestamp,
          group: getDateGroup(timestamp),
          meta: displayTime(timestamp),
          isPinned: !!session.isPinned,
          hasUnread: !!session.hasUnread,
        };
      });
  }, [sessions, searchQuery, activityCutoff]);

  // 「按智能体」分组：每个 agent 一个文件夹，通用对话置顶，其余按最近活跃排序。
  // 组内固定项在前、再按更新时间倒序；空 agent（无会话）不展示——新建走「选其它助手」入口。
  const agentGroups = useMemo<AgentGroup[]>(() => {
    if (!sessions) return [];
    const keyword = searchQuery.trim().toLowerCase();
    const defUuid = defaultAgent?.uuid ?? null;

    // agentUUID -> 显示名（分组头只展示名称，不再展示头像）
    const agentName = new Map<string, string>();
    (agents ?? []).forEach((a) => {
      if (a.uuid) agentName.set(a.uuid, a.name ?? "智能体");
    });

    // 无标题会话也参与分组(label 兜底「未命名会话」)，理由同上方扁平列表：
    // 隐藏无标题会话会让标题生成失败的会话看起来"消失"。
    const allSessions = sessions;
    const buckets = new Map<string, { items: ConversationItem[]; sample: typeof allSessions[number] }>();
    for (const s of allSessions) {
      if (keyword && !(s.title || "").toLowerCase().includes(keyword)) continue;
      if (activityCutoff > 0 && !s.isPinned) {
        const ts0 = s.UpdatedAt ? new Date(s.UpdatedAt).getTime() : 0;
        if (ts0 < activityCutoff) continue;
      }
      // 通过项目进来的会话（有 projectID）按「项目」分桶（项目名作分组名），
      // 不再因 agentUUID=默认助手而落到「通用对话」。其余按 agent 分桶。
      const bucketKey =
        s.projectID != null ? `project:${s.projectID}` : s.agentUUID || "unknown";
      const timestamp = s.UpdatedAt ? new Date(s.UpdatedAt).getTime() : Date.now();
      const item: ConversationItem = {
        key: s.sessionID || "",
        label: s.title || "未命名会话",
        timestamp,
        group: "",
        meta: displayTime(timestamp),
        isPinned: !!s.isPinned,
        hasUnread: !!s.hasUnread,
      };
      const bucket = buckets.get(bucketKey);
      if (bucket) bucket.items.push(item);
      else buckets.set(bucketKey, { items: [item], sample: s });
    }

    const groups: AgentGroup[] = [];
    buckets.forEach(({ items, sample }, key) => {
      items.sort((a, b) => {
        if (!!a.isPinned !== !!b.isPinned) return a.isPinned ? -1 : 1;
        // 未读优先：后台任务跑完的会话浮到组内靠前。
        // 用户切走干别的时，这条会话的时间戳并不会更新（它只是在后台跑），
        // 光按时间排的话，跑完那条反而越沉越深——正好和"提醒你回来看"的目的相反。
        if (!!a.hasUnread !== !!b.hasUnread) return a.hasUnread ? -1 : 1;
        return b.timestamp - a.timestamp;
      });
      if (key.startsWith("project:")) {
        // 项目分组：用项目名（去掉作为 logo 的 emoji 前缀）；分组的 agentUUID 编码成 project:{uuid}，
        // 供分组头「+ 新建」识别为「在该项目下开聊」。
        const proj = sample.projectID != null ? projectMap.get(sample.projectID) : undefined;
        groups.push({
          agentUUID: proj ? `project:${proj.uuid}` : key,
          name: stripProjectIcon(proj?.name) || "项目对话",
          isDefault: false,
          items,
        });
        return;
      }
      const isDefault = !!defUuid && key === defUuid;
      const name = isDefault
        ? "通用对话"
        : agentName.get(key) ?? sample.agent?.name ?? "智能体";
      groups.push({ agentUUID: key, name, isDefault, items });
    });

    groups.sort((a, b) => {
      if (!!a.isDefault !== !!b.isDefault) return a.isDefault ? -1 : 1;
      // 组内有未读的分组整体上浮：分组默认折叠，不提上来的话用户根本看不见里面那个点
      const au = a.items.some((i) => i.hasUnread);
      const bu = b.items.some((i) => i.hasUnread);
      if (au !== bu) return au ? -1 : 1;
      const at = a.items.reduce((m, i) => Math.max(m, i.timestamp), 0);
      const bt = b.items.reduce((m, i) => Math.max(m, i.timestamp), 0);
      return bt - at;
    });
    return groups;
  }, [sessions, agents, defaultAgent, searchQuery, projectMap, activityCutoff]);

  // 浏览器标签标题：随当前视图/对话变化，便于区分多个独立窗口
  useEffect(() => {
    const base = "对话中心";
    let title = base;
    if (mainView === "customize") {
      title = `自定义 · ${base}`;
    } else if (mainView === "projects" || mainView === "project-detail") {
      title = `项目 · ${base}`;
    } else if (selectedSessionId) {
      const s = sessions?.find((x) => x.sessionID === selectedSessionId);
      title = `${s?.title?.trim() || "对话"} · ${base}`;
    } else {
      title = `新对话 · ${base}`;
    }
    document.title = title;
  }, [mainView, selectedSessionId, sessions]);

  const handleActiveChange = (sessionId: string) => {
    setPendingInitialMessage(""); // 进入已有会话不自动发送
    setSelectedSessionId(sessionId);
    setMainView("chat");
    navigate(`/agent/conversations?sessionId=${sessionId}`);
  };

  // 新建对话：type-first —— 直接进通用助手的新对话，上来就能打字（类 Claude）
  const handleStartNewChat = () => {
    setMainView("chat");
    if (defaultAgent?.uuid) {
      // 地址栏只放 ?new=true，不暴露通用助手占位 UUID。
      // selectedSessionId 置 null → ChatContent 的 sessionId prop 由真值→null，
      // 其内部 prevSessionIdProp effect 重置 internalSessionId → 清空消息、干净的新对话。
      setSelectedSessionId(null);
      navigate(`/agent/conversations?new=true`);
    } else {
      // 通用助手没就绪（例如未配置默认对话模型），退回到选择助手
      setIsStartChatModalOpen(true);
    }
  };

  // 在指定 Agent 下新建对话（分组头的 + 按钮）：type-first，地址栏带 ?agentUUID 让 ChatContent
  // 用该 agent 起新对话；传 undefined(通用对话分组) 时退回 handleStartNewChat(不暴露占位 UUID)。
  const handleNewChatWithAgent = useCallback(
    (uuid?: string) => {
      if (!uuid) {
        handleStartNewChat();
        return;
      }
      // 项目分组的「+ 新建」：agentUUID 被编码成 project:{uuid}，直接在该项目下开新对话
      // （host=组长 + 团队专家），与智能体「+ 新建」对齐；项目配置仍可点项目名进详情。
      if (uuid.startsWith("project:")) {
        const puuid = uuid.slice("project:".length);
        const proj = (projectListData?.list ?? []).find((p) => p.uuid === puuid);
        if (proj?.ID) {
          createAgentSession({ projectID: proj.ID })
            .then((res) => {
              if (res?.sessionID) {
                setMainView("chat");
                setSelectedSessionId(res.sessionID);
                navigate(`/agent/conversations?sessionId=${res.sessionID}`);
                queryClient.invalidateQueries({ queryKey: ["agentSessions"] });
              }
            })
            .catch((e) =>
              toast.error(`新建项目对话失败: ${e instanceof Error ? e.message : "未知错误"}`)
            );
          return;
        }
        // 兜底：项目列表里没找到，退回项目详情
        setActiveProjectUuid(puuid);
        setMainView("project-detail");
        return;
      }
      setMainView("chat");
      setSelectedSessionId(null);
      navigate(`/agent/conversations?agentUUID=${uuid}&new=true`);
    },
    // handleStartNewChat 是稳定的内联函数（每次渲染重建但逻辑一致），此处不纳入依赖
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [navigate, projectListData, queryClient]
  );

  // 内页逻辑：切到项目网格视图（不再跳转后台 /agent/projects）
  const handleOpenProjects = useCallback(() => {
    setActiveProjectUuid(null);
    setMainView("projects");
  }, []);

  // 打开某个项目详情（hub 内页）
  const handleOpenProject = useCallback((uuid: string) => {
    setActiveProjectUuid(uuid);
    setMainView("project-detail");
  }, []);

  // 切到自定义视图（技能/连接器）
  const handleOpenCustomize = useCallback(() => {
    setMainView("customize");
  }, []);

  // 切到 Artifacts 画廊视图（我的产物，类 Claude Artifacts）
  const handleOpenArtifacts = useCallback(() => {
    setMainView("artifacts");
  }, []);

  // 切到定时任务全页（类 Claude Scheduled）
  const handleOpenScheduled = useCallback(() => {
    setMainView("scheduled");
  }, []);

  // 切到智能体选择视图（内嵌卡片网格，点卡片用该智能体开新对话）
  const handleOpenAgents = useCallback(() => {
    setMainView("agents");
  }, []);

  // AI 引导式创建定时任务(类 Claude「Create with Claude」)：
  // 进默认助手新对话并自动发送 kickoff，模型用提问卡片逐步问 → create_scheduled_task 工具落库。
  const handleCreateTaskWithAI = useCallback(
    (kickoff: string) => {
      setPendingInitialMessage(kickoff);
      setSelectedSessionId(null);
      setMainView("chat");
      navigate(`/agent/conversations?new=true`);
    },
    [navigate]
  );

  // 从画廊「在对话中打开」：跳到来源会话并打开该 artifact 面板
  const handleOpenArtifactInChat = useCallback(
    (sid: string, artifactId: string) => {
      setSelectedSessionId(sid);
      setMainView("chat");
      navigate(`/agent/conversations?sessionId=${sid}`);
      // 等会话与 artifacts hydrate 后再定位面板
      setTimeout(() => {
        const store = useArtifactStore.getState();
        store.setCurrentSession(sid);
        store.openArtifact(artifactId);
      }, 600);
    },
    [navigate]
  );

  // ?isNew=true 必须能强制开新对话，哪怕是从站内其它页面跳进来的。
  // 背景：activeSessionId = URL 的 sessionId || 组件内的 selectedSessionId。SPA 内跳转不会重挂本组件，
  // selectedSessionId 还留着上一个会话，于是「带 isNew 的深链」会被残留状态盖掉、直接落回旧会话
  // （业务插件带参跳进来就撞了这个）。这里显式清掉。
  useEffect(() => {
    if (isNew && !sessionId) setSelectedSessionId(null);
  }, [isNew, sessionId]);

  // 业务插件带进来的开场消息：只在「新对话」时消费一次。站内 state 消费后清空；
  // 外部 ?msg= 兼容参数消费后从地址栏抹掉，避免刷新或前进后退又发一遍。
  const msgBootedRef = React.useRef(false);
  useEffect(() => {
    if (msgBootedRef.current) return;
    const text = (initialMsgState || initialMsgParam || "").trim();
    if (!text || !isNew) return;
    msgBootedRef.current = true;
    setPendingInitialMessage(text);
    const next = new URLSearchParams(location.search);
    next.delete("msg");
    const search = next.toString();
    navigate(
      { pathname: location.pathname, search: search ? `?${search}` : "" },
      { replace: true, state: null }
    );
  }, [initialMsgParam, initialMsgState, isNew, location.pathname, location.search, navigate]);

  // 从项目内进入某个会话：切回聊天视图；带 initialMessage 时进入后自动发首条
  const handleEnterSessionFromProject = useCallback(
    (sid: string, initialMessage?: string) => {
      setPendingInitialMessage(initialMessage?.trim() || "");
      setSelectedSessionId(sid);
      setMainView("chat");
      navigate(`/agent/conversations?sessionId=${sid}`);
      queryClient.invalidateQueries({ queryKey: ["agentSessions"] });
    },
    [navigate, queryClient]
  );

  const handleSessionCreated = useCallback(
    (newSessionId: string) => {
      // 新对话「内部创建会话」(流式中触发)：同步 selectedSessionId + URL(?sessionId=)。
      // 不重挂 ChatContent —— 同一个实例 sessionId prop 由 null→id，internalSessionId 同步，
      // 正在流式的输入框/停止按钮得以保留，后续消息也续在同一会话里。
      setSelectedSessionId(newSessionId);
      setMainView("chat");
      navigate(`/agent/conversations?sessionId=${newSessionId}`, { replace: true });
      queryClient.invalidateQueries({ queryKey: ["agentSessions"] });
    },
    [navigate, queryClient]
  );

  const handleDeleteSession = useCallback((sessionId: string) => {
    // Find the session to get its title for the confirmation dialog
    const session = sessions?.find(s => s.sessionID === sessionId);
    const sessionTitle = session?.title || `Agent ${session?.agentUUID || "Unknown"}`;

    setDeleteConfirmDialog({
      open: true,
      sessionId,
      sessionTitle,
    });
  }, [sessions]);

  const confirmDeleteSession = useCallback(() => {
    if (deleteConfirmDialog.sessionId) {
      deleteSessionMutation.mutate(deleteConfirmDialog.sessionId);
      setDeleteConfirmDialog({ open: false, sessionId: null, sessionTitle: null });
    }
  }, [deleteConfirmDialog.sessionId, deleteSessionMutation]);

  const handleRenameSession = useCallback((sessionId: string, newTitle: string) => {
    renameSessionMutation.mutate({ sessionId, newTitle });
  }, [renameSessionMutation]);

  const handlePinSession = useCallback((sessionId: string, isPinned: boolean) => {
    pinSessionMutation.mutate({ sessionId, isPinned });
  }, [pinSessionMutation]);

  return (
    <div className="h-[100dvh] relative chat-page">
      {mainView === "customize" ? (
        // 自定义：全屏独占（隐藏对话侧栏，类 Claude 的 Customize 独立页）
        <CustomizeView onBack={() => setMainView("chat")} />
      ) : (
      <ChatSidebarProvider>
        <div
          className="flex h-[100dvh] w-full bg-muted/80 text-foreground"
          style={{ "--sidebar-width": "18rem" } as React.CSSProperties}
        >
          <ChatSidebarComponent collapsible="icon" className="rounded-rb-lg">
            <ChatSidebar
              searchQuery={searchQuery}
              setSearchQuery={setSearchQuery}
              onOpenSearch={() => setSearchOpen(true)}
              conversationItems={conversationItems}
              agentGroups={agentGroups}
              pinnedProjects={pinnedProjectItems}
              groupMode={groupMode}
              onSetGroupMode={handleSetGroupMode}
              activityFilter={activityFilter}
              onSetActivityFilter={handleSetActivityFilter}
              handleOpenAgents={handleOpenAgents}
              isAgentsActive={mainView === "agents"}
              selectedSessionId={selectedSessionId}
              handleActiveChange={handleActiveChange}
              handleStartNewChat={handleStartNewChat}
              onNewChatWithAgent={handleNewChatWithAgent}
              handleOpenProjects={handleOpenProjects}
              onOpenProject={handleOpenProject}
              isProjectsActive={mainView === "projects" || mainView === "project-detail"}
              handleOpenCustomize={handleOpenCustomize}
              isCustomizeActive={false}
              handleOpenArtifacts={handleOpenArtifacts}
              isArtifactsActive={mainView === "artifacts"}
              handleOpenScheduled={handleOpenScheduled}
              isScheduledActive={mainView === "scheduled"}
              handleDeleteSession={handleDeleteSession}
              handleRenameSession={handleRenameSession}
              handlePinSession={handlePinSession}
              isLoadingSessions={isLoadingSessions}
            />
          </ChatSidebarComponent>

          <ChatSidebarInset className="flex flex-col">
            {mainView === "agents" ? (
              <AgentsView onSelectAgent={handleNewChatWithAgent} />
            ) : mainView === "scheduled" ? (
              <ScheduledTasksView onCreateWithAI={handleCreateTaskWithAI} />
            ) : mainView === "artifacts" ? (
              <ArtifactsView onOpenInChat={handleOpenArtifactInChat} />
            ) : mainView === "projects" ? (
              <ProjectsView onOpenProject={handleOpenProject} />
            ) : mainView === "project-detail" && activeProjectUuid ? (
              <ProjectDetailView
                uuid={activeProjectUuid}
                onBack={handleOpenProjects}
                onEnterSession={handleEnterSessionFromProject}
              />
            ) : activeSessionId || newChatAgentUUID ? (
              // 已有会话 与 新对话 共用同一个 ChatContent 实例(不靠 key 重挂)：
              // session 身份的切换/重置统一由 ChatContent 内部 prevSessionIdProp effect 处理——
              // sessionId 真值→null 清空开新对话，null→id 续在同一实例(流式/停止按钮保留)。
              // 用 activeSessionId(URL 权威)避免会话创建瞬态卸载(见上方注释)。
              // 无会话时只要有默认助手就直接进新对话落地页(类 Claude)，不再要求 ?new；
              // EmptyState 仅在「连默认助手都没有」时兜底。
              <ChatContent
                sessionId={activeSessionId}
                agentUUID={activeSessionId ? undefined : newChatAgentUUID ?? undefined}
                isNew={!activeSessionId}
                initialSkillNames={
                  !activeSessionId && skillNameParam ? [skillNameParam] : undefined
                }
                initialMessage={pendingInitialMessage}
                onInitialMessageSent={() => setPendingInitialMessage("")}
                onSessionCreated={handleSessionCreated}
                showWorkbench
              />
            ) : (
              <EmptyState onStartNewChat={handleStartNewChat} />
            )}
          </ChatSidebarInset>

          <StartChatModal
            open={isStartChatModalOpen}
            onOpenChange={setIsStartChatModalOpen}
            onSessionCreated={handleSessionCreated}
          />

          {/* 会话搜索命令面板 */}
          <SessionSearchDialog
            open={searchOpen}
            onOpenChange={setSearchOpen}
            sessions={sessions}
            onSelect={(sid) => {
              setSearchOpen(false);
              handleActiveChange(sid);
            }}
          />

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
                  onClick={() => setDeleteConfirmDialog({ open: false, sessionId: null, sessionTitle: null })}
                >
                  取消
                </Button>
                <Button
                  variant="destructive"
                  onClick={confirmDeleteSession}
                  disabled={deleteSessionMutation.isPending}
                >
                  {deleteSessionMutation.isPending ? "删除中..." : "删除"}
                </Button>
              </DialogFooter>
            </DialogContent>
          </Dialog>
        </div>
      </ChatSidebarProvider>
      )}

      {/* 「回到主页」不再用右下角悬浮球：左下角是「我的」（侧栏底部），
          右上角顶栏是「主页」（见 ChatHeader 内的常驻按钮），与主流对话产品的动线一致。 */}
    </div>
  );
}

function EmptyState({ onStartNewChat }: { onStartNewChat: () => void }) {
  return (
    <div className="flex-1 flex items-center justify-center bg-muted/10">
      <div className="text-center p-8 max-w-md">
        <div className="mx-auto mb-4 flex h-14 w-14 items-center justify-center rounded-2xl bg-primary/10">
          <Bot size={28} className="text-primary" />
        </div>
        <h2 className="text-xl font-semibold mb-2 text-foreground">
          选择左侧对话，或开始新对话
        </h2>
        <p className="text-muted-foreground mb-6">
          从左侧选择一个已有会话继续，或点击下方按钮新建一个对话。
        </p>
        <Button onClick={onStartNewChat} className="gap-2">
          <MessageSquarePlus className="h-4 w-4" />
          新建对话
        </Button>
      </div>
    </div>
  );
}
