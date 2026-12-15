import { useEffect } from 'react'
import { useNavigate } from 'react-router-dom'

export default function ReloadPage() {
  const navigate = useNavigate()

  useEffect(() => {
    // 重新加载页面
    window.location.reload()
  }, [])

  return (
    <div className="flex items-center justify-center h-screen">
      <div className="text-center">
        <h1 className="text-2xl font-bold mb-2">页面重新加载中...</h1>
        <p className="text-muted-foreground">请稍候</p>
      </div>
    </div>
  )
}
