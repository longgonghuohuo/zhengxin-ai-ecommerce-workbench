import { useNavigate } from 'react-router-dom'
import { Button } from '@/components/ui/button'

export default function NotFoundPage() {
  const navigate = useNavigate()

  return (
    <div className="flex items-center justify-center h-screen">
      <div className="text-center">
        <h1 className="text-9xl font-bold text-muted-foreground">404</h1>
        <h2 className="text-2xl font-semibold mt-4 mb-2">页面未找到</h2>
        <p className="text-muted-foreground mb-6">您访问的页面不存在或已被移除</p>
        <Button onClick={() => navigate('/')}>返回首页</Button>
      </div>
    </div>
  )
}
