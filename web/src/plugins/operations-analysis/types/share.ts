import type { ChatMessagePart } from '@/plugins/agent/types/chat'
import type { MemberKey } from './team'

export type ShareScope = 'project' | 'conversation'

export interface CreateProjectShareRequest {
  projectID: number
  includeConversations: boolean
}

export interface ShareItem {
  id: number
  scope: ShareScope
  token: string
  shareURL: string
  expiresAt: string
  revokedAt?: string
  createdAt: string
}

export interface SharePreviewMessage {
  role: 'user' | 'assistant'
  agentName?: string
  content: string | ChatMessagePart[]
  createdAt: string
}

export interface SharePreviewConversation {
  memberKey: MemberKey
  title: string
  createdAt: string
  messages: SharePreviewMessage[]
}

export interface SharePreview {
  includeConversations?: boolean
  scope: ShareScope
  expiresAt: string
  project: {
    name: string
    description: string
    memberCount: number
    conversationCount: number
  }
  members: Array<{ memberKey: MemberKey; name: string; description: string }>
  conversations: SharePreviewConversation[]
}

export interface ShareImportResult {
  projectID: number
  sessionID?: string
  memberKey?: MemberKey
  imported: boolean
}
