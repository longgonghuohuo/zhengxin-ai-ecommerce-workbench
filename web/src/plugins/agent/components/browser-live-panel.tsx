import { MonitorPlay, RefreshCw, X, Loader2 } from 'lucide-react'
import { Button } from '@/components/ui/button'
import useArtifactStore from '../store/use-artifact-store'

/**
 * 浏览器实时面板：右侧持续显示 AI 正在操作的浏览器画面(VNC iframe 直播)。
 * AI 一开始调用 browser_* 工具就自动打开(见 use-chat-sse)，左聊右看，不再用模态弹窗。
 */
export function BrowserLivePanel() {
  const browserLiveUrl = useArtifactStore((s) => s.browserLiveUrl)
  const browserLiveLoading = useArtifactStore((s) => s.browserLiveLoading)
  const refreshBrowserLive = useArtifactStore((s) => s.refreshBrowserLive)
  const setArtifactsVisible = useArtifactStore((s) => s.setArtifactsVisible)

  return (
    <div className="flex h-full flex-col bg-background">
      {/* 头部 */}
      <div className="flex items-center justify-between border-b px-4 py-2.5">
        <div className="flex items-center gap-2 text-sm font-medium">
          <MonitorPlay className="h-4 w-4 text-primary" />
          浏览器实时画面
          <span className="text-xs font-normal text-muted-foreground">AI 正在操作</span>
        </div>
        <div className="flex items-center gap-1">
          <Button
            variant="ghost"
            size="icon"
            className="h-7 w-7 text-muted-foreground hover:text-foreground"
            title="重新连接"
            onClick={() => refreshBrowserLive()}
          >
            <RefreshCw className="h-4 w-4" />
          </Button>
          <Button
            variant="ghost"
            size="icon"
            className="h-7 w-7 text-muted-foreground hover:text-foreground"
            title="关闭"
            onClick={() => setArtifactsVisible(false)}
          >
            <X className="h-4 w-4" />
          </Button>
        </div>
      </div>

      {/* 画面 */}
      <div className="relative flex-1 overflow-hidden bg-black">
        {browserLiveLoading || !browserLiveUrl ? (
          <div className="flex h-full items-center justify-center text-sm text-muted-foreground">
            <Loader2 className="mr-2 h-4 w-4 animate-spin" />
            正在连接浏览器…
          </div>
        ) : (
          <iframe
            key={browserLiveUrl}
            src={browserLiveUrl}
            title="browser-live-view"
            className="h-full w-full border-0"
            // noVNC 会调用全屏 API：iframe 必须显式授予 fullscreen，否则 permissions policy 拦截会被 noVNC 当致命错误弹窗
            allow="clipboard-read; clipboard-write; fullscreen"
            allowFullScreen
          />
        )}
      </div>
    </div>
  )
}
