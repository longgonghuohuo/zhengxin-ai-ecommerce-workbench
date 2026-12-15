/**
 * 当前登录组织的有效品牌(名称+Logo)
 *
 * 解析规则(后端已处理):本组织设置了 Logo 用本组织,否则回落顶级公司节点。
 * 全链路未设置(或未登录/请求失败)时回落系统默认 BRAND,保证侧栏/顶栏永远有品牌可显示。
 */

import { useQuery } from '@tanstack/react-query'
import { useAuthStore } from '@/store/auth.store'
import { BRAND } from '@/config/brand'
import { getOrgBranding } from '../api/organization'

export function useOrgBranding() {
  const isAuthenticated = useAuthStore((state) => state.isAuthenticated)
  // 后端按 JWT 里的组织解析品牌,结果随登录组织变化,必须并入 queryKey,
  // 否则切换组织后 staleTime 内会读到上一个组织的品牌缓存
  const orgId = useAuthStore((state) => state.user?.org_id ?? null)

  const { data } = useQuery({
    queryKey: ['orgBranding', orgId],
    queryFn: getOrgBranding,
    enabled: isAuthenticated,
    staleTime: 5 * 60 * 1000,
    retry: false,
  })

  return {
    name: data?.name || BRAND.name,
    /** 英文名:组织未设置英文名时回落组织中文名,再回落系统默认英文名 */
    nameEn: data?.nameEn || data?.name || BRAND.nameEn,
    logo: data?.logo || BRAND.logo,
    /** 是否为组织自定义品牌(false=系统默认 BRAND) */
    isCustom: !!data?.logo,
  }
}
