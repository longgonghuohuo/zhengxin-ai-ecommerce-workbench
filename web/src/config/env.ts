/**
 * 环境常量定义
 * 用于替换 Coze Studio 中的全局常量
 */

/**
 * 是否为开源版本
 * Coze Studio 中通过 Vite 定义的全局常量
 */
export const IS_OPEN_SOURCE = import.meta.env.VITE_IS_OPEN_SOURCE === 'true' || false;

/**
 * API 基础地址
 */
export const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || '';

/**
 * 应用版本
 */
export const APP_VERSION = import.meta.env.VITE_APP_VERSION || '1.0.0';

/**
 * 环境类型
 */
export const ENV_TYPE = import.meta.env.MODE || 'production';

/**
 * 是否为开发环境
 */
export const IS_DEV = import.meta.env.DEV || false;

/**
 * 是否为生产环境
 */
export const IS_PROD = import.meta.env.PROD || true;
