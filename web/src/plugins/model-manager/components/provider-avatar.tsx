/**
 * Provider Avatar 组件
 * 显示 Provider 的 Logo 或首字母
 */
import { cn } from '@/lib/utils'
import { getProviderLogo, generateColorFromName, getInitials, matchProviderByName } from '../config/providers'

interface ProviderAvatarProps {
  /** Provider ID 或名称 */
  provider: string
  /** 尺寸 */
  size?: 'xs' | 'sm' | 'md' | 'lg' | 'xl'
  /** 自定义 className */
  className?: string
  /** 是否显示边框 */
  bordered?: boolean
}

const sizeMap = {
  xs: 'h-5 w-5',
  sm: 'h-6 w-6',
  md: 'h-8 w-8',
  lg: 'h-10 w-10',
  xl: 'h-12 w-12',
}

const textSizeMap = {
  xs: 'text-[10px]',
  sm: 'text-xs',
  md: 'text-sm',
  lg: 'text-base',
  xl: 'text-lg',
}

export function ProviderAvatar({
  provider,
  size = 'md',
  className,
  bordered = false,
}: ProviderAvatarProps) {
  // 尝试匹配已知的 Provider；未匹配(如 KIE/Suno)则按原始类型名直接取 logo
  const matchedProvider = matchProviderByName(provider)
  const logo = (matchedProvider ? getProviderLogo(matchedProvider.id) : '') || getProviderLogo(provider)
  const displayName = matchedProvider?.name || provider

  if (logo) {
    return (
      <div
        className={cn(
          'rounded-full overflow-hidden flex-shrink-0 bg-muted',
          sizeMap[size],
          bordered && 'ring-2 ring-border',
          className
        )}
      >
        <img
          src={logo}
          alt={displayName}
          className="h-full w-full object-cover"
        />
      </div>
    )
  }

  // 没有 Logo 时显示首字母
  const backgroundColor = generateColorFromName(displayName)

  return (
    <div
      className={cn(
        'rounded-full flex items-center justify-center flex-shrink-0 text-white font-medium',
        sizeMap[size],
        textSizeMap[size],
        bordered && 'ring-2 ring-border',
        className
      )}
      style={{ backgroundColor }}
    >
      {getInitials(displayName)}
    </div>
  )
}

/**
 * Provider Logo 选择器中的 Logo 项
 */
interface ProviderLogoItemProps {
  providerId: string
  name: string
  logo: string
  selected?: boolean
  onClick?: () => void
}

export function ProviderLogoItem({
  providerId,
  name,
  logo,
  selected,
  onClick,
}: ProviderLogoItemProps) {
  return (
    <button
      type="button"
      onClick={onClick}
      className={cn(
        'flex flex-col items-center gap-1.5 p-3 rounded-lg transition-all',
        'hover:bg-accent hover:text-accent-foreground',
        'focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2',
        selected && 'bg-accent ring-2 ring-primary'
      )}
    >
      <div className="h-10 w-10 rounded-full overflow-hidden bg-muted">
        {logo ? (
          <img src={logo} alt={name} className="h-full w-full object-cover" />
        ) : (
          <div
            className="h-full w-full flex items-center justify-center text-white font-medium"
            style={{ backgroundColor: generateColorFromName(name) }}
          >
            {getInitials(name)}
          </div>
        )}
      </div>
      <span className="text-xs font-medium truncate max-w-[60px]">{name}</span>
    </button>
  )
}
