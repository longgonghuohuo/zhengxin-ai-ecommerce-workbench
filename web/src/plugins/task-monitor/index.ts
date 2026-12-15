// Task Monitor plugin main exports

// Types
export * from './types'

// API
export * from './api'

// Hooks
export * from './hooks'

// Components
export * from './components'

// Pages
export * from './pages'

// Plugin information（routes 仅作登记说明，真实路由由后端 sys_base_menus 驱动）
export const TASK_MONITOR_PLUGIN_INFO = {
  name: 'task-monitor',
  version: '1.0.0',
  description: '统一任务监控插件：队列总览、任务列表/详情/操作、定时任务管理',
  author: 'gin-react-admin',
  routes: [
    {
      path: '/taskMonitor/overview',
      name: 'TaskMonitorOverview',
      component: 'plugins/task-monitor/pages/task-monitor-page.tsx',
      meta: { title: '任务监控', icon: 'list-checks' },
    },
    {
      path: '/taskMonitor/scheduled',
      name: 'TaskMonitorScheduled',
      component: 'plugins/task-monitor/pages/scheduled-task-page.tsx',
      meta: { title: '定时任务', icon: 'clock' },
    },
  ],
}
