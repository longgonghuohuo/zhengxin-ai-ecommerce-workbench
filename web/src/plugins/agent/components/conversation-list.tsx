import React, { useMemo, useState, useRef } from "react";
import { cn } from '@/lib/utils'
import { Calendar, ChevronRight, Folder, MoreVertical, Edit2, Trash2, Share2, Pin, PinOff } from "lucide-react";

export interface ConversationItem {
  key: string;
  label: string;
  timestamp: number;
  group: string;
  meta: string;
  /** 需要优先辨认的简短业务标签，例如提示词版本。 */
  badge?: string;
  /** 与标题同一行、固定在右侧的辅助时间。 */
  timeLabel?: string;
  isPinned?: boolean;
  /** 后台长任务（生成/拆解）在用户不在这个会话时跑完了 → 侧栏显示未读小圆点 */
  hasUnread?: boolean;
  // kind='project' 表示这是一个「置顶的项目」条目(出现在置顶区，前面带文件夹图标，点击进项目详情)
  kind?: "conversation" | "project";
  projectUuid?: string;
}

export interface GroupableConfig {
  sort: (a: string, b: string) => number;
  title: (
    group: string,
    context: {
      components: {
        GroupTitle: React.ComponentType<{ children: React.ReactNode }>;
      };
    }
  ) => React.ReactNode;
}

interface ConversationListProps {
  items: ConversationItem[];
  activeKey?: string;
  onActiveChange: (key: string) => void;
  onDelete?: (key: string) => void;
  onRename?: (key: string, newLabel: string) => void;
  onShare?: (key: string) => void;
  onPin?: (key: string, isPinned: boolean) => void;
  /** 置顶的项目条目(kind='project')，并入「置顶」组 */
  pinnedProjects?: ConversationItem[];
  /** 点击置顶的项目条目 → 打开项目详情 */
  onOpenProject?: (uuid: string) => void;
  groupable?: GroupableConfig;
  styles?: {
    item?: React.CSSProperties;
  };
  /** 隐藏置顶组：置顶已由父级(ChatPage)在分组切换上方统一渲染，这里只出未置顶的时间分组 */
  hidePinned?: boolean;
}

// Context Menu Component
interface ContextMenuProps {
  x: number;
  y: number;
  isPinned?: boolean;
  onClose: () => void;
  onShare?: () => void;
  onPin?: () => void;
  onRename?: () => void;
  onDelete?: () => void;
}

export const ContextMenu: React.FC<ContextMenuProps> = ({
  x,
  y,
  isPinned,
  onClose,
  onShare,
  onPin,
  onRename,
  onDelete,
}) => {
  // 计算菜单位置，确保不超出屏幕
  const menuRef = useRef<HTMLDivElement>(null);
  const [position, setPosition] = useState({ x, y });

  React.useEffect(() => {
    if (menuRef.current) {
      const rect = menuRef.current.getBoundingClientRect();
      const viewportWidth = window.innerWidth;
      const viewportHeight = window.innerHeight;

      let newX = x;
      let newY = y;

      if (x + rect.width > viewportWidth) {
        newX = viewportWidth - rect.width - 10;
      }
      if (y + rect.height > viewportHeight) {
        newY = viewportHeight - rect.height - 10;
      }

      setPosition({ x: newX, y: newY });
    }
  }, [x, y]);

  return (
    <>
      {/* Backdrop */}
      <div
        className="fixed inset-0 z-40"
        onClick={onClose}
      />
      {/* Menu */}
      <div
        ref={menuRef}
        className="fixed z-50 bg-popover border border-border rounded-lg shadow-lg py-1.5 min-w-[160px]"
        style={{ left: position.x, top: position.y }}
      >
        {onShare && (
          <button
            className="w-full px-3 py-2 text-left text-sm hover:bg-muted flex items-center gap-3 transition-colors"
            onClick={() => {
              onShare();
              onClose();
            }}
          >
            <Share2 className="h-4 w-4 text-muted-foreground" />
            <span>分享对话内容</span>
          </button>
        )}
        {onPin && (
          <button
            className="w-full px-3 py-2 text-left text-sm hover:bg-muted flex items-center gap-3 transition-colors"
            onClick={() => {
              onPin();
              onClose();
            }}
          >
            {isPinned ? (
              <>
                <PinOff className="h-4 w-4 text-muted-foreground" />
                <span>取消固定</span>
              </>
            ) : (
              <>
                <Pin className="h-4 w-4 text-muted-foreground" />
                <span>固定</span>
              </>
            )}
          </button>
        )}
        {onRename && (
          <button
            className="w-full px-3 py-2 text-left text-sm hover:bg-muted flex items-center gap-3 transition-colors"
            onClick={() => {
              onRename();
              onClose();
            }}
          >
            <Edit2 className="h-4 w-4 text-muted-foreground" />
            <span>重命名</span>
          </button>
        )}
        {onDelete && (
          <>
            <div className="my-1.5 border-t border-border" />
            <button
              className="w-full px-3 py-2 text-left text-sm hover:bg-destructive/10 text-destructive flex items-center gap-3 transition-colors"
              onClick={() => {
                onDelete();
                onClose();
              }}
            >
              <Trash2 className="h-4 w-4" />
              <span>删除</span>
            </button>
          </>
        )}
      </div>
    </>
  );
};

// Default GroupTitle component
const DefaultGroupTitle: React.FC<{ children: React.ReactNode }> = ({
  children,
}) => (
  <div className="px-2 py-1 text-xs font-medium text-muted-foreground">
    {children}
  </div>
);

export function ConversationList({
  items,
  activeKey,
  onActiveChange,
  onDelete,
  onRename,
  onShare,
  onPin,
  pinnedProjects,
  onOpenProject,
  groupable,
  styles,
  hidePinned,
}: ConversationListProps) {
  const [contextMenu, setContextMenu] = useState<{
    x: number;
    y: number;
    itemKey: string;
    isPinned?: boolean;
  } | null>(null);
  const [editingKey, setEditingKey] = useState<string | null>(null);
  const [editingValue, setEditingValue] = useState("");
  const editInputRef = useRef<HTMLInputElement>(null);
  // Pinned 组折叠(记忆)：点 "Pinned" 标题切换
  const [pinnedCollapsed, setPinnedCollapsed] = useState(
    () => localStorage.getItem("agent-conv-pinned-collapsed") === "1"
  );
  const togglePinnedCollapsed = () =>
    setPinnedCollapsed((v) => {
      localStorage.setItem("agent-conv-pinned-collapsed", v ? "0" : "1");
      return !v;
    });

  // Group items by their group property, with pinned items in a separate group
  const groupedItems = useMemo(() => {
    // 置顶组 = 置顶的项目(在前) + 置顶的会话；hidePinned 时置顶已由父级统一渲染，这里不再出。
    const pinnedItems: ConversationItem[] = hidePinned ? [] : [...(pinnedProjects ?? [])];
    const unpinnedItems: ConversationItem[] = [];

    items.forEach((item) => {
      if (item.isPinned) {
        if (!hidePinned) pinnedItems.push(item);
      } else {
        unpinnedItems.push(item);
      }
    });

    const groups: Record<string, ConversationItem[]> = {};
    unpinnedItems.forEach((item) => {
      if (!groups[item.group]) {
        groups[item.group] = [];
      }
      groups[item.group].push(item);
    });

    // Sort groups if groupable config is provided
    let sortedGroupKeys = Object.keys(groups);
    if (groupable?.sort) {
      sortedGroupKeys = sortedGroupKeys.sort(groupable.sort);
    }

    const result: { groupKey: string; items: ConversationItem[]; isPinnedGroup?: boolean }[] = [];

    // Add pinned group first if there are pinned items
    if (pinnedItems.length > 0) {
      result.push({
        groupKey: '置顶',
        items: pinnedItems,
        isPinnedGroup: true,
      });
    }

    // Add other groups
    sortedGroupKeys.forEach((groupKey) => {
      result.push({
        groupKey,
        items: groups[groupKey],
      });
    });

    return result;
  }, [items, groupable, pinnedProjects, hidePinned]);

  const handleItemClick = (key: string) => {
    if (editingKey !== key) {
      onActiveChange(key);
    }
  };

  const handleContextMenu = (e: React.MouseEvent, item: ConversationItem) => {
    e.preventDefault();
    setContextMenu({
      x: e.clientX,
      y: e.clientY,
      itemKey: item.key,
      isPinned: item.isPinned,
    });
  };

  const handleMoreClick = (e: React.MouseEvent, item: ConversationItem) => {
    e.stopPropagation();
    const rect = (e.target as HTMLElement).getBoundingClientRect();
    setContextMenu({
      x: rect.right,
      y: rect.top,
      itemKey: item.key,
      isPinned: item.isPinned,
    });
  };

  const handleRename = (itemKey: string) => {
    const item = items.find(item => item.key === itemKey);
    if (item) {
      setEditingKey(itemKey);
      setEditingValue(item.label);
      setTimeout(() => {
        editInputRef.current?.focus();
        editInputRef.current?.select();
      }, 0);
    }
  };

  const handleRenameSubmit = () => {
    if (editingKey && editingValue.trim() && onRename) {
      onRename(editingKey, editingValue.trim());
    }
    setEditingKey(null);
    setEditingValue("");
  };

  const handleRenameCancel = () => {
    setEditingKey(null);
    setEditingValue("");
  };

  const handleDelete = (itemKey: string) => {
    if (onDelete) {
      onDelete(itemKey);
    }
  };

  const handleShare = (itemKey: string) => {
    if (onShare) {
      onShare(itemKey);
    }
  };

  const handlePin = (itemKey: string, currentPinned: boolean) => {
    if (onPin) {
      onPin(itemKey, !currentPinned);
    }
  };

  return (
    <div className="space-y-1">
      {groupedItems.map(({ groupKey, items: groupItems, isPinnedGroup }) => (
        <div key={groupKey}>
          {/* Group Title */}
          {isPinnedGroup ? (
            // Claude 式：纯文字 "Pinned" 灰标签，可点击折叠(hover 出箭头)
            <button
              type="button"
              className="group/pin flex w-full items-center gap-1 px-2 pt-3 pb-1.5 text-left text-xs font-medium text-muted-foreground hover:text-foreground"
              onClick={togglePinnedCollapsed}
            >
              <span>Pinned</span>
              <ChevronRight
                className={cn(
                  "h-3 w-3 opacity-0 transition-transform group-hover/pin:opacity-100",
                  !pinnedCollapsed && "rotate-90"
                )}
              />
              {pinnedCollapsed && (
                <span className="text-[10px] font-normal text-muted-foreground/60">
                  {groupItems.length}
                </span>
              )}
            </button>
          ) : groupable?.title ? (
            groupable.title(groupKey, {
              components: { GroupTitle: DefaultGroupTitle },
            })
          ) : (
            <DefaultGroupTitle>
              <div className="flex items-center space-x-2">
                <Calendar className="h-3 w-3" />
                <span>{groupKey}</span>
              </div>
            </DefaultGroupTitle>
          )}

          {/* Group Items（间距对齐「按智能体」视图：space-y-0.5）；Pinned 折叠时整组隐藏 */}
          <div className={cn("space-y-0.5", isPinnedGroup && pinnedCollapsed && "hidden")}>
            {groupItems.map((item) =>
              item.kind === "project" ? (
                // 置顶的项目：文件夹图标 + 名称，点击进项目详情(无重命名/删除/更多菜单)
                <div
                  key={item.key}
                  className="group/item flex items-center gap-1.5 p-2 rounded-md cursor-pointer transition-colors hover:bg-muted/60"
                  style={styles?.item}
                  onClick={() => item.projectUuid && onOpenProject?.(item.projectUuid)}
                  title={item.label}
                >
                  <Folder className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
                  <span className="truncate text-sm font-medium text-foreground">
                    {item.label}
                  </span>
                </div>
              ) : (
              <div
                key={item.key}
                className={cn(
                  "group/item flex items-start justify-between p-2 rounded-md cursor-pointer transition-colors",
                  activeKey === item.key
                    ? "bg-muted text-foreground"
                    : "hover:bg-muted/60"
                )}
                style={styles?.item}
                onClick={() => handleItemClick(item.key)}
                onContextMenu={(e) => handleContextMenu(e, item)}
              >
                <div className="flex-1 min-w-0">
                  <div className="flex min-w-0 items-center gap-1.5">
                    {/* 不再在条目前显示 Pin 图标：已固定项归在「Pinned」分组下，分组标题已表明 */}
                    {editingKey === item.key ? (
                      <input
                        ref={editInputRef}
                        type="text"
                        value={editingValue}
                        onChange={(e) => setEditingValue(e.target.value)}
                        onBlur={handleRenameSubmit}
                        onKeyDown={(e) => {
                          if (e.key === "Enter") {
                            handleRenameSubmit();
                          } else if (e.key === "Escape") {
                            handleRenameCancel();
                          }
                        }}
                        className="w-full text-sm font-medium bg-background border border-border rounded px-1 py-0.5"
                        onClick={(e) => e.stopPropagation()}
                      />
                    ) : (
                      <div className="text-sm font-medium text-foreground truncate">
                        {item.label}
                      </div>
                    )}
                  </div>
                  {(item.badge || (item.timeLabel && item.meta)) && (
                    <div className="mt-1 flex items-center gap-1.5">
                      {item.badge && (
                        <span className="rounded-md border border-primary/20 bg-primary/10 px-1.5 py-0.5 text-[11px] font-semibold leading-none text-primary">
                          {item.badge}
                        </span>
                      )}
                      {item.timeLabel && item.meta && (
                        <span className="truncate text-[11px] text-muted-foreground">
                          {item.meta}
                        </span>
                      )}
                    </div>
                  )}
                </div>
                <div className="relative mt-0.5 flex items-center ml-2 flex-shrink-0">
                  <span className="text-xs text-muted-foreground group-hover/item:opacity-0 transition-opacity">
                    {item.timeLabel || item.meta}
                  </span>
                  <button
                    className="absolute right-0 opacity-0 group-hover/item:opacity-100 h-6 w-6 flex items-center justify-center rounded hover:bg-muted-foreground/20 transition-opacity"
                    aria-label={`更多：${item.label}`}
                    onClick={(e) => handleMoreClick(e, item)}
                  >
                    <MoreVertical className="h-4 w-4 text-muted-foreground" />
                  </button>
                </div>
              </div>
            ))}
          </div>
        </div>
      ))}

      {/* Context Menu */}
      {contextMenu && (
        <ContextMenu
          x={contextMenu.x}
          y={contextMenu.y}
          isPinned={contextMenu.isPinned}
          onClose={() => setContextMenu(null)}
          onShare={onShare ? () => handleShare(contextMenu.itemKey) : undefined}
          onPin={onPin ? () => handlePin(contextMenu.itemKey, contextMenu.isPinned || false) : undefined}
          onRename={onRename ? () => handleRename(contextMenu.itemKey) : undefined}
          onDelete={onDelete ? () => handleDelete(contextMenu.itemKey) : undefined}
        />
      )}
    </div>
  );
}
