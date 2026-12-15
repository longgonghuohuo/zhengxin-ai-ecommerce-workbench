/**
 * 数据库详情弹窗组件 (stub)
 */

import React from 'react';

export interface DatabaseDetailModalProps {
  open?: boolean;
  databaseId?: string;
  onClose?: () => void;
}

export const DatabaseDetailModal: React.FC<DatabaseDetailModalProps> = () => {
  return null;
};

export const useOpenDatabaseDetail = () => {
  return {
    open: false,
    openDetail: (_id: string) => {},
    closeDetail: () => {},
    openDatabaseDetail: (_id: string) => {},  // 兼容别名
  };
};

export default DatabaseDetailModal;
