'use client'

import React, { useState } from 'react'
import {
  BellIcon,
  CreditCardIcon,
  LogOutIcon,
  MoreVerticalIcon,
  UserCircleIcon,
  ChevronsUpDown,
  Building2Icon,
  CheckIcon,
} from 'lucide-react'

import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import {
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  useSidebar,
} from '@/components/ui/sidebar'
import { useAuthStore } from '@/store/auth.store'
import { useNavigate } from 'react-router-dom'
import type { UserInfo } from '@/features/auth/types'
import {
  useUserOrganizationsWithCurrent,
  useChangeLoginOrganization,
} from '@/plugins/organizational/hooks/useUserLoginOrganizations'
import type { UserLoginOrganization } from '@/plugins/organizational/types'
import { Badge } from '@/components/ui/badge'
import { SetRoleDialog } from '@/plugins/organizational/components/SetRoleDialog'

export function NavUser({ user }: { user: UserInfo }) {
  const { isMobile } = useSidebar()
  const navigate = useNavigate()
  const logout = useAuthStore((state) => state.logout)

  // 组织切换相关
  const { data: allOrganizations = [] } = useUserOrganizationsWithCurrent()
  const changeOrganization = useChangeLoginOrganization()

  // 分离当前组织和其他组织
  const currentOrganization = allOrganizations.find((org) => org.isCurrent)
  const otherOrganizations = allOrganizations.filter((org) => !org.isCurrent)

  // 设置角色对话框状态
  const [setRoleDialog, setSetRoleDialog] = useState<{
    open: boolean
    organizationId?: number
    organizationName?: string
  }>({ open: false })

  // 获取用户名首字母作为头像fallback
  const getInitials = (name?: string) => {
    if (!name) return 'U'
    return name
      .split(' ')
      .map((n) => n[0])
      .join('')
      .toUpperCase()
      .slice(0, 2)
  }

  const handleProfile = () => {
    navigate('/person')
  }

  const handleLogout = () => {
    logout()
  }

  const handleSwitchOrganization = (org: UserLoginOrganization) => {
    changeOrganization.mutate(org.org_id)
  }

  const handleSetRole = (org: UserLoginOrganization) => {
    setSetRoleDialog({
      open: true,
      organizationId: org.org_id,
      organizationName: org.organizational?.name || `组织 ${org.org_id}`,
    })
  }

  return (
    <SidebarMenu>
      <SidebarMenuItem className="mt-2">
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <SidebarMenuButton
              size="lg"
              className="group-data-[collapsible=icon]:p-0! data-[state=open]:bg-sidebar-accent data-[state=open]:text-sidebar-accent-foreground"
            >
              <Avatar className="h-8 w-8 rounded-md">
                <AvatarImage
                  className="aspect-square h-full w-full"
                  src={user.headerImg}
                  alt={user.nickName || user.userName}
                />
                <AvatarFallback className="rounded-lg">
                  {getInitials(user.nickName || user.userName)}
                </AvatarFallback>
              </Avatar>
              <div className="grid flex-1 text-left text-sm leading-tight">
                <span className="truncate font-medium">{user.nickName || user.userName}</span>
                <span className="truncate text-xs text-muted-foreground">
                  {user.authority?.authorityName || '普通用户'}
                </span>
              </div>
              <ChevronsUpDown className="ml-auto size-4" />
            </SidebarMenuButton>
          </DropdownMenuTrigger>
          <DropdownMenuContent
            className="w-[var(--radix-dropdown-menu-trigger-width)] min-w-56 rounded-lg"
            side={isMobile ? 'bottom' : 'right'}
            align="end"
            sideOffset={4}
          >
            <DropdownMenuLabel className="p-0 font-normal">
              <div className="flex items-center gap-2 px-1 py-1.5 text-left text-sm">
                <Avatar className="h-8 w-8 rounded-lg">
                  <AvatarImage src={user.headerImg} alt={user.nickName || user.userName} />
                  <AvatarFallback className="rounded-lg">
                    {getInitials(user.nickName || user.userName)}
                  </AvatarFallback>
                </Avatar>
                <div className="grid flex-1 text-left text-sm leading-tight">
                  <span className="truncate font-medium">{user.nickName || user.userName}</span>
                  <span className="truncate text-xs text-muted-foreground">@{user.userName}</span>
                </div>
              </div>
            </DropdownMenuLabel>
            <DropdownMenuSeparator />
            <DropdownMenuGroup>
              <DropdownMenuItem onClick={handleProfile}>
                <UserCircleIcon />
                个人资料
              </DropdownMenuItem>

              {/* 组织信息显示 - 根据不同情况显示不同内容 */}
              {allOrganizations.length > 0 ? (
                <>
                  {/* 显示当前组织（如果有） */}
                  {currentOrganization && (
                    <DropdownMenuItem disabled className="flex items-center gap-2">
                      <Building2Icon className="h-4 w-4" />
                      <div className="flex-1">
                        <div className="font-medium text-sm">
                          当前组织:{' '}
                          {currentOrganization.organizational?.name ||
                            `组织 ${currentOrganization.org_id}`}
                        </div>
                        <div className="text-xs text-muted-foreground">
                          {currentOrganization.authority?.authorityName}
                        </div>
                      </div>
                      {currentOrganization.is_admin && (
                        <Badge variant="secondary" className="text-xs">
                          管理员
                        </Badge>
                      )}
                    </DropdownMenuItem>
                  )}

                  {/* 如果没有当前组织但有可选组织，显示提示 */}
                  {!currentOrganization && otherOrganizations.length > 0 && (
                    <DropdownMenuItem disabled className="flex items-center gap-2">
                      <Building2Icon className="h-4 w-4" />
                      <div className="flex-1">
                        <div className="font-medium text-sm">未选择组织</div>
                        <div className="text-xs text-muted-foreground">请选择要切换的组织</div>
                      </div>
                    </DropdownMenuItem>
                  )}

                  {/* 组织切换选项 */}
                  {otherOrganizations.length > 0 && (
                    <>
                      {otherOrganizations.map((org) => (
                        <DropdownMenuItem
                          key={`${org.org_id}-${org.authority_id || 'no-role'}`}
                          onClick={() =>
                            org.hasRole ? handleSwitchOrganization(org) : handleSetRole(org)
                          }
                          disabled={changeOrganization.isPending}
                          className="flex items-center gap-2 cursor-pointer"
                        >
                          <Building2Icon className="h-4 w-4" />
                          <div className="flex-1">
                            <div className="font-medium text-sm">
                              {org.hasRole
                                ? currentOrganization
                                  ? '切换到:'
                                  : '选择:'
                                : '设置角色:'}{' '}
                              {org.organizational?.name || `组织 ${org.org_id}`}
                            </div>
                            <div className="text-xs text-muted-foreground">
                              {org.hasRole
                                ? org.authority?.authorityName || '未知角色'
                                : '点击设置角色后即可切换'}
                            </div>
                          </div>
                          {org.is_admin && (
                            <Badge variant="secondary" className="text-xs">
                              管理员
                            </Badge>
                          )}
                          {!org.hasRole && (
                            <Badge variant="outline" className="text-xs">
                              待设置
                            </Badge>
                          )}
                        </DropdownMenuItem>
                      ))}
                    </>
                  )}
                </>
              ) : (
                /* 如果用户没有任何组织，显示系统管理员信息 */
                <DropdownMenuItem disabled className="flex items-center gap-2">
                  <Building2Icon className="h-4 w-4" />
                  <div className="flex-1">
                    <div className="font-medium text-sm">系统管理员</div>
                    <div className="text-xs text-muted-foreground">
                      {user?.authority?.authorityName} - 拥有全局权限
                    </div>
                  </div>
                  <Badge variant="outline" className="text-xs">
                    全局
                  </Badge>
                </DropdownMenuItem>
              )}
            </DropdownMenuGroup>
            <DropdownMenuSeparator />
            <DropdownMenuItem onClick={handleLogout}>
              <LogOutIcon />
              退出登录
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </SidebarMenuItem>

      {/* 设置角色对话框 */}
      <SetRoleDialog
        open={setRoleDialog.open}
        onOpenChange={(open) => setSetRoleDialog({ ...setRoleDialog, open })}
        organizationId={setRoleDialog.organizationId || 0}
        organizationName={setRoleDialog.organizationName || ''}
        availableRoles={[
          { id: 888, name: '普通用户' },
          { id: 9528, name: '管理员' },
          // 这里应该从API获取可用角色列表
        ]}
      />
    </SidebarMenu>
  )
}
