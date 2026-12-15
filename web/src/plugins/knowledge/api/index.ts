// 知识库API
export {
  createKnowledgeBase,
  deleteKnowledgeBase,
  updateKnowledgeBase,
  getKnowledgeBase,
  getKnowledgeBaseList,
  retrieveKnowledgeBase,
  searchKnowledgeBase,
  getSplitterPresets,
} from './knowledge'

export { getKnowledgeActivityList, getKnowledgeActivitySummary } from './log'
export {
  getQaItemList,
  getQaItem,
  createQaItem,
  updateQaItem,
  deleteQaItem,
  importQaCsv,
  downloadQaTemplate,
  exportQaCsv,
} from './qa'

// 文档API
export {
  getDocumentList,
  getDocumentDetail,
  deleteDocument,
  uploadDocument,
  getProcessStatus,
  reprocessDocument,
  batchDeleteDocuments,
  // 文档块API
  getChunkDetail,
  getChunkList,
  createChunk,
  updateChunk,
  deleteChunk,
  batchDeleteChunks,
  uploadKnowledgeAttachment,
} from './document'

// 重新导出类型供外部使用
export type * from '../types'
