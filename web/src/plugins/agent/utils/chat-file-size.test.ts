import { describe, expect, it } from 'vitest'
import {
  CHAT_ATTACHMENT_MAX_SIZE_MB,
  CHAT_IMAGE_MAX_SIZE_MB,
  getChatFileSizeLimitMB,
  isChatFileWithinSizeLimit,
} from './chat-file-size'

const MB = 1024 * 1024

describe('chat file size limits', () => {
  it('keeps images on the 10MB safety limit', () => {
    expect(getChatFileSizeLimitMB('image/png')).toBe(CHAT_IMAGE_MAX_SIZE_MB)
    expect(isChatFileWithinSizeLimit({ type: 'image/png', size: 10 * MB })).toBe(true)
    expect(isChatFileWithinSizeLimit({ type: 'image/png', size: 10 * MB + 1 })).toBe(false)
  })

  it('allows spreadsheet and unknown attachment MIME types up to 50MB', () => {
    expect(getChatFileSizeLimitMB('application/vnd.openxmlformats-officedocument.spreadsheetml.sheet')).toBe(
      CHAT_ATTACHMENT_MAX_SIZE_MB
    )
    expect(isChatFileWithinSizeLimit({ type: '', size: 50 * MB })).toBe(true)
    expect(isChatFileWithinSizeLimit({ type: '', size: 50 * MB + 1 })).toBe(false)
  })
})
