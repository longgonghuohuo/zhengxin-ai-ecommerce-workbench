// 带 Provider 的 render：插件里的组件基本都直接或间接用 TanStack Query
// （列表在拉数据、下拉在拉选项、按钮挂着 mutation），
// 少一个 QueryClientProvider 就是一句 "No QueryClient set" 的红字，跟被测逻辑毫无关系。
import type { ReactElement, ReactNode } from 'react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, type RenderOptions } from '@testing-library/react'

/** retry:false 很关键——默认 3 次重试会让「接口失败」的用例白等好几秒 */
export const makeQueryClient = () =>
  new QueryClient({
    defaultOptions: {
      queries: { retry: false, gcTime: 0, staleTime: 0 },
      mutations: { retry: false },
    },
  })

export const renderWithProviders = (ui: ReactElement, options?: RenderOptions) => {
  const client = makeQueryClient()
  const Wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={client}>{children}</QueryClientProvider>
  )
  return { client, ...render(ui, { wrapper: Wrapper, ...options }) }
}
