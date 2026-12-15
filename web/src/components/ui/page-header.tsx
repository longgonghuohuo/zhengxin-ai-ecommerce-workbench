import React from 'react'
import { cn } from '@/lib/utils'

interface PageHeaderProps {
  title: string
  description?: string
  children?: React.ReactNode
  className?: string
}

/**
 * 页面头部组件 - 响应式设计
 * 桌面端：左侧标题描述，右侧操作按钮
 * 移动端：上下布局，避免挤压
 */
export function PageHeader({ title, description, children, className }: PageHeaderProps) {
  return (
    <div
      className={cn(
        // 基础布局
        'flex flex-col gap-4',
        // 移动端：上下布局
        'sm:flex-row sm:items-center sm:justify-between sm:gap-0',
        className
      )}
    >
      {/* 标题和描述部分 */}
      <div className="flex-1 min-w-0">
        <h1 className="text-2xl font-bold tracking-tight sm:text-3xl">{title}</h1>
        {description && (
          <p className="text-muted-foreground mt-1 text-sm sm:text-base">{description}</p>
        )}
      </div>

      {/* 操作按钮部分 */}
      {children && (
        <div className="flex w-full flex-wrap gap-2 sm:ml-4 sm:w-auto sm:flex-nowrap">
          {children}
        </div>
      )}
    </div>
  )
}
