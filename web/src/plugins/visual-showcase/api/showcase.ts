import service from '@/lib/axios'
import type { CustomAxiosRequestConfig } from '@/lib/axios'
import type {
  CreateShowcaseRequest,
  Showcase,
  ShowcaseSide,
  UpdateShowcaseRequest,
} from '../types'
const PREFIX = '/visualShowcase'
export const getShowcaseList = async (
  pluginKey: string,
  includeHidden = false
): Promise<Showcase[]> =>
  // 案例区是附属展示：角色未授权（403）时由组件静默隐藏，不让拦截器弹全局错误。
  (await service.get<never, Showcase[]>(`${PREFIX}/getShowcaseList`, {
    params: { pluginKey, includeHidden },
    donNotShowError: true,
  } as CustomAxiosRequestConfig)) ?? []
export const showcaseAssetURL = (id: number, side: ShowcaseSide): string =>
  `${import.meta.env.VITE_BASE_API || '/api'}${PREFIX}/getShowcaseAsset?id=${encodeURIComponent(id)}&side=${side}`
export const createShowcase = async (input: CreateShowcaseRequest): Promise<Showcase> =>
  service.post(`${PREFIX}/createShowcase`, input)
export const updateShowcase = async (input: UpdateShowcaseRequest): Promise<Showcase> =>
  service.post(`${PREFIX}/updateShowcase`, input)
export const deleteShowcase = async (id: number): Promise<void> => {
  await service.post(`${PREFIX}/deleteShowcase`, { id })
}
