// 路由配置示例
import {
  AutoCodeAdminPage as AutoCodePage,
  PackageManagePage,
  CodeGeneratePage,
  AutoCodeAdminPage,
  MCPPage,
  MCPGeneratePage,
  MCPTestPage,
} from '@/features/auto-code/pages'

// React Router v6 配置示例
export const autoCodeRoutes = {
  path: 'auto-code',
  children: [
    {
      index: true,
      element: <AutoCodePage />,
    },
    {
      path: 'package',
      element: <PackageManagePage />,
    },
    {
      path: 'generate',
      element: <CodeGeneratePage />,
    },
    {
      path: 'admin',
      element: <AutoCodeAdminPage />,
    },
    {
      path: 'mcp',
      children: [
        {
          index: true,
          element: <MCPPage />,
        },
        {
          path: 'generate',
          element: <MCPGeneratePage />,
        },
        {
          path: 'test',
          element: <MCPTestPage />,
        },
      ],
    },
  ],
}

// 使用示例
/*
import { createBrowserRouter } from 'react-router-dom';
import { autoCodeRoutes } from './auto-code/examples/router-config';

const router = createBrowserRouter([
  {
    path: '/',
    element: <Layout />,
    children: [
      autoCodeRoutes,
      // 其他路由...
    ]
  }
]);
*/
