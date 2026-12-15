// 按钮权限hook
export const useBtnAuth = () => {
  // 这里应该从用户权限系统获取实际权限
  // 目前返回默认权限，实际项目中应该根据用户角色和权限配置
  return {
    add: true,
    edit: true,
    delete: true,
    info: true,
    batchDelete: true,
    exportTemplate: true,
    exportExcel: true,
    importExcel: true,
  }
}
