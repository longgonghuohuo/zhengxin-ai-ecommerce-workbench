/**
 * FeaturePanel - Dify 风格的配置面板卡片组件
 * 统一的面板样式：圆角、边框、标题区域、内容区域
 */
import { cn } from '@/lib/utils'
import type { ReactNode } from 'react'

interface FeaturePanelProps {
  title: ReactNode
  headerRight?: ReactNode
  children: ReactNode
  className?: string
  noBodySpacing?: boolean
  hasHeaderBottomBorder?: boolean
}

export function FeaturePanel({
  title,
  headerRight,
  children,
  className,
  noBodySpacing = false,
  hasHeaderBottomBorder = false,
}: FeaturePanelProps) {
  return (
    <div
      className={cn(
        'rounded-xl border border-border/80 bg-card pb-3 shadow-xs',
        className
      )}
    >
      {/* Header */}
      <div
        className={cn(
          'flex h-11 items-center justify-between px-4 pt-2',
          hasHeaderBottomBorder && 'border-b'
        )}
      >
        <div className="flex items-center gap-2 text-sm font-medium">
          {title}
        </div>
        {headerRight && (
          <div className="flex items-center gap-1">{headerRight}</div>
        )}
      </div>

      {/* Body */}
      <div className={cn('mt-1', !noBodySpacing && 'px-4')}>
        {children}
      </div>
    </div>
  )
}

/**
 * OperationBtn - 操作按钮组件
 * 用于面板头部的添加、编辑等操作
 */
interface OperationBtnProps {
  type: 'add' | 'edit'
  actionName?: string
  onClick?: () => void
  disabled?: boolean
}

export function OperationBtn({
  type,
  actionName,
  onClick,
  disabled = false,
}: OperationBtnProps) {
  const defaultLabels = {
    add: '添加',
    edit: '编辑',
  }

  return (
    <button
      type="button"
      onClick={onClick}
      disabled={disabled}
      className={cn(
        'flex h-7 cursor-pointer select-none items-center gap-1.5 rounded-md px-2.5 text-xs',
        'text-primary hover:bg-primary/10',
        'transition-colors',
        disabled && 'cursor-not-allowed opacity-50'
      )}
    >
      {type === 'add' && (
        <svg className="h-3.5 w-3.5" viewBox="0 0 16 16" fill="none">
          <path
            d="M8 3v10M3 8h10"
            stroke="currentColor"
            strokeWidth="1.5"
            strokeLinecap="round"
          />
        </svg>
      )}
      {type === 'edit' && (
        <svg className="h-3.5 w-3.5" viewBox="0 0 16 16" fill="none">
          <path
            d="M11.5 2.5l2 2-8 8H3.5v-2l8-8z"
            stroke="currentColor"
            strokeWidth="1.5"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </svg>
      )}
      <span>{actionName || defaultLabels[type]}</span>
    </button>
  )
}
