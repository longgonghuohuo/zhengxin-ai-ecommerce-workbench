import { ArrowLeft } from 'lucide-react'
import { useNavigate } from 'react-router-dom'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Breadcrumb } from '@/lib/router'
import { cn } from '@/lib/utils'
import type { PageContainerProps } from './types'

/**
 * 页面容器组件
 * 提供统一的页面布局、标题、面包屑和操作按钮
 */
export function PageContainer({
  title,
  description,
  showBreadcrumb = true,
  breadcrumbItems,
  actions,
  children,
  className,
  useCard = false,
  showBack = false,
  onBack,
}: PageContainerProps) {
  const navigate = useNavigate()

  const handleBack = () => {
    if (onBack) {
      onBack()
    } else {
      navigate(-1)
    }
  }

  const headerContent = (
    <>
      {/* 面包屑导航 */}
      {showBreadcrumb && (
        <div className="mb-4">
          <Breadcrumb items={breadcrumbItems} />
        </div>
      )}

      {/* 页面标题和操作 */}
      {(title || actions || showBack) && (
        <div className="flex items-center justify-between mb-6">
          <div className="flex items-center gap-3">
            {/* 返回按钮 */}
            {showBack && (
              <Button variant="ghost" size="icon" onClick={handleBack} className="shrink-0">
                <ArrowLeft className="h-4 w-4" />
              </Button>
            )}

            {/* 标题和描述 */}
            {title && (
              <div>
                <h1 className="text-2xl font-bold tracking-tight">{title}</h1>
                {description && <p className="text-muted-foreground mt-1">{description}</p>}
              </div>
            )}
          </div>

          {/* 操作按钮 */}
          {actions && <div className="flex items-center gap-2">{actions}</div>}
        </div>
      )}
    </>
  )

  if (useCard) {
    return (
      <div className={cn('space-y-6', className)}>
        {headerContent}
        <Card>
          {title && (
            <CardHeader>
              <CardTitle>{title}</CardTitle>
              {description && <CardDescription>{description}</CardDescription>}
            </CardHeader>
          )}
          <CardContent>{children}</CardContent>
        </Card>
      </div>
    )
  }

  return (
    <div className={cn('space-y-6', className)}>
      {headerContent}
      <div className="flex-1">{children}</div>
    </div>
  )
}

/**
 * 简化版页面容器
 * 只包含标题和内容
 */
export function SimplePageContainer({
  title,
  children,
  className,
}: {
  title?: string
  children: React.ReactNode
  className?: string
}) {
  return (
    <PageContainer title={title} showBreadcrumb={false} className={className}>
      {children}
    </PageContainer>
  )
}

/**
 * 卡片页面容器
 * 内容包装在卡片中
 */
export function CardPageContainer({
  title,
  description,
  children,
  actions,
  className,
}: {
  title?: string
  description?: string
  children: React.ReactNode
  actions?: React.ReactNode
  className?: string
}) {
  return (
    <PageContainer
      title={title}
      description={description}
      actions={actions}
      useCard={true}
      className={className}
    >
      {children}
    </PageContainer>
  )
}
