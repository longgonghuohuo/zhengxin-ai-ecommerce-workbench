/**
 * Agent 编辑页面左侧导航栏 (Dify 风格)
 * 显示 Agent 头像/名称和导航菜单
 */
import { cn } from '@/lib/utils'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Separator } from '@/components/ui/separator'
import { ArrowLeft, Edit3, Globe, Key, MessageSquare, ScrollText, Settings, Share2 } from 'lucide-react'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import type { AvatarData } from './avatar-picker'

export type NavItem = 'edit' | 'api' | 'publish' | 'shares' | 'feishu' | 'audit'

interface AgentEditSidebarProps {
  avatar?: string | null
  name: string
  onAvatarChange: (avatar: AvatarData) => void
  onNameChange: (name: string) => void
  activeNav: NavItem
  onNavChange: (nav: NavItem) => void
  onOpenSettings?: () => void
  isCreateMode?: boolean
}

export function AgentEditSidebar({
  avatar,
  name,
  activeNav,
  onNavChange,
  onOpenSettings,
  isCreateMode = false,
}: AgentEditSidebarProps) {
  // 判断头像类型
  const isEmojiAvatar = avatar && !avatar.startsWith('http') && !avatar.startsWith('/') && avatar.length <= 4
  const isImageAvatar = avatar && (avatar.startsWith('http') || avatar.startsWith('/') || avatar.length > 10)

  const navItems: { key: NavItem; label: string; icon: React.ReactNode; disabled?: boolean }[] = [
    { key: 'edit', label: '编排', icon: <Edit3 className="h-4 w-4" /> },
    { key: 'api', label: '访问API', icon: <Key className="h-4 w-4" />, disabled: isCreateMode },
    { key: 'publish', label: '对外发布', icon: <Globe className="h-4 w-4" />, disabled: isCreateMode },
    { key: 'shares', label: '分享记录', icon: <Share2 className="h-4 w-4" />, disabled: isCreateMode },
    { key: 'audit', label: '对话审计', icon: <ScrollText className="h-4 w-4" />, disabled: isCreateMode },
    { key: 'feishu', label: '机器人', icon: <MessageSquare className="h-4 w-4" />, disabled: isCreateMode },
  ]

  return (
    <div className="w-full h-full flex flex-col border-r bg-background">
      {/* Agent 信息区域 */}
      <div className="p-3">
        <div className="flex items-start gap-2 rounded-lg p-2">
          {/* 头像 */}
          <Avatar className="h-10 w-10 shrink-0">
            {isImageAvatar ? (
              <AvatarImage src={avatar!} alt={name} />
            ) : null}
            <AvatarFallback className="text-lg bg-primary/10">
              {isEmojiAvatar ? avatar : (name || 'A').charAt(0)}
            </AvatarFallback>
          </Avatar>

          {/* 名称和类型 */}
          <div className="flex-1 min-w-0 pt-0.5">
            <div className="text-sm font-medium truncate">
              {name || '未命名 Agent'}
            </div>
            <div className="text-xs text-muted-foreground uppercase">
              AGENT
            </div>
          </div>

          {/* 设置按钮 - 右上角 */}
          <button
            type="button"
            onClick={onOpenSettings}
            className="shrink-0 p-1.5 rounded-md hover:bg-muted transition-colors"
          >
            <Settings className="h-4 w-4 text-muted-foreground" />
          </button>
        </div>
      </div>

      {/* 分隔线 */}
      <div className="px-4">
        <Separator className="bg-gradient-to-r from-border to-transparent" />
      </div>

      {/* 导航菜单 */}
      <ScrollArea className="flex-1">
        <nav className="p-3 space-y-1">
          {navItems.map((item) => (
            <button
              key={item.key}
              onClick={() => !item.disabled && onNavChange(item.key)}
              disabled={item.disabled}
              className={cn(
                'w-full flex items-center gap-3 px-3 py-2 rounded-md text-sm transition-colors',
                activeNav === item.key
                  ? 'bg-muted text-foreground font-medium'
                  : 'text-muted-foreground hover:bg-muted/60 hover:text-foreground',
                item.disabled && 'opacity-50 cursor-not-allowed'
              )}
            >
              {item.icon}
              {item.label}
            </button>
          ))}
        </nav>
      </ScrollArea>

      {/* 底部：回到智能体中心（编辑页是独立标签页，给个显性出口） */}
      <div className="border-t border-border/70 p-3">
        <a
          href="/agent/list"
          className="flex items-center gap-2 rounded-md px-3 py-2 text-xs text-muted-foreground transition-colors hover:bg-muted/60 hover:text-foreground"
        >
          <ArrowLeft className="h-3.5 w-3.5" />
          返回智能体中心
        </a>
      </div>
    </div>
  )
}
