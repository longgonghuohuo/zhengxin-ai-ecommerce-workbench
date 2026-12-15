import { Users } from "lucide-react";
import { useSidebar } from "@/components/ui/sidebar";
import { ReactNode, useEffect, useState } from "react";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { cn } from "@/lib/utils";

interface ChatHeaderProps {
  agent: {
    ID: number;
    name: string;
    avatar?: string | null;
    title?: string | null;
    /** 隐藏整个头像块（含在线点）——通用助手兜底会话只显示对话标题 */
    hideAvatar?: boolean;
    /** 项目会话：主标题前缀的项目名，渲染成「项目名 / 对话标题」 */
    projectName?: string | null;
  };
  children?: ReactNode;
  /** 提供则标题可双击重命名(回车/失焦提交)，提交后由上层同步会话标题与侧边栏 */
  onRenameTitle?: (title: string) => void;
}

// Custom hook to safely use sidebar
function useSidebarSafe() {
  try {
    return useSidebar();
  } catch {
    return null;
  }
}

export function ChatHeader({ agent, children, onRenameTitle }: ChatHeaderProps) {
  return (
    <HeaderContent agent={agent} onRenameTitle={onRenameTitle}>
      {children}
    </HeaderContent>
  );
}

function HeaderContent({ agent, children, onRenameTitle }: ChatHeaderProps) {
  void useSidebarSafe();
  const [editing, setEditing] = useState(false);
  const [value, setValue] = useState(agent.name);

  useEffect(() => {
    if (!editing) setValue(agent.name);
  }, [agent.name, editing]);

  const commit = () => {
    const t = value.trim();
    setEditing(false);
    if (t && t !== agent.name) onRenameTitle?.(t);
  };

  return (
    <div className="flex-shrink-0 rounded-t-lg border-b bg-background/95 px-4 py-2 backdrop-blur supports-[backdrop-filter]:bg-background/60 sm:px-6">
      <div className="flex items-center justify-between gap-3">
        <div className="flex min-w-0 flex-1 items-center gap-2.5">
          {!agent.hideAvatar && (
            <div className="relative shrink-0">
              <Avatar className="h-7 w-7 shadow-sm ring-2 ring-background">
                <AvatarImage src={agent.avatar || ""} alt={agent.name} />
                <AvatarFallback className="bg-gradient-to-br from-primary/10 to-primary/20 text-xs font-semibold text-primary">
                  {agent.name ? (
                    agent.name.substring(0, 2).toUpperCase()
                  ) : (
                    <Users className="h-4 w-4" />
                  )}
                </AvatarFallback>
              </Avatar>
              <div className="absolute -bottom-0.5 -right-0.5 h-2.5 w-2.5 rounded-full border-2 border-background bg-green-500" />
            </div>
          )}
          <div className="flex min-w-0 flex-col">
            {editing ? (
              <input
                autoFocus
                value={value}
                onChange={(e) => setValue(e.target.value)}
                onBlur={commit}
                onKeyDown={(e) => {
                  if (e.key === "Enter") {
                    e.preventDefault();
                    commit();
                  } else if (e.key === "Escape") {
                    setEditing(false);
                  }
                }}
                className="w-full max-w-[420px] rounded-md border bg-background px-2 py-0.5 text-sm font-semibold outline-none focus:ring-2 focus:ring-primary/30"
              />
            ) : (
              <div
                className={cn(
                  "truncate text-sm font-semibold text-foreground sm:text-base",
                  onRenameTitle && "cursor-text"
                )}
                title={onRenameTitle ? "双击重命名" : undefined}
                onDoubleClick={() => onRenameTitle && setEditing(true)}
              >
                {agent.projectName ? (
                  <>
                    <span>{agent.projectName}</span>
                    <span className="mx-1.5 font-normal text-muted-foreground">/</span>
                    <span className="font-normal text-muted-foreground">{agent.name}</span>
                  </>
                ) : (
                  agent.name
                )}
              </div>
            )}
            {agent.title && (
              <div className="truncate text-xs text-muted-foreground opacity-80">
                {agent.title}
              </div>
            )}
          </div>
        </div>
        <div className="ml-2 flex shrink-0 items-center gap-1">{children}</div>
      </div>
    </div>
  );
}
