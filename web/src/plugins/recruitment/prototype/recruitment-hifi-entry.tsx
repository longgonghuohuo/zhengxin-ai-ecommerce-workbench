import 'reflect-metadata'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { Toaster } from 'sonner'
import '@/index.css'
import { RecruitmentHifiApp } from './recruitment-hifi-app'

document.title = '招聘工作台 · 高保真原型'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <RecruitmentHifiApp />
    <Toaster position="top-center" />
  </StrictMode>
)
