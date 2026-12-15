/**
 * 通知渠道选择器（通知中心统一组件）
 *
 * 任何"要把某内容推到通知中心"的功能都复用此组件，别再各自 useNotifyChannels + 手撸 checkbox/过滤。
 * - 自取渠道列表(useChannels)，带品牌图标 + 类型标签(飞书/企微/钉钉/邮箱)，不再按类型过滤。
 * - 语义："不选 = 推所有已启用渠道"(与后端 notify.Send 的 ChannelIDs 为空=全部启用 对齐)。
 * - 值就是 channel ID 数组，直接存进各功能的配置、发送时透传给 notify.Send{ChannelIDs}。
 *
 * 用法：<NotificationChannelPicker value={channelIds} onChange={setChannelIds} />
 */
import { Checkbox } from '@/components/ui/checkbox'
import { cn } from '@/lib/utils'
import { useChannels } from '../hooks'
import { getChannelMeta } from './channel-icons'

interface NotificationChannelPickerProps {
  /** 已选渠道ID；空数组 = 推所有已启用渠道 */
  value: number[]
  onChange: (ids: number[]) => void
  className?: string
  disabled?: boolean
  /** 隐藏底部"不选=所有启用"说明 */
  hideAllHint?: boolean
}

export const NotificationChannelPicker = ({
  value,
  onChange,
  className,
  disabled,
  hideAllHint,
}: NotificationChannelPickerProps) => {
  const { data: channels, isLoading } = useChannels()
  const list = channels ?? []

  const toggle = (id: number) =>
    onChange(value.includes(id) ? value.filter((x) => x !== id) : [...value, id])

  if (isLoading) {
    return <div className="text-muted-foreground text-xs">加载渠道…</div>
  }
  if (list.length === 0) {
    return (
      <div className="text-muted-foreground/80 text-[11px]">
        还没有通知渠道 —— 去「通知中心 · 渠道」配置后即可选择
      </div>
    )
  }

  return (
    <div className={cn('flex flex-wrap items-center gap-x-3 gap-y-1.5', className)}>
      {list.map((ch) => {
        const meta = getChannelMeta(ch.type)
        const Icon = meta.Icon
        const selected = value.includes(ch.ID)
        return (
          <label
            key={ch.ID}
            className={cn(
              'flex cursor-pointer items-center gap-1.5 text-xs',
              (!ch.enabled || disabled) && 'opacity-50',
            )}
          >
            <Checkbox
              checked={selected}
              disabled={disabled}
              onCheckedChange={() => toggle(ch.ID)}
            />
            <Icon className="h-3.5 w-3.5 shrink-0" />
            <span className="truncate">{ch.name}</span>
            <span className="bg-muted text-muted-foreground rounded px-1 text-[9px]">
              {meta.label}
            </span>
            {!ch.enabled && (
              <span className="text-muted-foreground text-[9px]">已停用</span>
            )}
          </label>
        )
      })}
      {!hideAllHint && (
        <span className="text-muted-foreground/70 text-[10px]">
          不选 = 推所有已启用渠道
        </span>
      )}
    </div>
  )
}
