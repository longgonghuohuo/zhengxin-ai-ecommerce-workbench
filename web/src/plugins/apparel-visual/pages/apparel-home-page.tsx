import { Navigate } from 'react-router-dom'

// 保留旧菜单和收藏地址的兼容跳转。
export const ApparelHomePage = () => <Navigate to="/apparelVisual/productSet" replace />

export default ApparelHomePage
