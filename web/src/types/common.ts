/**
 * 通用类型定义
 * 用于替换 Coze Studio 内部依赖的类型
 */

/**
 * 树节点数据类型
 * 替换 @coze-arch/bot-semi/Tree 的 TreeNodeData
 */
export interface TreeNodeData<T = any> {
  key: string | number;
  label?: string;
  value?: any;
  children?: TreeNodeData<T>[];
  disabled?: boolean;
  isLeaf?: boolean;
  [key: string]: any;
}

/**
 * 级联选择器数据类型
 * 替换 @coze-arch/bot-semi/Cascader 的 CascaderData
 */
export interface CascaderData {
  label: string;
  value: string | number;
  children?: CascaderData[];
  disabled?: boolean;
  [key: string]: any;
}
