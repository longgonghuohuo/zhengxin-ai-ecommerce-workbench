import React from 'react'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { AlertTriangle, ArrowLeft, Home } from 'lucide-react'
import { useNavigate } from 'react-router-dom'

interface PlaceholderPageProps {
  title?: string
  message?: string
  showBackButton?: boolean
  showHomeButton?: boolean
}

const PlaceholderPage: React.FC<PlaceholderPageProps> = ({
  title = '页面开发中',
  message = '该页面正在开发中，敬请期待。',
  showBackButton = true,
  showHomeButton = true,
}) => {
  const navigate = useNavigate()

  const handleGoBack = () => {
    navigate(-1)
  }

  const handleGoHome = () => {
    // 走 `/` 让 getDefaultHomePath 决定落点（defaultMenu 菜单）；仓库里并没有 /dashboard 路由。
    navigate('/')
  }

  return (
    <div className="container mx-auto p-6 flex items-center justify-center min-h-[60vh]">
      <Card className="w-full max-w-md text-center">
        <CardHeader>
          <div className="flex justify-center mb-4">
            <AlertTriangle className="h-16 w-16 text-yellow-500" />
          </div>
          <CardTitle className="text-2xl font-bold">{title}</CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          <p className="text-muted-foreground">{message}</p>

          <div className="flex gap-3 justify-center">
            {showBackButton && (
              <Button variant="outline" onClick={handleGoBack} className="flex items-center gap-2">
                <ArrowLeft className="h-4 w-4" />
                返回
              </Button>
            )}
            {showHomeButton && (
              <Button onClick={handleGoHome} className="flex items-center gap-2">
                <Home className="h-4 w-4" />
                首页
              </Button>
            )}
          </div>
        </CardContent>
      </Card>
    </div>
  )
}

export default PlaceholderPage
