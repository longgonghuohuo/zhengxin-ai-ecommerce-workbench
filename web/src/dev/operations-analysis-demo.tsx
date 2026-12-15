import { useState } from 'react'
import { createRoot } from 'react-dom/client'
import { QueryClient, QueryClientProvider, useMutation } from '@tanstack/react-query'
import { Toaster } from 'sonner'
import { Button } from '@/components/ui/button'
import { BRAND } from '@/config/brand'
import service from '@/lib/axios'
import { useAuthStore } from '@/store/auth.store'
import type { UserInfo } from '@/features/auth/types'
import OperationsAnalysisPage from '@/plugins/operations-analysis/pages/operations-analysis-page'
import '@/index.css'

// This entry is deliberately omitted from production Vite build inputs.
export function Demo() {
  const [opened, setOpened] = useState(false)
  const session = useMutation({
    mutationFn: (): Promise<{ user: UserInfo; token: string }> =>
      service.post('/demo/createSession', {}),
    onSuccess: ({ user, token }) => {
      useAuthStore.getState().setAuth(user, token)
      setOpened(true)
    },
    onError: (error) => console.warn('[operations-demo] 无法打开本地演示', error),
  })
  return (
    <>
      <header className="flex flex-wrap items-center justify-between gap-2 border-b px-6 py-3 text-sm">
        <span className="font-semibold">
          {BRAND.name} <span className="ml-2 font-normal text-muted-foreground">运营分析小组</span>
        </span>
        <span className="text-xs text-muted-foreground">
          本地 Demo · 指令保存在独立演示库 · 实际分析需接入站内模型
        </span>
      </header>
      <main className="p-4 md:p-6">
        {opened ? (
          <OperationsAnalysisPage />
        ) : (
          <div className="flex min-h-[70vh] flex-col items-center justify-center gap-5 text-center">
            <h1 className="text-2xl font-semibold">运营分析小组</h1>
            <p className="max-w-lg text-sm leading-7 text-muted-foreground">
              每个项目都有一位组长和市场、主图、详情、SKU、评价五位分析员。
              <br />
              创建项目，进入组长主对话，也可单独打开成员工作区。业务提示词初始留空。
            </p>
            <Button onClick={() => session.mutate()} disabled={session.isPending}>
              {session.isPending ? '正在打开…' : '打开本地 Demo'}
            </Button>
            {session.isError && (
              <p role="alert" className="text-sm text-destructive">
                演示服务连接失败，请先启动本地演示后端。
              </p>
            )}
          </div>
        )}
      </main>
      <Toaster />
    </>
  )
}
if (!import.meta.env.DEV) throw new Error('本地演示入口仅在开发模式可用')
const root = document.getElementById('root')
if (root)
  createRoot(root).render(
    <QueryClientProvider client={new QueryClient()}>
      <Demo />
    </QueryClientProvider>
  )
