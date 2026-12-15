import { Bot, Check, Wrench } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Checkbox } from '@/components/ui/checkbox'
import { cn } from '@/lib/utils'
import type { CapabilityAsset } from '../types'

const MATCH_GROUP_LABELS = {
  'primary-scene': 'S级首战',
  'category-product': '品类/产品匹配',
  channel: '渠道匹配',
  general: '通用支撑',
} as const

interface CapabilityCardProps {
  asset: CapabilityAsset
  selected: boolean
  onSelect: (selected: boolean) => void
  onView: () => void
}

export function CapabilityCard({ asset, selected, onSelect, onView }: CapabilityCardProps) {
  const Icon = asset.assetType === 'agent' ? Bot : Wrench
  return (
    <Card className={cn('group h-full transition-colors', selected && 'bg-muted')}>
      <CardContent className="flex h-full flex-col gap-4 p-4">
        <div className="flex items-start gap-3">
          <div className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-muted">
            <Icon className="size-5 text-muted-foreground" />
          </div>
          <div className="min-w-0 flex-1">
            <div className="flex items-start justify-between gap-2">
              <button type="button" onClick={onView} className="min-w-0 text-left">
                <h3 className="line-clamp-2 font-medium leading-5">{asset.name}</h3>
              </button>
              <Checkbox
                checked={selected}
                onCheckedChange={(checked) => onSelect(checked === true)}
                disabled={asset.status === 0}
                aria-label={`选择${asset.name}`}
              />
            </div>
            <div className="mt-2 flex flex-wrap gap-1.5">
              {asset.matchGroup && (
                <Badge
                  variant={asset.matchGroup === 'primary-scene' ? 'default' : 'secondary'}
                  className="font-normal"
                >
                  {MATCH_GROUP_LABELS[asset.matchGroup]}
                  {asset.matchScore > 0 && ` · ${asset.matchScore}`}
                </Badge>
              )}
              <Badge
                variant={asset.assetType === 'agent' ? 'default' : 'secondary'}
                className="font-normal"
              >
                {asset.assetType === 'agent' ? 'Agent' : 'Skill'}
              </Badge>
              <Badge variant="outline" className="font-normal">
                {asset.businessModule || '未分类'}
              </Badge>
              {asset.primaryCategory && (
                <Badge variant="outline" className="font-normal text-muted-foreground">
                  {[asset.primaryCategory, asset.secondaryCategory].filter(Boolean).join(' / ')}
                </Badge>
              )}
              {asset.status === 0 && (
                <Badge variant="outline" className="font-normal text-muted-foreground">
                  已停用
                </Badge>
              )}
            </div>
          </div>
        </div>
        <p className="line-clamp-3 text-sm leading-relaxed text-muted-foreground">
          {asset.problem || asset.description || '尚未填写能力说明'}
        </p>
        {(asset.matchReasons ?? []).length > 0 && (
          <div className="rounded-lg border border-primary/15 bg-primary/5 px-3 py-2 text-xs leading-5 text-muted-foreground">
            {(asset.matchReasons ?? []).slice(0, 2).map((reason) => (
              <p key={reason}>· {reason}</p>
            ))}
          </div>
        )}
        <div className="mt-auto space-y-2 text-xs text-muted-foreground">
          <p className="line-clamp-1">
            <span className="text-foreground">输入：</span>
            {asset.input || '待补充'}
          </p>
          <p className="line-clamp-1">
            <span className="text-foreground">输出：</span>
            {asset.output || '待补充'}
          </p>
          <div className="flex flex-wrap gap-1">
            {(asset.tags ?? []).slice(0, 4).map((tag) => (
              <span key={tag} className="rounded bg-muted px-1.5 py-0.5">
                {tag}
              </span>
            ))}
          </div>
        </div>
        <Button
          type="button"
          variant="outline"
          size="sm"
          disabled={asset.status === 0}
          onClick={() => onSelect(!selected)}
        >
          {selected ? (
            <>
              <Check className="mr-1 size-4" />
              已加入待选
            </>
          ) : asset.status === 0 ? (
            '能力已停用'
          ) : (
            '加入客户方案'
          )}
        </Button>
      </CardContent>
    </Card>
  )
}
