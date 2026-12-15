import { Outlet } from 'react-router-dom'

/**
 * 路由容器组件
 * 此组件可作为父级路由的通用路由页面使用
 * 类似于Vue3中的routerHolder.vue
 *
 * 用途：
 * 1. 作为一级菜单的容器组件，当一级菜单包含子菜单时使用
 * 2. 提供子路由的渲染出口
 * 3. 可以在此基础上添加过渡动画、缓存等功能
 */
export function RouterHolder() {
  return (
    <div className="router-holder">
      {/* 
        Outlet 组件相当于 Vue 中的 <router-view>
        子路由会在这里渲染
      */}
      <Outlet />
    </div>
  )
}

export default RouterHolder
