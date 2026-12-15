export interface AnnotationProfileSummary {
  ID: number
  name: string
  description: string
  avatar: string
  managedAgentUUID: string
  sourceAgentUUID: string
  stableVersionID?: number | null
  grayVersionID?: number | null
  activatedAt: string
  disabledAt?: string | null
  isMaintainer: boolean
  canManage: boolean
  canManageFeedback: boolean
  createdBy: number
}

export interface AnnotationEntryContext {
  configured: boolean
  authorized: boolean
  managedAgentUUID?: string
  canManage: boolean
}

export interface AnnotationSessionContext {
  enabled: boolean
  profileID: number
  managedAgentUUID: string
  sessionID: string
  versionID: number
  versionNo: number
  visibilityScope: ConversationVisibility
  canEditVisibility: boolean
  canEditPrompt: boolean
}

export type ProfileVisibility = 'all' | 'selected'
export type ConversationVisibility = 'private' | 'agent_members'

export interface SourceAgentSummary {
  uuid: string
  name: string
  description: string
  avatar: string
}

export interface WorkspaceAgent {
  profileID: number
  managedAgentUUID: string
  name: string
  description: string
  avatar: string
  stableVersionID?: number | null
  stableVersionNo: number
  createdBy: number
  creatorName: string
  canManage: boolean
  canManageFeedback: boolean
  pendingDeletion: boolean
  disabledAt?: string | null
}

export interface WorkspaceSession {
  sessionID: string
  title: string
  versionID: number
  versionNo: number
  visibilityScope: ConversationVisibility
  isPinned: boolean
  createdAt: string
  updatedAt: string
}

export interface PublishedConversationMessage {
  sessionID: string
  messageID: string
  role: 'user' | 'assistant'
  content: string
  createdAt: string
}

export interface PublishedSession {
  sessionID: string
  profileID: number
  versionID: number
  versionNo: number
  title: string
  ownerName: string
  messages: PublishedConversationMessage[]
}

export interface ProfileAccessSummary {
  profileID: number
  orgNodeID: number
  visibilityScope: ProfileVisibility
  userIDs: number[]
}

export interface VersionFeedbackRecord {
  ID: number
  CreatedAt: string
  userID: number
  nickname: string
  username: string
  profileID: number
  versionID: number
  versionNo: number
  note: string
  conversationPublic: boolean
  sessionID?: string
  messageID?: string
  quote?: string
  assistantSnapshot?: string
  userSnapshot?: string
}

export interface DeletionRequestRecord {
  ID: number
  createdAt: string
  profileID: number
  profileName: string
  status: 'pending' | 'approved' | 'rejected' | 'cancelled'
  reason: string
  requestedBy: number
  requesterName: string
  reviewedBy?: number | null
  reviewerName: string
  reviewNote: string
  reviewedAt?: string | null
}

export interface CreateAnnotationProfileInput {
  sourceAgentUUID: string
  name: string
  description?: string
  promptContent: string
  visibilityScope: ProfileVisibility
  orgNodeID: number
  userIDs: number[]
}

export type PromptVersionStatus = 'draft' | 'gray' | 'stable' | 'retired'

export interface PromptVersion {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  versionNo: number
  parentVersionID?: number | null
  promptContent: string
  status: PromptVersionStatus
  changeReason?: string
  frozenAt?: string | null
  publishedAt?: string | null
  retiredAt?: string | null
}

export interface MessageAnnotation {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  orgID: number
  profileID: number
  versionID: number
  sessionID: string
  messageID: string
  userMessageID?: string | null
  quote: string
  note: string
  assistantSnapshot: string
  userSnapshot: string
  createdBy: number
}

export interface AnnotationRecord {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  orgID: number
  userID: number
  nickname: string
  username: string
  versionID: number
  versionNo: number
  sessionID: string
  messageID: string
  quote: string
  note: string
  assistantSnapshot: string
  userSnapshot: string
}

export interface AgentMemberGrant {
  userID: number
  nickName: string
  username: string
}

export interface MaintainerItem {
  userID: number
  nickname: string
  username: string
}

export interface AnnotationSearch {
  page: number
  pageSize: number
  keyword?: string
  versionID?: number
  userID?: number
  orgID?: number
  startCreatedAt?: string
  endCreatedAt?: string
  profileID?: number
}
