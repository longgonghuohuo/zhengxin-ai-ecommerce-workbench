import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { AuditMessageBody } from '@/plugins/agent/components/audit-message-body'
import type { AuditMessage } from '@/plugins/agent/types'
import { extractAuditMessageContent } from '@/plugins/agent/utils/audit-message-content'

const baseMessage: AuditMessage = {
  messageID: 'message-1',
  sessionID: 'session-1',
  role: 'assistant',
}

describe('AuditMessageBody', () => {
  it('兼容消息图片与生图步骤，并去重和拒绝不安全协议', () => {
    const result = extractAuditMessageContent({
      ...baseMessage,
      content: [
        { type: 'text', text: '生成完成' },
        { type: 'image_url', image_url: { URL: 'https://example.com/input.png' } },
        { type: 'image_url', image_url: { url: 'https://example.com/input.png' } },
        { type: 'image_url', url: 'javascript:alert(1)' },
        { type: 'image_url', url: 'data:image/svg+xml,<svg onload="alert(1)" />' },
      ],
      steps: [
        {
          type: 'tool',
          name: 'image_generator',
          output: JSON.stringify({
            success: true,
            image_urls: [
              'https://example.com/generated-1.png',
              'https://example.com/generated-2.png',
            ],
            image_url: 'https://example.com/generated-2.png',
          }),
        },
      ],
    })

    expect(result.text).toBe('生成完成')
    expect(result.images).toEqual([
      { url: 'https://example.com/input.png', alt: '消息图片 1' },
      { url: 'https://example.com/generated-1.png', alt: '生成图片 1' },
      { url: 'https://example.com/generated-2.png', alt: '生成图片 2' },
    ])
  })

  it('图片加载失败时显示降级提示', () => {
    render(
      <AuditMessageBody
        message={{
          ...baseMessage,
          content: [{ type: 'image_url', image_url: { url: 'https://example.com/broken.png' } }],
        }}
      />
    )

    fireEvent.error(screen.getByRole('img', { name: '消息图片 1' }))

    expect(screen.getByText('图片加载失败')).toBeInTheDocument()
  })

  it('点击缩略图可打开大图预览', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    render(
      <AuditMessageBody
        message={{
          ...baseMessage,
          steps: [
            {
              type: 'tool',
              name: 'image_generator',
              output: { image_url: 'https://example.com/preview.png' },
            },
          ],
        }}
      />
    )

    await user.click(screen.getByRole('img', { name: '生成图片 1' }))

    expect(await screen.findByRole('img', { name: '生成图片 1预览' })).toHaveAttribute(
      'src',
      'https://example.com/preview.png'
    )
  })
})
