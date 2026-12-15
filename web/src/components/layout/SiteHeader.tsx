import { useNavigate } from 'react-router-dom'
import { Home, Maximize, Minimize, Sun, Moon, Monitor } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Separator } from '@/components/ui/separator'
import { SidebarTrigger } from '@/components/ui/sidebar'
import { AutoBreadcrumb } from '@/lib/router'
import { useLayoutStore, useFullscreen, useTheme, useLayoutConfig } from '@/store/layout.store'
import { useHeaderExtensions } from '@/hooks/useHeaderExtensions'
import { SSENotifications } from '@/plugins/sse/components/sse-notifications'

export function SiteHeader() {
  const navigate = useNavigate()
  const { toggleTheme, toggleFullscreen } = useLayoutStore()

  const fullscreen = useFullscreen()
  const theme = useTheme()
  const config = useLayoutConfig()
  const { leftExtensions, breadcrumbExtensions, rightExtensions } = useHeaderExtensions()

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

  return (
    <header className="group-has-data-[collapsible=icon]/sidebar-wrapper:h-12 flex h-12 shrink-0 items-center gap-2 border-b transition-[width,height] ease-linear">
      <div className="flex w-full items-center gap-1 px-4 lg:gap-2 lg:px-6">
        <SidebarTrigger className="-ml-1" />
        {/* 全局回首页：`/` 经 getDefaultHomePath 落到 defaultMenu 菜单（当前为对话中心）。
            后台各插件页与对话中心分属两套布局壳，没有这个入口就只能靠浏览器返回键回家。 */}
        <Button variant="ghost" size="icon" onClick={() => navigate('/')} title="回到首页">
          <Home className="h-4 w-4" />
        </Button>
        <Separator orientation="vertical" className="mx-2 data-[orientation=vertical]:h-4" />
        {leftExtensions.length > 0 && (
          <div className="flex items-center gap-1">
            {leftExtensions.map((extension) => (
              <div key={extension.id}>{extension.component}</div>
            ))}
          </div>
        )}

        {/* Breadcrumb */}
        {config?.showBreadcrumb !== false && (
          <div className="flex flex-1 min-w-0">
            {breadcrumbExtensions.length > 0 ? (
              breadcrumbExtensions.map((extension) => (
                <div key={extension.id} className="min-w-0">
                  {extension.component}
                </div>
              ))
            ) : (
              <AutoBreadcrumb className="text-sm" />
            )}
          </div>
        )}

        {/* Left Extensions */}

        {/* Right Side Actions */}
        <div className="flex items-center gap-1 ml-auto">
          {/* Right Extensions */}
          {rightExtensions.length > 0 && (
            <>
              {rightExtensions.map((extension) => (
                <div key={extension.id}>{extension.component}</div>
              ))}
              {(config?.showThemeToggle !== false ||
                config?.showFullscreen !== false ||
                config?.showNotifications !== false) && (
                <Separator orientation="vertical" className="mx-1 h-4" />
              )}
            </>
          )}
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

          {/* SSE Notifications */}
          {config?.showNotifications !== false && <SSENotifications />}
        </div>
      </div>
    </header>
  )
}
