import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { JobDefinitionWorkbench } from '@/plugins/recruitment/job-definition/job-definition-workbench'
import { createStandaloneJobDefinitionRuntime } from '@/plugins/recruitment/job-definition/standalone-job-definition-runtime'
import '@/index.css'

const runtime = createStandaloneJobDefinitionRuntime()

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <JobDefinitionWorkbench runtime={runtime} />
  </StrictMode>
)
