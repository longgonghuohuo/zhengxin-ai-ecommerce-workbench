import { Menu, Bell, Maximize, Minimize, Sun, Moon, Monitor } from 'lucide-react'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Badge } from '@/components/ui/badge'
import { ScrollArea } from '@/components/ui/scroll-area'
import { UserAvatar } from '@/features/auth'
import { AutoBreadcrumb } from '@/lib/router'
import { useLayoutStore, useNotifications, useFullscreen, useTheme } from '@/store/layout.store'
import type { HeaderProps, NotificationItem } from './types'
import { cn } from '@/lib/utils'
import { useOrgBranding } from '@/plugins/organizational/hooks/use-org-branding'

export function Header({ onToggleSidebar, onToggleMobileSidebar, config }: HeaderProps) {
  const { toggleTheme, toggleFullscreen, markNotificationRead, clearNotifications } =
    useLayoutStore()
  // 按当前登录组织展示品牌(组织未配置时回落顶级公司,再回落系统默认 BRAND)
  const branding = useOrgBranding()

  const notifications = useNotifications()
  const fullscreen = useFullscreen()
  const theme = useTheme()

  const unreadCount = notifications.filter((n) => !n.read).length

  const getThemeIcon = () => {
    switch (theme) {
      case 'light':
        return <Sun className="h-4 w-4" />
      case 'dark':
        return <Moon className="h-4 w-4" />
      default:
        return <Monitor className="h-4 w-4" />
    }
  }

  const handleNotificationClick = (notification: NotificationItem) => {
    if (!notification.read) {
      markNotificationRead(notification.id)
    }
    if (notification.onClick) {
      notification.onClick()
    }
  }

  return (
    <header className="h-16 border-b bg-background/95 backdrop-blur supports-[backdrop-filter]:bg-background/60 flex items-center px-4 gap-4 sticky top-0 z-50">
      {/* Logo and Menu Toggle */}
      <div className="flex items-center gap-2">
        {/* Mobile Menu Toggle */}
        <Button variant="ghost" size="icon" className="md:hidden" onClick={onToggleMobileSidebar}>
          <Menu className="h-5 w-5" />
        </Button>

        {/* Desktop Menu Toggle */}
        <Button variant="ghost" size="icon" className="hidden md:flex" onClick={onToggleSidebar}>
          <Menu className="h-5 w-5" />
        </Button>

        {/* Logo */}
        <div className="flex items-center gap-2">
          <img src={branding.logo} alt={branding.name} className="h-8 w-8" />
          <span className="font-bold text-lg hidden sm:inline">{branding.name}</span>
        </div>
      </div>

      {/* Breadcrumb */}
      {config?.showBreadcrumb !== false && (
        <div className="hidden md:flex flex-1 min-w-0">
          <AutoBreadcrumb className="text-sm" />
        </div>
      )}

      {/* Right Side Actions */}
      <div className="flex items-center gap-1 ml-auto">
        {/* Theme Toggle */}
        {config?.showThemeToggle !== false && (
          <Button variant="ghost" size="icon" onClick={toggleTheme} title="切换主题">
            {getThemeIcon()}
          </Button>
        )}

        {/* Fullscreen Toggle */}
        {config?.showFullscreen !== false && (
          <Button
            variant="ghost"
            size="icon"
            onClick={toggleFullscreen}
            title={fullscreen ? '退出全屏' : '进入全屏'}
          >
            {fullscreen ? <Minimize className="h-4 w-4" /> : <Maximize className="h-4 w-4" />}
          </Button>
        )}

        {/* Notifications */}
        {config?.showNotifications !== false && (
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button variant="ghost" size="icon" className="relative">
                <Bell className="h-4 w-4" />
                {unreadCount > 0 && (
                  <Badge
                    variant="destructive"
                    className="absolute -top-1 -right-1 h-5 w-5 flex items-center justify-center p-0 text-xs"
                  >
                    {unreadCount > 99 ? '99+' : unreadCount}
                  </Badge>
                )}
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent className="w-80" align="end">
              <DropdownMenuLabel className="flex items-center justify-between">
                <span>通知</span>
                {notifications.length > 0 && (
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={clearNotifications}
                    className="h-auto p-1 text-xs"
                  >
                    清空
                  </Button>
                )}
              </DropdownMenuLabel>
              <DropdownMenuSeparator />

              {notifications.length === 0 ? (
                <div className="p-4 text-center text-sm text-muted-foreground">暂无通知</div>
              ) : (
                <ScrollArea className="h-80">
                  {notifications.map((notification) => (
                    <DropdownMenuItem
                      key={notification.id}
                      className={cn(
                        'flex flex-col items-start p-3 cursor-pointer',
                        !notification.read && 'bg-muted/50'
                      )}
                      onClick={() => handleNotificationClick(notification)}
                    >
                      <div className="flex items-center justify-between w-full">
                        <span className="font-medium text-sm">{notification.title}</span>
                        <span className="text-xs text-muted-foreground">
                          {new Date(notification.createdAt).toLocaleTimeString()}
                        </span>
                      </div>
                      {notification.content && (
                        <p className="text-xs text-muted-foreground mt-1">{notification.content}</p>
                      )}
                      {!notification.read && (
                        <div className="w-2 h-2 bg-primary rounded-full mt-1" />
                      )}
                    </DropdownMenuItem>
                  ))}
                </ScrollArea>
              )}
            </DropdownMenuContent>
          </DropdownMenu>
        )}

        {/* User Menu */}
        {config?.showUserInfo !== false && <UserAvatar />}
      </div>
    </header>
  )
}
