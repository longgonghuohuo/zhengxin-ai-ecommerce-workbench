// 检查是否为图片文件
export const isImageFile = (url: string): boolean => {
  if (!url) return false
  const imageExts = ['.jpg', '.jpeg', '.png', '.gif', '.bmp', '.webp']
  return imageExts.some((ext) => url.toLowerCase().includes(ext))
}

// 检查是否为视频文件
export const isVideoFile = (url: string): boolean => {
  if (!url) return false
  const videoExts = ['.mp4', '.webm', '.ogg', '.avi', '.mov']
  return videoExts.some((ext) => url.toLowerCase().includes(ext))
}
