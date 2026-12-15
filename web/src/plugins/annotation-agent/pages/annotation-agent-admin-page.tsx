import { Navigate } from 'react-router-dom'

// Management is intentionally colocated with the selected agent. Keep the old
// route as a compatibility redirect for existing menus and bookmarks.
export const AnnotationAgentAdminPage = () => <Navigate to="/annotation-agent" replace />

export default AnnotationAgentAdminPage
