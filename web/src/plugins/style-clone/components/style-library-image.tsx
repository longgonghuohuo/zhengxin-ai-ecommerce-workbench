import { useState } from 'react'
import { ImageOff } from 'lucide-react'
import { cn } from '@/lib/utils'

interface StyleLibraryImageProps {
  src?: string
  alt: string
  className?: string
}

const ImageContent = ({ src, alt, className }: StyleLibraryImageProps) => {
  const [failed, setFailed] = useState(false)
  const url = src?.startsWith('/style-library/')
    ? `${import.meta.env.BASE_URL}${src.slice(1)}`
    : src
  return url && !failed ? (
    <img
      src={url}
      alt={alt}
      loading="lazy"
      onError={() => setFailed(true)}
      className={cn('w-full object-cover', className)}
    />
  ) : (
    <div
      role="img"
      aria-label={`${alt}：图片暂不可用`}
      className={cn(
        'flex w-full flex-col items-center justify-center gap-2 bg-muted text-xs text-muted-foreground',
        className
      )}
    >
      <ImageOff className="h-6 w-6" />
      图片暂不可用
    </div>
  )
}

export const StyleLibraryImage = (props: StyleLibraryImageProps) => (
  <ImageContent key={props.src} {...props} />
)
