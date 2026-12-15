// 知识库相关类型
export type {
  SplitterConfig,
  SplitterPreset,
  CreateKnowledgeBaseRequest,
  UpdateKnowledgeBaseRequest,
  KnowledgeBaseSearch,
  SearchRequest,
  SearchKnowledgeBaseRequest,
  KnowledgeBaseResponse,
  KnowledgeRetrieveResult,
  SearchResult,
  RetrieveKnowledgeBaseResponse,
  SearchKnowledgeBaseResponse,
} from './knowledge'

export type {
  QaQuestion,
  QaItem,
  CreateQaItemRequest,
  UpdateQaItemRequest,
  QaItemSearch,
  ImportQaError,
  ImportQaResult,
} from './qa'

export type {
  KnowledgeLogOperator,
  KnowledgeActivityLog,
  KnowledgeActivityTrendPoint,
  KnowledgeActivityActionStat,
  KnowledgeActivitySummary,
  KnowledgeActivitySummaryRequest,
  KnowledgeActivityLogSearch,
} from './knowledge-log'

// 文档相关类型
export type {
  GetDocumentListRequest,
  UploadDocumentRequest,
  BatchDeleteDocumentsRequest,
  DocumentResponse,
  ChunkInfo,
  CreateChunkRequest,
  AttachmentUploadResult,
  DeleteChunkRequest,
  UpdateChunkRequest,
  BatchDeleteChunksRequest,
  ChunkResponse,
  DocumentProcessStatus,
} from './document'
