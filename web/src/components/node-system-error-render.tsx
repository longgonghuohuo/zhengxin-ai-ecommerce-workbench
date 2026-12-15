/**
 * 节点系统错误渲染组件 (stub)
 */

import React from 'react';

export interface NodeSystemErrorRenderProps {
  error?: Error | string;
  nodeId?: string;
}

export const NodeSystemErrorRender: React.FC<NodeSystemErrorRenderProps> = ({ error }) => {
  if (!error) return null;

  return (
    <div style={{ color: 'red', padding: '8px' }}>
      {typeof error === 'string' ? error : error.message}
    </div>
  );
};

export default NodeSystemErrorRender;
