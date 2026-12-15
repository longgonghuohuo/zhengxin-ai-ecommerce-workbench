import { ImageOff } from 'lucide-react'
import { TaskImagePreview } from './task-image-preview'
import type { ApparelTaskAssetView } from '../types'

interface TaskInputAssetsProps {
  assets: ApparelTaskAssetView[]
  roleOrder?: string[]
  /** 用户当时填的补充要求，和素材一起才构成完整的「当初我提交了什么」。 */
  userInstruction?: string
}

interface AssetGroup {
  role: string
  roleTitle: string
  assets: ApparelTaskAssetView[]
}

/**
 * 按角色分组，组内按 position 升序 —— 这个顺序就是提示词里的图序，
 * 回溯时用户能对上「图1 是哪张」。
 */
const groupByRole = (assets: ApparelTaskAssetView[], roleOrder: string[]): AssetGroup[] => {
  const groups: AssetGroup[] = []
  for (const asset of assets) {
    const existing = groups.find((group) => group.role === asset.role)
    if (existing) {
      existing.assets.push(asset)
      continue
    }
    groups.push({ role: asset.role, roleTitle: asset.roleTitle || asset.role, assets: [asset] })
  }
  for (const group of groups) {
    group.assets.sort((left, right) => left.position - right.position)
  }
  const rank = (role: string) => {
    const index = roleOrder.indexOf(role)
    return index < 0 ? roleOrder.length : index
  }
  return groups.sort((left, right) => rank(left.role) - rank(right.role))
}

/** 生成记录里回溯这次任务的全部输入：源图、参考图与补充要求。 */
export const TaskInputAssets = ({
  assets,
  userInstruction,
  roleOrder = [],
}: TaskInputAssetsProps) => {
  const groups = groupByRole(assets ?? [], roleOrder)
  const instruction = userInstruction?.trim()

  if (groups.length === 0 && !instruction) {
    return (
      <section className="bg-card rounded-2xl border p-4">
        <h3 className="text-sm font-semibold">输入素材</h3>
        <p className="text-muted-foreground mt-2 text-xs">这个任务没有留下可回溯的输入素材。</p>
      </section>
    )
  }

  return (
    <section className="bg-card space-y-4 rounded-2xl border p-4">
      <div className="space-y-1">
        <h3 className="text-sm font-semibold">输入素材</h3>
        <p className="text-muted-foreground text-xs">
          本任务的所有结果共用以下素材，点击图片可放大对照。
        </p>
      </div>
      {groups.length === 0 && (
        <p className="text-muted-foreground text-xs">这个任务没有留下可回溯的输入素材。</p>
      )}

      {groups.map((group) => (
        <div key={group.role} className="space-y-2">
          <div className="flex items-baseline gap-2">
            <span className="text-sm font-medium">{group.roleTitle}</span>
            <span className="text-muted-foreground text-xs">{group.assets.length} 张</span>
          </div>
          <div className="grid grid-cols-2 gap-3 sm:grid-cols-3">
            {group.assets.map((asset, index) => {
              const label = `${group.roleTitle} · 图 ${index + 1}`
              return (
                <figure key={`${asset.assetId}-${asset.position}`} className="min-w-0 space-y-1.5">
                  <div className="bg-muted relative h-44 overflow-hidden rounded-xl border sm:h-48">
                    {asset.name ? (
                      <TaskImagePreview assetId={asset.assetId} title={label} />
                    ) : (
                      <div className="text-muted-foreground flex h-full flex-col items-center justify-center gap-2 p-2 text-center">
                        <ImageOff className="h-5 w-5" />
                        <span className="text-xs">素材不可用或已删除</span>
                      </div>
                    )}
                  </div>
                  <figcaption className="text-xs">
                    <p className="font-medium">{label}</p>
                    {asset.name && (
                      <p className="text-muted-foreground truncate" title={asset.name}>
                        {asset.name}
                      </p>
                    )}
                  </figcaption>
                </figure>
              )
            })}
          </div>
        </div>
      ))}

      {instruction && (
        <div className="space-y-1">
          <span className="text-sm font-medium">补充要求</span>
          <p className="text-muted-foreground whitespace-pre-wrap break-words rounded-xl border border-dashed p-3 text-xs leading-6">
            {instruction}
          </p>
        </div>
      )}
    </section>
  )
}
