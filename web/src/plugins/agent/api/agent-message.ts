import service from "@/lib/axios";
import { GvaModel, PageInfo, PaginatedList } from "./api-base";

// Define types for JSON fields if structure is known, otherwise use any/unknown/Record<string, any>
// For simplicity, using 'any' here, but specific types are recommended
export type JsonData = any; // Matches datatypes.JSON

// Unified Agent Message Model - Updated based on Go backend model
export interface AgentMessage extends GvaModel {
  sessionID: string; // Backend requires SessionID, marked as *string but binding:"required"
  role: "user" | "assistant" | "system" | "tool"; // Backend requires Role
  content?: string | null; // Content of user/assistant/system message OR tool result output
  reasoning_content?: string | null; // DeepSeek推理内容
  multi_content?:
    | {
        type: string; // e.g., "text", "html"
        text?: string; // Text content when type is "text"
        [key: string]: any; // Other properties based on content type
      }[]
    | null; // Array of structured content blocks
  toolCalls?:
    | {
        // Array to hold structured tool call info (start, args, result)
        id: string;
        type: string; // e.g., "function"
        function: {
          name: string;
          arguments: string; // Accumulated arguments as string
        };
        // Result might be added later if needed for display
        // result?: string;
      }[]
    | null;
  tool_calls?:
    | {
        // Array to hold structured tool call info (start, args, result)
        id: string;
        type: string; // e.g., "function"
        function: {
          name: string;
          arguments: string; // Accumulated arguments as string
        };
        // Result might be added later if needed for display
        // result?: string;
      }[]
    | null;
  tokenCount?: number | null; // *int
  processTime?: number | null; // *float64 maps to number
  // 多 agent：产生该消息的发言 agent 名（单 agent 历史为空，后端 history 顶层透传）
  agentName?: string | null;
  // 多 agent：该条为「主管→专家」交接标记消息（history 顶层透传，用于历史还原交接胶囊）
  isTransferNotice?: boolean;
  // 多 agent：交接 from/to（仅交接标记消息有值，history 顶层透传）
  transfer?: { from: string; to: string } | null;
  // Frontend specific fields (optional, added during processing/optimistic updates)
  isUser?: boolean;
  timestamp?: Date;
  isStreaming?: boolean;
  isTemporaryStatus?: boolean;
  isError?: boolean;
  extra?: Record<string, any>;
  isToolLoadingPlaceholder?: boolean;
}

// Agent Message Payloads/Params
export interface UpdateAgentMessagePayload extends Partial<AgentMessage> {
  ID: number; // Backend expects ID in body for PUT
}

// Updated based on Go AgentMessageSearch struct
export interface AgentMessageListParams extends PageInfo {
  sessionID?: string; // Often used for filtering, keep for flexibility
  startCreatedAt?: string; // ISO 8601 Format (matches Go *time.Time)
  endCreatedAt?: string; // ISO 8601 Format (matches Go *time.Time)
}

export interface AgentMessageHistoryParams {
  sessionID: string; // Required query param for history endpoint
}

// Payload for standard non-streaming creation
export interface CreateAgentMessagePayload {
  sessionID: string;
  role: "user" | "assistant" | "system" | "tool";
  content?: string | null;
  toolCalls?: JsonData | null;
  tokenCount?: number | null;
  processTime?: number | null; // Optional, backend might calculate this
}

export interface CreateAgentMessageStreamPayload {
  sessionID: string; // Changed from session_id to match backend validation
  role: "user"; // Streaming usually initiated by user
  content: string;
}

// --- API Functions ---
// 注意：@/lib/axios 的响应拦截器在 code===0 时已 resolve 成业务数据本身，
// code!==0 / HTTP 错误会统一 toast 并 reject，这里无需再手动判包装。

const AGENT_BASE = "/agent"; // Base path for agent plugin routes

// --- Agent Message API (Authenticated) ---

// Added function for standard non-streaming creation based on router
// POST /agent/message/createAgentMessage
export const createAgentMessage = async (
  data: CreateAgentMessagePayload
): Promise<AgentMessage> => {
  const res = await service.post<unknown, { message?: AgentMessage } | null>(
    `${AGENT_BASE}/message/createAgentMessage`,
    data
  );
  if (!res?.message) {
    throw new Error("Message data missing in createAgentMessage response");
  }
  return res.message;
};

// GET /agent/message/getAgentMessageList
export const getAgentMessageList = async (
  params: AgentMessageListParams = { page: 1, pageSize: 10 } // Provide defaults for PageInfo
): Promise<PaginatedList<AgentMessage>> => {
  const res = await service.get<unknown, PaginatedList<AgentMessage> | null>(
    `${AGENT_BASE}/message/getAgentMessageList`,
    { params }
  );
  return {
    list: res?.list || [],
    total: res?.total || 0,
    page: res?.page || params.page || 1,
    pageSize: res?.pageSize || params.pageSize || 10,
  };
};

// GET /agent/message/getMessageHistory
export const getAgentMessageHistory = async (
  params: AgentMessageHistoryParams
): Promise<AgentMessage[]> => {
  const res = await service.get<unknown, AgentMessage[] | null>(
    `${AGENT_BASE}/message/getMessageHistory`,
    { params }
  );
  const messages = res || [];

  // Map through messages to ensure they conform to the AgentMessage interface
  return messages.map((message) => {
    // If the message has multi_content, we might want to process it
    // but we'll keep the original structure intact
    return {
      ...message,
      // Add any additional processing if needed
      content: message.content || "",
      role: message.role || "assistant",
      extra: {
        ...message.extra,
        tools: message.toolCalls || message.tool_calls,
        reasoningContent: message.reasoning_content || undefined,
      },
    };
  });
};

// PUT /agent/message/updateAgentMessage
export const updateAgentMessage = async (
  data: UpdateAgentMessagePayload
): Promise<AgentMessage> => {
  // ID expected in body
  const res = await service.put<unknown, { message?: AgentMessage } | null>(
    `${AGENT_BASE}/message/updateAgentMessage`,
    data
  );
  if (!res?.message) {
    throw new Error("Message data missing in updateAgentMessage response");
  }
  return res.message;
};

// DELETE /agent/message/deleteAgentMessage
export const deleteAgentMessage = async (data: {
  id: number;
}): Promise<void> => {
  // Go router expects data in request body for DELETE
  await service.delete(`${AGENT_BASE}/message/deleteAgentMessage`, { data });
};

// DELETE /agent/message/deleteAgentMessageByIds
export const deleteAgentMessageByIds = async (ids: number[]): Promise<void> => {
  await service.delete(`${AGENT_BASE}/message/deleteAgentMessageByIds`, {
    data: { ids },
  });
};

// Note: This function targets '/agent/message/create' for streaming.
// The provided router/agent_message.go defines a POST '/message/createAgentMessage'
// which might be a standard non-streaming endpoint. Ensure the backend correctly
// handles streaming at the '/agent/message/create' endpoint or update this URL
// if a different streaming endpoint is intended.
export const createAgentMessageStream = async (
  data: CreateAgentMessageStreamPayload
): Promise<ReadableStreamDefaultReader<Uint8Array>> => {
  try {
    // Construct the full API URL using the environment variable
    // Target endpoint: /agent/message/createAgentMessage
    const apiUrl = `${import.meta.env.VITE_API_BASE_URL || ""}${AGENT_BASE}/message/createAgentMessage`; // Path updated

    const response = await fetch(apiUrl, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify(data),
      credentials: "include", // Ensure cookies/auth tokens are sent
    });

    if (!response.ok) {
      const errorBody = await response.text();
      let errorMsg = `HTTP error! status: ${response.status}`;
      try {
        const parsedError = JSON.parse(errorBody);
        errorMsg = parsedError.msg || errorMsg;
      } catch {
        // If response is not JSON, use the raw text
        errorMsg = `${errorMsg}, Response: ${errorBody}`;
      }
      throw new Error(`${errorMsg}, URL: ${apiUrl}`);
    }

    if (!response.body) {
      throw new Error("Response body is null");
    }

    return response.body.getReader();
  } catch (error) {
    console.error("API Error (createAgentMessageStream):", error);
    throw error; // Re-throw the error to be handled by the caller
  }
};
