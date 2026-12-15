import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { AgentConversationAudit } from '@/plugins/agent/components/agent-conversation-audit'
import type { SessionAuditDetail } from '@/plugins/agent/types'
import { renderWithProviders } from '@/test/render'

const apiMocks = vi.hoisted(() => ({
  getSessionAuditList: vi.fn(),
  getSessionAuditDetail: vi.fn(),
}))

vi.mock('@/plugins/agent/api', () => apiMocks)

describe('AgentConversationAudit', () => {
  beforeEach(() => {
    apiMocks.getSessionAuditList.mockResolvedValue({
      list: [
        {
          sessionID: 'session-1',
          title: '测试会话',
          agentUUID: 'agent-1',
          agentName: '测试助手',
          messageCount: 1,
          shareCount: 0,
          isPinned: false,
          isDebug: false,
          isAnonymous: false,
          createdAt: '2026-08-20 19:00:00',
          updatedAt: '2026-08-20 19:01:00',
        },
      ],
      total: 1,
      page: 1,
      pageSize: 30,
    })

    const detail: SessionAuditDetail = {
      sessionID: 'session-1',
      title: '测试会话',
      agentUUID: 'agent-1',
      agentName: '测试助手',
      isPinned: false,
      isDebug: false,
      isAnonymous: false,
      createdAt: '2026-08-20 19:00:00',
      updatedAt: '2026-08-20 19:01:00',
      messages: [
        {
          messageID: 'message-1',
          sessionID: 'session-1',
          role: 'assistant',
          content: [{ type: 'text', text: '已经生成完成' }],
          steps: [
            {
              type: 'tool',
              name: 'image_generator',
              output: JSON.stringify({
                success: true,
                image_urls: [
                  'https://example.com/generated-1.png',
                  'https://example.com/generated-2.png',
                  'https://example.com/generated-3.png',
                  'https://example.com/generated-4.png',
                ],
              }),
            },
          ],
        },
      ],
      shares: [],
    }
    apiMocks.getSessionAuditDetail.mockResolvedValue(detail)
  })

  it('在审计详情中显示持久化于生图工具步骤里的四张图片', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    renderWithProviders(<AgentConversationAudit agentUUID="agent-1" />)

    await user.click(await screen.findByText('测试会话'))

    const images = await screen.findAllByRole('img', { name: /生成图片 \d/ })
    expect(images).toHaveLength(4)
    expect(images[0]).toHaveAttribute('src', 'https://example.com/generated-1.png')
  })
})
