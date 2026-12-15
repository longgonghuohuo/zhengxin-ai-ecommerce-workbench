export interface McpServer {
  ID: number; // Optional because it's not present on creation
  CreatedAt: string; // Assuming time.Time maps to string ISO format
  UpdatedAt: string;
  name: string | null; // Changed from string
  avatar?: string | null; // 服务器头像URL
  endpointUrl: string | null; // Changed from string
  description?: string | null;
  status?: number; // Changed from string | null. 1: normal, 2: error
  type?: string | null;
  toolsList?: Record<string, any>[] | null; // Array of tool definitions? Assuming JSON array of objects. Adjust if it's just an object.
  toolsListUpdatedAt?: string | null;
  lastCheckTime?: string | null;
  orgID?: number; // Added
  usageCount?: number; // Added
  createdBy?: number;
  updatedBy?: number;
  deletedBy?: number | null;
}

// Type for creating a new server (Redefined based on CreateMcpServerRequest)
export type CreateMcpServerPayload = {
  name: string; // Required
  type: string; // Required
  endpointUrl?: string | null; // Optional
  description?: string | null; // Optional
};

// Type for updating an existing server (Redefined based on UpdateMcpServerRequest)
export type UpdateMcpServerPayload = {
  ID: number; // Required
  name?: string | null; // Optional
  type?: string; // Optional
  endpointUrl?: string | null; // Optional
  description?: string | null; // Optional
};

// Type for the list query parameters (Updated based on McpServerSearch)
export interface McpServerListParams {
  page?: number;
  pageSize?: number;
  id?: number; // Added
  name?: string | null; // Changed from string
  type?: string | null; // Changed from string
  status?: string | null; // Kept as string? Go search uses *string
  description?: string | null; // Added
  startCreatedAt?: string; // Added
  endCreatedAt?: string; // Added
}
