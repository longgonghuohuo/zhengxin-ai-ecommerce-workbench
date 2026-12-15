import service, { CustomAxiosRequestConfig } from "@/lib/axios";
import { AxiosRequestConfig } from "axios";

export interface GvaModel {
  ID: number;
  CreatedAt: string; // 解析后考虑使用 Date 类型
  UpdatedAt: string; // 解析后考虑使用 Date 类型
  DeletedAt?: string | null; // 或者 Date | null
}

// --- 通用API响应接口 ---

// 通用成功响应结构（根据您的后端进行调整）
export interface ApiResponse<T = any> {
  code: number; // 假设0表示成功，非零表示错误
  data: T;
  msg: string;
}

// 分页列表结构（匹配后端Go结构：response.PageResult）
export interface PaginatedList<T> {
  list: T[];
  total: number;
  page: number;
  pageSize: number;
}

// 根据通用分页参数定义PageInfo
export interface PageInfo {
  page: number;
  pageSize: number;
}

export interface BatchDeletePayload {
  IDs: number[];
}

// --- 用户信息存储相关接口和函数 ---

export interface StoredUserInfo {
  ID: number;
  username: string;
  nickName: string;
  headerImg?: string;
  authorityId: number;
  authorities?: any[];
  [key: string]: any; // 允许其他字段
}

/**
 * 获取存储的用户信息
 * 优先从 localStorage 获取，避免循环依赖问题
 * @returns 用户信息或 null
 */
export const getStoredUserInfo = (): StoredUserInfo | null => {
  try {
    // 首先尝试从新的认证存储获取
    const storedAuth = localStorage.getItem("nuwa-auth-storage");
    if (storedAuth) {
      const parsedAuth = JSON.parse(storedAuth);
      if (parsedAuth.state?.user && parsedAuth.state?.isAuthenticated) {
        return parsedAuth.state.user;
      }
    }

    // 兼容旧版本的存储方式
    const legacyUserInfo = localStorage.getItem("userInfo");
    if (legacyUserInfo) {
      return JSON.parse(legacyUserInfo);
    }

    return null;
  } catch (error) {
    console.error("获取存储的用户信息时出错:", error);
    return null;
  }
};

/**
 * 保存用户信息到 localStorage（兼容性函数）
 * 注意：推荐使用 useAuthStore 来管理用户状态
 * @param userInfo 用户信息
 */
export const saveUserInfo = (userInfo: StoredUserInfo): void => {
  try {
    localStorage.setItem("userInfo", JSON.stringify(userInfo));
  } catch (error) {
    console.error("保存用户信息时出错:", error);
  }
};

/**
 * 清除存储的用户信息
 */
export const clearStoredUserInfo = (): void => {
  try {
    localStorage.removeItem("userInfo");
    // 也清除新的认证存储
    localStorage.removeItem("nuwa-auth-storage");
    localStorage.removeItem("nuwa_token");
  } catch (error) {
    console.error("清除用户信息时出错:", error);
  }
};

// --- API 客户端包装器 ---

/**
 * 使用中央化 axios 服务的 API 客户端
 * 提供向后兼容性，同时使用统一的错误处理和拦截器
 */
export const apiClient = {
  get: <T = any>(
    url: string,
    config?: AxiosRequestConfig & CustomAxiosRequestConfig
  ) => service.get<T>(url, config),

  post: <T = any>(
    url: string,
    data?: any,
    config?: AxiosRequestConfig & CustomAxiosRequestConfig
  ) => service.post<T>(url, data, config),

  put: <T = any>(
    url: string,
    data?: any,
    config?: AxiosRequestConfig & CustomAxiosRequestConfig
  ) => service.put<T>(url, data, config),

  delete: <T = any>(
    url: string,
    config?: AxiosRequestConfig & CustomAxiosRequestConfig
  ) => service.delete<T>(url, config),

  patch: <T = any>(
    url: string,
    data?: any,
    config?: AxiosRequestConfig & CustomAxiosRequestConfig
  ) => service.patch<T>(url, data, config),

  // 保持与原有 apiClient 的兼容性
  defaults: service.defaults,
  interceptors: service.interceptors,
};

// 导出中央化的 service 作为默认导出，推荐新代码使用
export default service;
