import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  MediaAsset,
  MediaAssetListSearch,
  UploadMediaAssetsInput,
  UploadMediaAssetsResult,
} from '../types'

const PREFIX = '/mediaLibrary'

export const getMediaAssetList = async (
  params: MediaAssetListSearch
): Promise<PageResult<MediaAsset>> => {
  const result = await service.get<never, PageResult<MediaAsset>>(`${PREFIX}/getAssetList`, {
    params,
  })
  return {
    ...result,
    list: result?.list ?? [],
    total: result?.total ?? 0,
    page: result?.page ?? params.page,
    pageSize: result?.pageSize ?? params.pageSize,
  }
}

export const uploadMediaAssets = async (
  input: UploadMediaAssetsInput
): Promise<UploadMediaAssetsResult> => {
  const formData = new FormData()
  input.files.forEach((file) => formData.append('files', file))
  if (input.collectionId) {
    formData.append('collectionId', String(input.collectionId))
  }
  const result = await service.post<never, UploadMediaAssetsResult>(
    `${PREFIX}/uploadAssets`,
    formData,
    { headers: { 'Content-Type': 'multipart/form-data' } }
  )
  return { items: result?.items ?? [] }
}
