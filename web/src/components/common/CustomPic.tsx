import React, { useState } from 'react'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { User, X } from 'lucide-react'
import { getUrl } from '@/utils'

interface CustomPicProps {
  picType?: 'avatar' | 'img' | 'file'
  picSrc?: string
  preview?: boolean
  userInfo?: {
    headerImg?: string
  }
  size?: number
  className?: string
}

const CustomPic: React.FC<CustomPicProps> = ({
  picType = 'avatar',
  picSrc = '',
  preview = false,
  userInfo,
  size = 30,
  className,
}) => {
  const [showPreview, setShowPreview] = useState(false)
  const [imageError, setImageError] = useState(false)

  // 获取头像URL
  const getAvatarUrl = () => {
    if (picSrc !== '') {
      return getUrl(picSrc)
    } else {
      const headerImg = userInfo?.headerImg || ''
      return getUrl(headerImg)
    }
  }

  // 获取文件URL
  const getFileUrl = () => {
    return getUrl(picSrc)
  }

  const avatarUrl = getAvatarUrl()
  const fileUrl = getFileUrl()

  const handleImageError = () => {
    setImageError(true)
  }

  const handleImageLoad = () => {
    setImageError(false)
  }

  const renderAvatar = () => (
    <Avatar style={{ width: size, height: size }} className={className}>
      <AvatarImage
        src={avatarUrl || ''}
        alt="头像"
        onError={handleImageError}
        onLoad={handleImageLoad}
      />
      <AvatarFallback>
        <User className="w-4 h-4" />
      </AvatarFallback>
    </Avatar>
  )

  const renderImage = () => (
    <img
      src={avatarUrl || ''}
      alt="头像"
      className={`avatar ${className || ''}`}
      style={{ width: size, height: size }}
      onError={handleImageError}
      onLoad={handleImageLoad}
    />
  )

  const renderFile = () => (
    <>
      <img
        src={fileUrl}
        alt="文件预览"
        className={`file cursor-pointer ${className || ''}`}
        style={{ width: 80, height: 80 }}
        onClick={() => preview && setShowPreview(true)}
        onError={handleImageError}
        onLoad={handleImageLoad}
      />

      {/* 预览模态框 */}
      {showPreview && preview && fileUrl && (
        <div
          className="fixed inset-0 bg-black bg-opacity-75 flex items-center justify-center z-50"
          onClick={() => setShowPreview(false)}
        >
          <div className="relative max-w-4xl max-h-4xl">
            <img src={fileUrl} alt="预览图" className="max-w-full max-h-full object-contain" />
            <button
              className="absolute top-4 right-4 text-white hover:text-muted-foreground transition-colors"
              onClick={() => setShowPreview(false)}
            >
              <X className="w-8 h-8" />
            </button>
          </div>
        </div>
      )}
    </>
  )

  return (
    <span className="headerAvatar flex justify-center items-center mr-2">
      {picType === 'avatar' && renderAvatar()}
      {picType === 'img' && renderImage()}
      {picType === 'file' && renderFile()}
    </span>
  )
}

export default CustomPic
