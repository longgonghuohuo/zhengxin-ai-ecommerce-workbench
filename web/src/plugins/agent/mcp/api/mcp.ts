import service from "@/lib/axios";
import type { PageResult } from '@/types';
import type {
  McpServer,
  CreateMcpServerRequest,
  UpdateMcpServerRequest,
  McpServerSearchParams,
} from '../types';

// ==================== MCP服务器API ====================

/**
 * 创建服务配置
 */
export const createMcpServer = async (data: CreateMcpServerRequest): Promise<McpServer> => {
  return service({
    url: "/MCP/createMcpServer",
    method: "post",
    data,
  });
};

/**
 * 删除服务配置
 */
export const deleteMcpServer = async (id: number): Promise<void> => {
  return service({
    url: "/MCP/deleteMcpServer",
    method: "delete",
    params: { ID: id },
  });
};

/**
 * 批量删除服务配置
 */
export const deleteMcpServerByIds = async (ids: number[]): Promise<void> => {
  return service({
    url: "/MCP/deleteMcpServerByIds",
    method: "delete",
    params: { IDs: ids },
  });
};

/**
 * 更新服务配置
 */
export const updateMcpServer = async (data: UpdateMcpServerRequest): Promise<McpServer> => {
  return service({
    url: "/MCP/updateMcpServer",
    method: "put",
    data,
  });
};

/**
 * 根据ID查询服务配置
 */
export const getMcpServer = async (id: number): Promise<McpServer> => {
  return service({
    url: "/MCP/getMcpServer",
    method: "get",
    params: { ID: id },
  });
};

/**
 * 分页获取服务配置列表
 */
export const getMcpServerList = async (params: McpServerSearchParams): Promise<PageResult<McpServer>> => {
  return service({
    url: "/MCP/getMcpServerList",
    method: "get",
    params,
  });
};

/**
 * 刷新服务配置
 */
export const refreshMcpServer = async (id: number): Promise<void> => {
  return service({
    url: "/MCP/refreshMcpServer",
    method: "post",
    params: { ID: id },
  });
};

/**
 * 获取所有MCP类型
 */
export const getAllMCPType = async (): Promise<string[]> => {
  return service({
    url: "/MCP/getAllMCPType",
    method: "get",
  });
};