import { useCallback } from 'react'
import { useAuthStore } from '@/store/auth.store'
import { useSidebar } from '@/components/ui/sidebar'
import { ProjectManager } from '../components'
export function OperationsAnalysisPage() {
  const user = useAuthStore((state) => state.user)
  const { setOpen } = useSidebar()
  const scope = { userID: user?.ID ?? 0, orgID: user?.org_id ?? 0, tenantID: user?.tenant_id ?? 0 }
  const collapseGlobalSidebar = useCallback(() => setOpen(false), [setOpen])
  return (
    <ProjectManager
      key={`${scope.tenantID}:${scope.orgID}:${scope.userID}`}
      scope={scope}
      onProjectOpen={collapseGlobalSidebar}
    />
  )
}
export default OperationsAnalysisPage
