import service from "@/lib/axios";
import { GvaModel, PageInfo, PaginatedList } from "./api-base";

// --- Type Definitions ---

// Define types for JSON fields if structure is known, otherwise use any/unknown/Record<string, any>
// For simplicity, using 'any' here, but specific types are recommended
export type JsonData = any; // Matches datatypes.JSON

// Unified Agent Session Model
export interface AgentSession extends GvaModel {
  agentID?: number | null;
  userID?: number | null;
  sessionID?: string | null; // uuid.UUID maps to string
  title?: string | null;
  memory?: JsonData; // datatypes.JSON
  status?: 0 | 1 | null; // 0: Ended, 1: Active
  // Frontend specific fields can remain if needed
  agentUUID?: string | null; // Added to match backend model
  // Added agent information that might be returned with the session
  agent?: {
    name?: string | null;
    avatar?: string | null;
    description?: string | null;
    uuid?: string | null;
    ID?: number | null;
  } | null;
  // Avatar might be returned directly on the session object
  avatar?: string | null;
  projectID?: number | null;
  /** 本会话保存的模型(override，空=用 agent/组长默认) */
  llmID?: number | null;
  /** 本会话临时启用的技能名(「+」菜单) */
  sessionSkillNames?: string[] | null;
  /** 本会话临时启用的连接器(MCP)ID */
  sessionMcpIDs?: number[] | null;
  /** 本会话联网搜索开关：null/undefined=默认开启 */
  webSearchEnabled?: boolean | null;
}

// --- Payload & Parameter Types ---

export interface UpdateAgentSessionPayload {
  sessionID: string; // Backend expects sessionID in the body for PUT
  title?: string; // Backend expects title field
  isPinned?: boolean;
  /** 归属项目：>0 加入/移动到该项目；0 移出项目（置空）；不传 = 不变更 */
  projectID?: number;
  /** 本会话选用的模型：>0 保存；0 清除(回默认)；不传 = 不变更 */
  llmID?: number;
  /** 会话级临时启用的技能名：传数组(空数组=清空)保存；不传 = 不变更 */
  sessionSkillNames?: string[];
  /** 会话级临时启用的连接器(MCP)ID：传数组(空数组=清空)保存；不传 = 不变更 */
  sessionMcpIDs?: number[];
  /** 联网搜索开关：传 true/false 保存；不传 = 不变更 */
  webSearch?: boolean;
}

export interface AgentSessionListParams extends PageInfo {
  agentUUID?: string;
  userID?: number; // Assuming filtering by userID might be needed
  // Add other query params based on backend AgentSessionSearch struct
  startCreatedAt?: string; // ISO 8601 Format
  endCreatedAt?: string; // ISO 8601 Format
  sort?: string; // e.g., 'CreatedAt'
  order?: "ASC" | "DESC"; // e.g., 'DESC'
}

export interface GetAgentSessionParams {
  sessionID: string; // Required query param for getAgentSessionBySessionID
}

// Payload for CreateAgentSession
export interface CreateAgentSessionPayload {
  agentID: number;
  agentUUID: string;
  userID: number;
  status: number;
}

// --- API Functions ---
// 注意：@/lib/axios 的响应拦截器在 code===0 时已 resolve 成业务数据本身，
// code!==0 / HTTP 错误会统一 toast 并 reject，这里无需再手动判包装。

const AGENT_BASE = "/agent"; // Base path for agent plugin routes

// --- Agent Session API (Authenticated) ---

// GET /agent/session/getAgentSessionList
export const getAgentSessionList = async (
  params: AgentSessionListParams = {
    page: 1,
    pageSize: 10,
  } // Provide defaults for PageInfo
): Promise<PaginatedList<AgentSession>> => {
  return service.get(`${AGENT_BASE}/session/getAgentSessionList`, { params });
};

// DELETE /agent/session/deleteAgentSession
export const deleteAgentSession = async (data: {
  sessionID: string;
}): Promise<void> => {
  // Go router expects data in request body for DELETE
  await service.delete(`${AGENT_BASE}/session/deleteAgentSession`, {
    data: { sessionID: data.sessionID },
  });
};

// DELETE /agent/session/deleteAgentSessionByIds
export const deleteAgentSessionByIds = async (ids: number[]): Promise<void> => {
  await service.delete(`${AGENT_BASE}/session/deleteAgentSessionByIDs`, {
    data: { IDs: ids },
  });
};

// PUT /agent/session/updateAgentSession
export const updateAgentSession = async (
  data: UpdateAgentSessionPayload
): Promise<void> => {
  await service.put(`${AGENT_BASE}/session/updateAgentSession`, data);
};

// GET /agent/session/getAgentSessionBySessionID?sessionID=xxx
export const getAgentSessionBySessionID = async (
  params: GetAgentSessionParams
): Promise<AgentSession> => {
  const data = await service.get<unknown, AgentSession | null>(
    `${AGENT_BASE}/session/getAgentSessionBySessionID`,
    { params: { sessionID: params.sessionID } }
  );
  if (!data) {
    throw new Error(
      `No session data returned for sessionID ${params.sessionID}`
    );
  }
  return data;
};

/**
 * Create agent session
 */
export const createAgentSession = async (
  payload: CreateAgentSessionPayload
): Promise<{ sessionID: string; session_id: string }> => {
  const data = await service.post<
    unknown,
    { sessionID: string; agentUUID: string } | null
  >(`${AGENT_BASE}/session/createAgentSession`, payload);
  if (!data?.sessionID) {
    throw new Error("Session data missing in createAgentSession response");
  }
  return {
    sessionID: data.sessionID,
    session_id: data.sessionID, // Add session_id for backward compatibility
  };
};
