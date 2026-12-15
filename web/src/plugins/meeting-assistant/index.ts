export * from './types'
export * from './api'
export * from './hooks'
export * from './components'
export * from './pages'

// 仅作登记说明：真实路由由后端 sys_base_menus 驱动，这里不产生副作用
export const MEETING_ASSISTANT_PLUGIN_INFO = {
  name: 'meeting-assistant',
  version: '1.0.0',
  description: '会议助理：会议记录一键生成结构化纪要，沉淀进知识库',
  routes: [
    {
      path: '/meeting-assistant',
      name: 'MeetingAssistant',
      component: 'plugins/meeting-assistant/pages/meeting-assistant-page.tsx',
      meta: { title: '会议助理', icon: 'audio-lines' },
    },
  ],
}
