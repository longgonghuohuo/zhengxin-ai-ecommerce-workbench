import { useEffect, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Skeleton } from '@/components/ui/skeleton'
import { downloadAsset } from '../api'
import { useLowAngleIdentity } from '../hooks'
export function AuthImage({
  assetId,
  alt,
  className,
}: {
  assetId: number
  alt: string
  className?: string
}) {
  const identity = useLowAngleIdentity()
  const query = useQuery({
    queryKey: ['low-angle', identity, 'asset', assetId],
    queryFn: () => downloadAsset(assetId),
    enabled: !!identity,
    staleTime: Infinity,
  })
  const [preview, setPreview] = useState<{ blob: Blob; url: string } | null>(null)
  useEffect(() => {
    if (!query.data) return
    const url = URL.createObjectURL(query.data)
    setPreview({ blob: query.data, url })
    return () => URL.revokeObjectURL(url)
  }, [query.data])
  if (query.isError)
    return (
      <span
        role="img"
        aria-label={`${alt}加载失败`}
        className={`grid place-items-center bg-muted text-xs text-destructive ${className ?? ''}`}
      >
        图片加载失败
      </span>
    )
  if (!preview || preview.blob !== query.data) return <Skeleton className={className} />
  return <img src={preview.url} alt={alt} className={className} />
}
