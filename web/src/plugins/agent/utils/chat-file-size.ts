export const CHAT_IMAGE_MAX_SIZE_MB = 10
export const CHAT_ATTACHMENT_MAX_SIZE_MB = 50

const BYTES_PER_MB = 1024 * 1024

type ChatFileSizeInput = Pick<File, 'size' | 'type'>

export const getChatFileSizeLimitMB = (mimeType: string): number =>
  mimeType.startsWith('image/') ? CHAT_IMAGE_MAX_SIZE_MB : CHAT_ATTACHMENT_MAX_SIZE_MB

export const isChatFileWithinSizeLimit = (file: ChatFileSizeInput): boolean =>
  file.size <= getChatFileSizeLimitMB(file.type) * BYTES_PER_MB
