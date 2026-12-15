import React, { useMemo, useRef, useState } from "react";
import { cn } from "@/lib/utils";
import { ChevronRight, Folder, MoreVertical, Pin, Plus, Users } from "lucide-react";
import { ContextMenu, type ConversationItem } from "./conversation-list";

// 一个 Agent 分组：通用对话(isDefault) 排最前，其余按最近活跃排序。
// items 已在上层排好序（固定项在前，再按更新时间倒序）。
export interface AgentGroup {
  agentUUID: string;
  name: string;
  isDefault?: boolean;
  items: ConversationItem[];
}

interface AgentConversationTreeProps {
  groups: AgentGroup[];
  /** 置顶的项目条目(kind='project')，与置顶会话并入顶部「置顶」组 */
  pinnedProjects?: ConversationItem[];
  /** 点击置顶的项目条目 → 打开项目详情 */
  onOpenProject?: (uuid: string) => void;
  activeKey?: string;
  /** 搜索激活时强制展开所有分组并展示全部命中项（忽略折叠/4 条上限） */
  searchActive?: boolean;
  onActiveChange: (key: string) => void;
  /** 在该 Agent 下新建对话（分组头 + 按钮）；通用对话分组回传 undefined */
  onNewChat?: (agentUUID?: string) => void;
  onDelete?: (key: string) => void;
  onRename?: (key: string, newLabel: string) => void;
  onShare?: (key: string) => void;
  onPin?: (key: string, isPinned: boolean) => void;
  /** 隐藏置顶组：置顶已由父级(ChatPage)在分组切换上方统一渲染，这里各 Agent 分组仍排除置顶会话不重复出 */
  hidePinned?: boolean;
}

// 每个 Agent 默认只展示前 4 条对话，点「展开更多」按页递增。
const DEFAULT_VISIBLE = 4;
const PAGE_SIZE = 10;
const COLLAPSE_KEY = "agent-tree-collapsed-v1";

function loadCollapsed(): Record<string, boolean> {
  try {
    const raw = localStorage.getItem(COLLAPSE_KEY);
    return raw ? (JSON.parse(raw) as Record<string, boolean>) : {};
  } catch {
    return {};
  }
}

export function AgentConversationTree({
  groups,
  pinnedProjects,
  onOpenProject,
  activeKey,
  searchActive,
  onActiveChange,
  onNewChat,
  onDelete,
  onRename,
  onShare,
  onPin,
  hidePinned,
}: AgentConversationTreeProps) {
  const [collapsed, setCollapsed] = useState<Record<string, boolean>>(loadCollapsed);
  // 每个分组当前展示条数（默认 4，点展开更多递增）
  const [visibleCounts, setVisibleCounts] = useState<Record<string, number>>({});
  const [contextMenu, setContextMenu] = useState<{
    x: number;
    y: number;
    itemKey: string;
    isPinned?: boolean;
  } | null>(null);
  const [editingKey, setEditingKey] = useState<string | null>(null);
  const [editingValue, setEditingValue] = useState("");
  const editInputRef = useRef<HTMLInputElement>(null);

  // 默认折叠：未显式操作过的分组视为折叠（收纳聊天记录），显式展开/折叠的选择持久化。
  const toggleCollapse = (uuid: string) => {
    setCollapsed((prev) => {
      const next = { ...prev, [uuid]: !(prev[uuid] ?? true) };
      try {
        localStorage.setItem(COLLAPSE_KEY, JSON.stringify(next));
      } catch {
        /* ignore */
      }
      return next;
    });
  };

  const bumpVisible = (uuid: string) => {
    setVisibleCounts((prev) => ({
      ...prev,
      [uuid]: (prev[uuid] ?? DEFAULT_VISIBLE) + PAGE_SIZE,
    }));
  };

  const resetVisible = (uuid: string) => {
    setVisibleCounts((prev) => ({ ...prev, [uuid]: DEFAULT_VISIBLE }));
  };

  const handleMoreClick = (e: React.MouseEvent, item: ConversationItem) => {
    e.stopPropagation();
    const rect = (e.target as HTMLElement).getBoundingClientRect();
    setContextMenu({ x: rect.right, y: rect.top, itemKey: item.key, isPinned: item.isPinned });
  };

  const handleContextMenu = (e: React.MouseEvent, item: ConversationItem) => {
    e.preventDefault();
    setContextMenu({ x: e.clientX, y: e.clientY, itemKey: item.key, isPinned: item.isPinned });
  };

  const startRename = (itemKey: string, label: string) => {
    setEditingKey(itemKey);
    setEditingValue(label);
    setTimeout(() => {
      editInputRef.current?.focus();
      editInputRef.current?.select();
    }, 0);
  };

  const submitRename = () => {
    if (editingKey && editingValue.trim() && onRename) {
      onRename(editingKey, editingValue.trim());
    }
    setEditingKey(null);
    setEditingValue("");
  };

  const cancelRename = () => {
    setEditingKey(null);
    setEditingValue("");
  };

  // 置顶的对话拎到最上面单独成「置顶」组(跨 Agent)，并从各 Agent 分组里移除(不在智能体里重复)。
  // 无置顶时维持原样。
  const displayGroups = useMemo<AgentGroup[]>(() => {
    const pinnedConvos: ConversationItem[] = [];
    const cleaned: AgentGroup[] = [];
    for (const g of groups) {
      const rest = g.items.filter((it) => {
        if (it.isPinned) {
          pinnedConvos.push(it);
          return false;
        }
        return true;
      });
      if (rest.length > 0) cleaned.push({ ...g, items: rest });
    }
    // hidePinned：置顶已由父级在分组切换上方统一渲染——这里各 Agent 分组仍排除置顶会话(不重复出)，
    // 但不再前置「置顶」组。
    if (hidePinned) {
      return pinnedConvos.length > 0 ? cleaned : groups;
    }
    // 置顶组 = 置顶的项目(在前) + 置顶的会话
    const pinned = [...(pinnedProjects ?? []), ...pinnedConvos];
    if (pinned.length === 0) return groups;
    return [
      { agentUUID: "__pinned__", name: "置顶", isDefault: false, items: pinned },
      ...cleaned,
    ];
  }, [groups, pinnedProjects, hidePinned]);

  // 单条对话行（置顶组与各 Agent 分组共用）
  const renderItem = (item: ConversationItem) => {
    // 置顶的项目条目：文件夹图标 + 名称，点击进项目详情(无重命名/删除/更多菜单)
    if (item.kind === "project") {
      return (
        <div
          key={item.key}
          className="group/item flex cursor-pointer items-center gap-1.5 rounded-md p-2 text-muted-foreground transition-colors hover:bg-muted/60 hover:text-foreground"
          onClick={() => item.projectUuid && onOpenProject?.(item.projectUuid)}
          title={item.label}
        >
          <Folder className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
          <span className="truncate text-sm">{item.label}</span>
        </div>
      );
    }
    return (
    <div
      key={item.key}
      className={cn(
        "group/item flex cursor-pointer items-center justify-between rounded-md p-2 transition-colors",
        activeKey === item.key
          ? "bg-muted text-foreground"
          : "text-muted-foreground hover:bg-muted/60 hover:text-foreground"
      )}
      onClick={() => {
        if (editingKey !== item.key) onActiveChange(item.key);
      }}
      onContextMenu={(e) => handleContextMenu(e, item)}
    >
      <div className="flex min-w-0 flex-1 items-center gap-1.5">
        {editingKey === item.key ? (
          <input
            ref={editInputRef}
            type="text"
            value={editingValue}
            onChange={(e) => setEditingValue(e.target.value)}
            onBlur={submitRename}
            onKeyDown={(e) => {
              if (e.key === "Enter") submitRename();
              else if (e.key === "Escape") cancelRename();
            }}
            className="w-full rounded border border-border bg-background px-1 py-0.5 text-sm"
            onClick={(e) => e.stopPropagation()}
          />
        ) : (
          <div className="truncate text-sm">{item.label}</div>
        )}
      </div>
      <div className="relative ml-2 flex flex-shrink-0 items-center gap-1.5">
        {/* 未读小圆点：后台生成/拆解跑完时点亮。这类任务要几分钟，用户多半切走干别的了，
            不给提示他要么干等、要么忘了回来看。用主题色而不是刺眼的红——这是"好了，可以来看"，
            不是报错。点进会话即清除。 */}
        {item.hasUnread && (
          <span
            className="h-1.5 w-1.5 shrink-0 rounded-full bg-primary"
            title="有新的生成结果"
            aria-label="有新的生成结果"
          />
        )}
        <span className="text-xs text-muted-foreground transition-opacity group-hover/item:opacity-0">
          {item.meta}
        </span>
        <button
          className="absolute right-0 flex h-6 w-6 items-center justify-center rounded opacity-0 transition-opacity hover:bg-muted-foreground/20 group-hover/item:opacity-100"
          onClick={(e) => handleMoreClick(e, item)}
        >
          <MoreVertical className="h-4 w-4 text-muted-foreground" />
        </button>
      </div>
    </div>
    );
  };

  const hasPinnedGroup = displayGroups[0]?.agentUUID === "__pinned__";

  return (
    <div className="space-y-1">
      {displayGroups.map((group, index) => {
        const isPinnedGroup = group.agentUUID === "__pinned__";

        // 置顶组：对齐「按时间」的 pinned 样式——静态浅色小标题(Pin + 置顶) + 平铺全部，不折叠、不限条数。
        if (isPinnedGroup) {
          return (
            <div key={group.agentUUID}>
              <div className="flex items-center gap-2 px-2 py-1 text-xs font-medium text-muted-foreground">
                <Pin className="h-3 w-3" />
                <span>置顶</span>
              </div>
              <div className="space-y-0.5">{group.items.map(renderItem)}</div>
            </div>
          );
        }

        // 默认折叠（collapsed 未记录时视为 true）；搜索时全展开；当前会话所在分组自动展开（否则选中项被藏住）。
        const containsActive =
          !!activeKey && group.items.some((it) => it.key === activeKey);
        const isCollapsed =
          !searchActive && !containsActive && (collapsed[group.agentUUID] ?? true);
        const visible = searchActive
          ? group.items.length
          : visibleCounts[group.agentUUID] ?? DEFAULT_VISIBLE;
        const shown = isCollapsed ? [] : group.items.slice(0, visible);
        const remaining = group.items.length - shown.length;
        const canCollapseBack = !searchActive && visible > DEFAULT_VISIBLE;

        // 紧跟「置顶」组后的第一个智能体分组前，补一个浅字「智能体」分区标题，与「置顶」呼应。
        const showAgentLabel = hasPinnedGroup && index === 1;
        return (
          <React.Fragment key={group.agentUUID}>
            {showAgentLabel && (
              <div className="flex items-center gap-2 px-2 py-1 text-xs font-medium text-muted-foreground">
                <Users className="h-3 w-3" />
                <span>智能体</span>
              </div>
            )}
            <div>
            {/* 分组头：折叠箭头 + 头像 + 名称 + 数量；悬浮露出「+ 在该 Agent 下新建」 */}
            <div className="group/head flex w-full items-center gap-1.5 rounded-md px-2 py-1.5 text-muted-foreground transition-colors hover:bg-muted/60 hover:text-foreground">
              <button
                type="button"
                className="flex min-w-0 flex-1 items-center gap-1.5 text-left"
                onClick={() => toggleCollapse(group.agentUUID)}
                title={isCollapsed ? "展开" : "折叠"}
              >
                <ChevronRight
                  className={cn(
                    "h-3.5 w-3.5 shrink-0 text-muted-foreground transition-transform",
                    !isCollapsed && "rotate-90"
                  )}
                />
                <span className="min-w-0 flex-1 truncate text-sm">{group.name}</span>
              </button>
              <div className="relative flex shrink-0 items-center">
                <span
                  className={cn(
                    "text-xs text-muted-foreground",
                    onNewChat && "transition-opacity group-hover/head:opacity-0"
                  )}
                >
                  {group.items.length}
                </span>
                {onNewChat && (
                  <button
                    type="button"
                    className="absolute right-0 flex h-5 w-5 items-center justify-center rounded text-muted-foreground opacity-0 transition-opacity hover:bg-muted-foreground/20 hover:text-foreground group-hover/head:opacity-100"
                    title={`在「${group.name}」下新建对话`}
                    onClick={(e) => {
                      e.stopPropagation();
                      onNewChat(group.isDefault ? undefined : group.agentUUID);
                    }}
                  >
                    <Plus className="h-3.5 w-3.5" />
                  </button>
                )}
              </div>
            </div>

            {/* 分组内对话 */}
            {!isCollapsed && (
              <div className="ml-3 space-y-0.5 border-l border-border/50 pl-1.5">
                {shown.map(renderItem)}

                {/* 展开更多 / 收起 */}
                {(remaining > 0 || canCollapseBack) && (
                  <div className="flex items-center gap-3 px-2 py-1">
                    {remaining > 0 && (
                      <button
                        type="button"
                        className="text-xs text-muted-foreground transition-colors hover:text-foreground"
                        onClick={() => bumpVisible(group.agentUUID)}
                      >
                        展开更多 ({remaining})
                      </button>
                    )}
                    {canCollapseBack && remaining <= 0 && (
                      <button
                        type="button"
                        className="text-xs text-muted-foreground transition-colors hover:text-foreground"
                        onClick={() => resetVisible(group.agentUUID)}
                      >
                        收起
                      </button>
                    )}
                  </div>
                )}
              </div>
            )}
            </div>
          </React.Fragment>
        );
      })}

      {contextMenu && (
        <ContextMenu
          x={contextMenu.x}
          y={contextMenu.y}
          isPinned={contextMenu.isPinned}
          onClose={() => setContextMenu(null)}
          onShare={onShare ? () => onShare(contextMenu.itemKey) : undefined}
          onPin={
            onPin
              ? () => onPin(contextMenu.itemKey, !(contextMenu.isPinned || false))
              : undefined
          }
          onRename={
            onRename
              ? () => {
                  const item = groups
                    .flatMap((g) => g.items)
                    .find((i) => i.key === contextMenu.itemKey);
                  if (item) startRename(item.key, item.label);
                }
              : undefined
          }
          onDelete={onDelete ? () => onDelete(contextMenu.itemKey) : undefined}
        />
      )}
    </div>
  );
}
