import type { AssetVersionItem, AssetVersionStatus, DetailGenerationStatus } from '../types'

export const VERSION_STATUS_LABELS: Record<AssetVersionStatus, string> = {
  draft: '草稿',
  active: '当前启用',
  archived: '已归档',
}

export const GENERATION_STATUS_LABELS: Record<DetailGenerationStatus, string> = {
  queued: '排队中',
  processing: '生成中',
  succeeded: '已生成',
  failed: '生成失败',
}

export const formatPercent = (value: number) => `${(value * 100).toFixed(2)}%`

export const formatGMV = (cents: number) =>
  new Intl.NumberFormat('zh-CN', { style: 'currency', currency: 'CNY' }).format(cents / 100)

export const rankConclusion = (predictionRank: number | null, actualRank: number | null) => {
  if (predictionRank === null || actualRank === null) return '等待预测和真实数据形成对照'
  const delta = predictionRank - actualRank
  if (delta === 0) return '预测排序与真实 CTR 排序一致'
  if (delta > 0) return `真实表现比预测高 ${delta} 位，可提炼有效视觉特征`
  return `真实表现比预测低 ${Math.abs(delta)} 位，建议复盘流量与商品承接`
}

const newestFirst = (versions: AssetVersionItem[]) =>
  [...versions].sort((left, right) => right.version - left.version || right.ID - left.ID)

export const pickCTRVersionPrefill = (
  versions: AssetVersionItem[],
  requestedIds: number[],
  limit = 10
) => {
  const byId = new Map(versions.map((version) => [version.ID, version]))
  const requested = requestedIds.flatMap((id) => {
    const version = byId.get(id)
    return version ? [version] : []
  })
  const candidates = requested.length
    ? requested
    : newestFirst(versions).filter((version) => version.status !== 'archived')
  const seenAssets = new Set<number>()
  return candidates
    .filter((version) => {
      if (seenAssets.has(version.mediaAssetId)) return false
      seenAssets.add(version.mediaAssetId)
      return true
    })
    .slice(0, limit)
}

export const resolveCTRVersionIDs = (
  assetIds: number[],
  versions: AssetVersionItem[],
  requestedIds: number[]
): number[] | undefined => {
  const byId = new Map(versions.map((version) => [version.ID, version]))
  const preferredByAsset = new Map<number, number>()
  for (const id of requestedIds) {
    const version = byId.get(id)
    if (version && !preferredByAsset.has(version.mediaAssetId)) {
      preferredByAsset.set(version.mediaAssetId, version.ID)
    }
  }
  for (const version of newestFirst(versions)) {
    if (!preferredByAsset.has(version.mediaAssetId)) {
      preferredByAsset.set(version.mediaAssetId, version.ID)
    }
  }
  const resolved = assetIds.map((assetId) => preferredByAsset.get(assetId))
  return resolved.every((id): id is number => id !== undefined) ? resolved : undefined
}
