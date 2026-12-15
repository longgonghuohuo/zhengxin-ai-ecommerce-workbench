import { ImageOff } from 'lucide-react'
import { useMediaAssetPreview } from '../hooks'

interface AuthImageProps {
  assetId: number
  alt: string
  className?: string
}

// 带鉴权的素材预览:预览端点是私有路由,这里经 useMediaAssetPreview 取 blob 渲染
export const AuthImage = ({ assetId, alt, className }: AuthImageProps) => {
  const { data, isError } = useMediaAssetPreview(assetId)
  if (isError) {
    return (
      <div
        role="img"
        aria-label={alt}
        className={`text-muted-foreground bg-muted grid place-items-center ${className ?? ''}`}
      >
        <ImageOff className="h-5 w-5" />
      </div>
    )
  }
  if (!data) {
    return <div aria-hidden className={`bg-muted animate-pulse ${className ?? ''}`} />
  }
  return <img src={data} alt={alt} className={className} />
}
