export * from './api'
export * from './components'
export * from './hooks'
export * from './pages'
export * from './types'

export const RECRUITMENT_PLUGIN_INFO = {
  name: 'recruitment',
  version: '1.0.0',
  description: '以候选人为核心的普招工作台',
  routes: [
    {
      path: '/recruitment/workspace',
      name: 'RecruitmentWorkspace',
      component: 'plugins/recruitment/pages/recruitment-workspace-page.tsx',
      meta: { title: '招聘工作台', icon: 'users-round' },
    },
    {
      path: '/recruitment/candidate-task',
      name: 'RecruitmentCandidateTask',
      component: 'plugins/recruitment/pages/candidate-task-page.tsx',
      meta: { title: '候选人任务', icon: 'user-round-check' },
    },
  ],
}
