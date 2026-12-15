import { apiClient, PaginatedList, PageInfo, ApiResponse } from "./api-base";



// --- Tool Interfaces ---

// Based on Go model.ToolManager
export interface Tool {
  ID: number;
  CreatedAt: string;
  UpdatedAt: string;
  // DeletedAt?: string | null; // Assuming GVA_MODEL might include DeletedAt
  name?: string | null;
  url?: string | null;
  html?: string | null;
  orgID?: number | null;
  description?: string | null;
  usageCount: number;
  type?: string | null;
  createdBy?: number | null;
  updatedBy?: number | null;
  deletedBy?: number | null;
  favorite?: boolean; // Frontend-only state
}

// Based on Go request.CreateTool
export interface CreateToolPayload {
  Name: string;
  Type: string;
  URL?: string | null;
  Html?: string | null;
  Description?: string | null;
}

// Based on Go request.UpdateTool
export interface UpdateToolPayload {
  ID: number; // GORM ID
  Url: string;
  HTML: string; // Note: Go struct uses 'HTML', ensure consistency or mapping
  Description?: string | null;
}

// Based on Go request.CopyTool
export interface CopyToolPayload {
  ID: number; // GORM ID of the tool to copy
}

// Based on Go request.ToolsSearch
export interface ToolsListParams extends PageInfo {
  StartCreatedAt?: string; // ISO Date string
  EndCreatedAt?: string; // ISO Date string
  Name?: string | null;
  Type?: string | null;
}

// --- Tool API Functions ---

/** Create Tool */
export const createTool = async (
  payload: CreateToolPayload
): Promise<ApiResponse<Tool>> => {
  try {
    const response = await apiClient.post<ApiResponse<Tool>>(
      "/ts/createTool",
      payload
    );

    // Due to axios interceptor, response is already the backend response data
    return response as unknown as ApiResponse<Tool>;
  } catch (error) {
    console.error("API Error (createTool):", error);
    throw error;
  }
};

/** Delete Tool */
export const deleteTool = async (id: number): Promise<void> => {
  try {
    const response = await apiClient.delete<ApiResponse<null>>(
      "/ts/deleteTool",
      {
        params: { id: id },
      }
    );

    // Due to axios interceptor, response is already the backend response data
    const responseData = response as unknown as ApiResponse<null>;

    if (responseData.code !== 0) {
      throw new Error(responseData.msg || "Failed to delete tool");
    }
  } catch (error) {
    console.error("API Error (deleteTool):", error);
    throw error;
  }
};

/** Batch Delete Tools */
export const deleteToolsByIds = async (ids: number[]): Promise<void> => {
  try {
    const response = await apiClient.delete<ApiResponse<null>>(
      "/ts/deleteToolsByIds",
      {
        data: { IDs: ids },
      }
    );

    // Due to axios interceptor, response is already the backend response data
    const responseData = response as unknown as ApiResponse<null>;

    if (responseData.code !== 0) {
      throw new Error(responseData.msg || "Failed to batch delete tools");
    }
  } catch (error) {
    console.error("API Error (deleteToolsByIds):", error);
    throw error;
  }
};

/** Update Tool */
export const updateTool = async (payload: UpdateToolPayload): Promise<void> => {
  try {
    const response = await apiClient.put<ApiResponse<null>>(
      "/ts/updateTool",
      payload
    );

    // Due to axios interceptor, response is already the backend response data
    const responseData = response as unknown as ApiResponse<null>;

    if (responseData.code !== 0) {
      throw new Error(responseData.msg || "Failed to update tool");
    }
  } catch (error) {
    console.error("API Error (updateTool):", error);
    throw error;
  }
};

/** Find Tool by ID (Renamed to Get Tool Info) */
export const getToolInfo = async (id: number): Promise<Tool> => {
  try {
    const response = await apiClient.get<ApiResponse<Tool>>("/ts/getToolInfo", {
      params: { id: id },
    });

    // Due to axios interceptor, response is already the backend response data
    const responseData = response as unknown as ApiResponse<Tool>;

    if (responseData.code === 0 && responseData.data) {
      return responseData.data;
    } else {
      throw new Error(responseData.msg || "Failed to find tool");
    }
  } catch (error) {
    console.error("API Error (getToolInfo):", error);
    throw error;
  }
};

/** Fetch Tool List */
export const getToolList = async (
  params: ToolsListParams
): Promise<PaginatedList<Tool>> => {
  try {
    const queryParams: Record<string, any> = {
      page: params.page,
      pageSize: params.pageSize,
      ...(params.StartCreatedAt && { StartCreatedAt: params.StartCreatedAt }),
      ...(params.EndCreatedAt && { EndCreatedAt: params.EndCreatedAt }),
      ...(params.Name && { Name: params.Name }),
      ...(params.Type && { Type: params.Type }),
    };

    const response = await apiClient.get<ApiResponse<PaginatedList<Tool>>>(
      "/ts/getToolsList",
      {
        params: queryParams,
      }
    );

    // Due to axios interceptor, response is already the backend response data
    const responseData = response as unknown as ApiResponse<PaginatedList<Tool>>;

    if (responseData.code === 0) {
      return responseData.data;
    } else {
      throw new Error(responseData.msg || "Failed to fetch tool list");
    }
  } catch (error) {
    console.error("API Error (getToolList):", error);
    throw error;
  }
};

/** Copy Tool */
export const copyTool = async (
  payload: CopyToolPayload
): Promise<ApiResponse<Tool>> => {
  try {
    const response = await apiClient.post<ApiResponse<Tool>>(
      "/ts/copyTool",
      payload
    );

    // Due to axios interceptor, response is already the backend response data
    const responseData = response as unknown as ApiResponse<Tool>;

    if (responseData.code !== 0) {
      throw new Error(responseData.msg || "Failed to copy tool");
    }
    return responseData;
  } catch (error) {
    console.error("API Error (copyTool):", error);
    throw error;
  }
};

/** Get All Tool Types */
export const getAllToolType = async (): Promise<string[]> => {
  try {
    const response = await apiClient.get<ApiResponse<string[]>>("/ts/getAllToolType");

    // Due to axios interceptor, response is already the backend response data
    const responseData = response as unknown as ApiResponse<string[]>;

    if (responseData.code === 0) {
      return responseData.data;
    } else {
      throw new Error(responseData.msg || "Failed to fetch tool types");
    }
  } catch (error) {
    console.error("API Error (getAllToolType):", error);
    throw error;
  }
};
