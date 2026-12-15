export * from './types'
export * from './api'
export * from './hooks'
export * from './components'
export * from './pages'

export const TRAINING_CENTER_PLUGIN_INFO = {
  name: 'training-center',
  version: '1.0.0',
  description: '课程回放与文字稿阅读',
  route: {
    path: '/training-center',
    name: 'TrainingCenter',
    component: 'plugins/training-center/pages/training-center-page.tsx',
  },
} as const
