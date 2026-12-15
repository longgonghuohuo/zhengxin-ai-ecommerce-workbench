// Notification plugin main exports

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
export const NOTIFICATION_PLUGIN_INFO = {
  name: 'notification',
  version: '1.0.0',
  description: '通知中心插件：飞书 / 企微群机器人渠道管理',
  author: 'gin-react-admin',
  routes: [
    {
      path: '/notification/channels',
      name: 'NotificationChannels',
      component: 'plugins/notification/pages/notification-channel-page.tsx',
      meta: { title: '渠道管理', icon: 'send' },
    },
  ],
}
