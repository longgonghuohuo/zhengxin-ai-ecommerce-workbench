import { apiClient } from "./api-base";

const AGENT_BASE = "/agent";

// AgentArtifactRow 对应后端 agent_artifacts 行(JSON 字段名见 model.AgentArtifact)。
export interface AgentArtifactRow {
  id: string;
  artifactID: string;
  version: number;
  sessionID?: string | null;
  messageID?: string | null;
  type?: string;
  language?: string;
  title?: string;
  content?: string;
  command?: string;
  createdAt?: string;
  updatedAt?: string;
}

// 注意：src/lib/axios.ts 的响应拦截器在 code===0 时已返回 response.data.data(业务数据本身)，
// 所以这里 apiClient.get 直接 resolve 成数组/对象，无需再解包。

// 列出某会话下所有 artifact 的当前版本。
export const getSessionArtifacts = async (
  sessionID: string
): Promise<AgentArtifactRow[]> => {
  const res = await apiClient.get<AgentArtifactRow[]>(
    `${AGENT_BASE}/artifact/listBySession`,
    { params: { sessionID } }
  );
  return (res as unknown as AgentArtifactRow[]) || [];
};

// 获取某 artifact 的当前版本。
export const getArtifact = async (
  artifactID: string
): Promise<AgentArtifactRow | null> => {
  const res = await apiClient.get<AgentArtifactRow>(
    `${AGENT_BASE}/artifact/getArtifact`,
    { params: { artifactID } }
  );
  return (res as unknown as AgentArtifactRow) || null;
};

// 获取某 artifact 的全部版本(升序)。
export const getArtifactVersions = async (
  artifactID: string
): Promise<AgentArtifactRow[]> => {
  const res = await apiClient.get<AgentArtifactRow[]>(
    `${AGENT_BASE}/artifact/getArtifactVersions`,
    { params: { artifactID } }
  );
  return (res as unknown as AgentArtifactRow[]) || [];
};

// MineArtifactItem 「我的 artifacts」画廊卡片(对应后端 service.MineArtifactItem)。
export interface MineArtifactItem {
  artifactId: string;
  version: number;
  type?: string;
  language?: string;
  title?: string;
  snippet?: string;
  sessionId?: string;
  sessionTitle?: string;
  published: boolean;
  shareToken?: string;
  updatedAt?: string;
  createdAt?: string;
}

// 列出我的全部 artifacts(画廊)。
export const getMyArtifacts = async (): Promise<MineArtifactItem[]> => {
  const res = await apiClient.get<MineArtifactItem[]>(
    `${AGENT_BASE}/artifact/listMine`
  );
  return (res as unknown as MineArtifactItem[]) || [];
};

// 用户手动编辑 artifact 内容(append 一个 command="user_edit" 的新版本)。
// 供开启了 editable 能力的 artifact 面板在用户改文档后保存；与 AI 改动共用同一版本栈。
export const saveArtifactByUser = async (params: {
  sessionID: string;
  artifactID: string;
  content: string;
}): Promise<AgentArtifactRow | null> => {
  const res = await apiClient.post<AgentArtifactRow>(
    `${AGENT_BASE}/artifact/saveByUser`,
    params
  );
  return (res as unknown as AgentArtifactRow) || null;
};

// ArtifactAnnotation 个人批注(对应后端 model.AgentArtifactAnnotation)。
export interface ArtifactAnnotation {
  id: string;
  artifactID: string;
  sessionID?: string | null;
  anchorVersion: number;
  quote: string;
  note: string;
  status: "open" | "resolved";
  createdBy?: number | null;
  createdAt?: string;
}

// 列出某 artifact 的全部批注。
export const listAnnotations = async (
  artifactID: string
): Promise<ArtifactAnnotation[]> => {
  const res = await apiClient.get<ArtifactAnnotation[]>(
    `${AGENT_BASE}/artifact/listAnnotations`,
    { params: { artifactID } }
  );
  return (res as unknown as ArtifactAnnotation[]) || [];
};

// 新建批注(选中一段原文 + 意见)。
export const createAnnotation = async (params: {
  sessionID: string;
  artifactID: string;
  anchorVersion: number;
  quote: string;
  note: string;
}): Promise<ArtifactAnnotation | null> => {
  const res = await apiClient.post<ArtifactAnnotation>(
    `${AGENT_BASE}/artifact/createAnnotation`,
    params
  );
  return (res as unknown as ArtifactAnnotation) || null;
};

// 更新批注(内容 / 状态 open|resolved)。
export const updateAnnotation = async (params: {
  id: string;
  note?: string;
  status?: "open" | "resolved";
}): Promise<ArtifactAnnotation | null> => {
  const res = await apiClient.post<ArtifactAnnotation>(
    `${AGENT_BASE}/artifact/updateAnnotation`,
    params
  );
  return (res as unknown as ArtifactAnnotation) || null;
};

// 删除批注。
export const deleteAnnotation = async (id: string): Promise<void> => {
  await apiClient.post(`${AGENT_BASE}/artifact/deleteAnnotation`, { id });
};

// 发布(分享)artifact，返回公开令牌。
export const publishArtifact = async (
  artifactID: string
): Promise<{ token: string; published: boolean }> => {
  const res = await apiClient.post<{ token: string; published: boolean }>(
    `${AGENT_BASE}/artifact/publish`,
    { artifactID }
  );
  return res as unknown as { token: string; published: boolean };
};

// 取消分享 artifact。
export const unpublishArtifact = async (artifactID: string): Promise<void> => {
  await apiClient.post(`${AGENT_BASE}/artifact/unpublish`, { artifactID });
};

// 公开获取已分享 artifact(免登录页用)。
export const getPublicArtifact = async (
  token: string
): Promise<AgentArtifactRow | null> => {
  const res = await apiClient.get<AgentArtifactRow>(
    `${AGENT_BASE}/artifact/getPublicArtifact`,
    { params: { token } }
  );
  return (res as unknown as AgentArtifactRow) || null;
};

// 构造公开分享链接(前端免登录页)。
export const buildArtifactShareUrl = (token: string): string =>
  `${window.location.origin}/agent/artifact-share?token=${encodeURIComponent(token)}`;
