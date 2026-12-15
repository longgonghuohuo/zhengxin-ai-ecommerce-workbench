import { useEffect, useState } from 'react'
import { Outlet } from 'react-router-dom'
import { AppSidebar } from './AppSidebar'
import { SiteHeader } from './SiteHeader'
import { SidebarInset, SidebarProvider } from '@/components/ui/sidebar'
import { useRouterStore } from '@/store/router.store'
import { useOrgBranding } from '@/plugins/organizational/hooks/use-org-branding'

export function MainLayout() {
  const { setDynamicRoutes, isLoaded } = useRouterStore()
  const [sidebarOpen, setSidebarOpen] = useState(() => {
    // 从 localStorage 中读取 sidebar 状态
    const savedState = localStorage.getItem('sidebar_state')
    return savedState ? savedState === 'true' : true // 默认展开
  })

  // 监听 sidebar 状态变化并保存到 localStorage
  useEffect(() => {
    localStorage.setItem('sidebar_state', String(sidebarOpen))
  }, [sidebarOpen])

  // 加载动态路由
  useEffect(() => {
    if (!isLoaded) {
      setDynamicRoutes().catch(console.error)
    }
  }, [isLoaded, setDynamicRoutes])

  // 标签页标题 + favicon 跟随组织品牌(依赖用字符串值,refetch 不重跑,避免覆盖各页面自设的 document.title)
  const branding = useOrgBranding()
  useEffect(() => {
    document.title = `${branding.name}-后台管理`
    const icon = document.querySelector<HTMLLinkElement>("link[rel~='icon']")
    if (icon) icon.href = branding.logo
  }, [branding.name, branding.logo])

  return (
    <SidebarProvider open={sidebarOpen} onOpenChange={setSidebarOpen}>
      <AppSidebar variant="inset" />
      <SidebarInset className="">
        <SiteHeader />
        <div className="flex flex-1 flex-col">
          <div className="@container/main flex flex-1 flex-col gap-2 ">
            <div className="flex flex-col gap-4 md:gap-6 flex-1">
              {/*
                默认给页面加 p-4 / md:p-6 —— 所以页面自己不要再叠 padding。
                需要通栏铺满（编辑器、画布、聊天这类）的页面，在自己的根元素加
                `full-bleed` 类，本层的内边距就会自动让开。
              */}
              <main className="flex-1 overflow-auto bg-background [&:not(:has(.full-bleed))]:p-4 md:[&:not(:has(.full-bleed))]:p-6 rounded-b-lg">
                <Outlet />
              </main>
            </div>
          </div>
        </div>
      </SidebarInset>
    </SidebarProvider>
  )
}
