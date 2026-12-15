// Knowledge base data interface
export interface KnowledgeBase {
  ID: number; // Alternate capitalization from API
  name: string;
  description?: string;
  type?: number; // 0: normal, 1: custom
  embeddingID?: number;
  llmID?: number;
  vectorConfig?: Record<string, any> | null;
  status: number; // 0: disabled, 1: enabled
  userID?: number;
  dimension?: number;
  documentCount?: number;
  importProcessStatus?: number; // 0: unprocessed, 1: importing, 2: completed, 3: failed
  deletedAt?: null;
  createdBy?: number;
  updatedBy?: number;
  deletedBy?: number;
  documents?: null;
  SearchLogs?: null;
  orgID: number;
  partitionName?: string;
  tags: string;
  // Additional properties used in components
  sourceType?: string;
  sourceInfo?: {
    filename?: string;
    url?: string;
    content?: string;
    size?: number;
  };
  chunkCount?: number;
  processingSettings?: Partial<ProcessingSettings>;
  CreatedAt: string; // For backward compatibility
  UpdatedAt: string; // For backward compatibility
  created?: string; // For backward compatibility
  updated?: string; // For backward compatibility
}

interface Metadata {
  [key: string]: any;
}

// Document data interface
export interface Document {
  ID: number;
  name: string;
  CreatedAt: string; // time.Time -> string
  UpdatedAt: string; // time.Time -> string
  knowledgeBaseID: number;
  title: string;
  content: string; // May be omitted in list view depending on backend implementation
  fileType: string;
  filePath: string;
  processStatus: number;
  metadata: Metadata; // Includes chunk settings?
  userID: number; // GORM model has CreatedBy, UpdatedBy - assuming UserID maps to creator
  imported: boolean; // Not in Go response struct
  totalPages: number;
  KnowledgeBase?: KnowledgeBase; // Include the related knowledge base data
}

// Chunk data interface
export interface Chunk {
  ID: number;
  CreatedAt: string; // time.Time -> string
  UpdatedAt: string; // time.Time -> string
  documentID: number;
  content: string;
  vectorID: string;
  metadata: Metadata; // Includes start_idx, end_idx, token_count based on response example
}

// ChunkResult interface for search results
export interface ChunkResult {
  ID: number;
  chunkID: number;
  documentID: number;
  content: string;
  total?: number;
  score: number;
  custom?: Record<string, any>;
}

// Search Log interface
export interface SearchLog {
  ID: string;
  knowledgeBaseID: number;
  query: string;
  config?: Record<string, any>;
  response?: string;
  sources?: any;
  tokenCount?: number;
  processTime?: number;
  userID?: number;
  CreatedAt?: string;
  UpdatedAt?: string;
}

// Processing settings interface
export interface ProcessingSettings {
  chunkSize: number;
  chunkOverlap: number;
  removeEmptyLines?: boolean;
  removeUrls?: boolean;
  separator?: string | string[];
}
