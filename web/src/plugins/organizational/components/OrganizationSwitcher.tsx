/**
 * 组织切换组件
 */

import React from 'react'
import { Building2Icon, ChevronsUpDown, CheckIcon } from 'lucide-react'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { useAuthStore } from '@/store/auth.store'
import {
  useOtherLoginOrganizations,
  useChangeLoginOrganization,
  useCurrentOrganization,
} from '../hooks/useUserLoginOrganizations'
import type { UserLoginOrganization } from '../types'

interface OrganizationSwitcherProps {
  className?: string
}

export function OrganizationSwitcher({ className }: OrganizationSwitcherProps) {
  const user = useAuthStore((state) => state.user)
  const { data: otherOrganizations = [], isLoading } = useOtherLoginOrganizations()
  const { data: currentOrganization } = useCurrentOrganization()
  const changeOrganization = useChangeLoginOrganization()

  const handleSwitchOrganization = (org: UserLoginOrganization) => {
    changeOrganization.mutate(org.org_id)
  }

  // 如果没有其他可切换的组织，不显示组件
  if (!otherOrganizations.length) {
    return null
  }

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button
          variant="ghost"
          size="sm"
          className={`h-8 justify-start gap-2 px-2 ${className}`}
          disabled={isLoading || changeOrganization.isPending}
        >
          <Building2Icon className="h-4 w-4" />
          <span className="text-xs">切换组织</span>
          <ChevronsUpDown className="ml-auto h-3 w-3" />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="start" className="w-64">
        <DropdownMenuLabel className="text-xs text-muted-foreground">当前组织</DropdownMenuLabel>
        <DropdownMenuItem disabled className="flex items-center gap-2">
          <Building2Icon className="h-4 w-4" />
          <div className="flex-1">
            <div className="font-medium text-sm">
              {currentOrganization?.organizational?.name ||
                user?.authority?.authorityName ||
                '当前组织'}
            </div>
            <div className="text-xs text-muted-foreground">
              {currentOrganization?.authority?.authorityName || user?.authority?.authorityName}
            </div>
          </div>
          <CheckIcon className="h-4 w-4 text-green-600" />
          {currentOrganization?.is_admin && (
            <Badge variant="secondary" className="text-xs ml-1">
              管理员
            </Badge>
          )}
        </DropdownMenuItem>

        {otherOrganizations.length > 0 && (
          <>
            <DropdownMenuSeparator />
            <DropdownMenuLabel className="text-xs text-muted-foreground">
              可切换组织
            </DropdownMenuLabel>
            {otherOrganizations.map((org) => (
              <DropdownMenuItem
                key={`${org.org_id}-${org.authority_id}`}
                onClick={() => handleSwitchOrganization(org)}
                disabled={changeOrganization.isPending}
                className="flex items-center gap-2 cursor-pointer"
              >
                <Building2Icon className="h-4 w-4" />
                <div className="flex-1">
                  <div className="font-medium text-sm">
                    {org.organizational?.name || `组织 ${org.org_id}`}
                  </div>
                  <div className="text-xs text-muted-foreground">
                    {org.authority?.authorityName || '未知角色'}
                  </div>
                </div>
                {org.is_admin && (
                  <Badge variant="secondary" className="text-xs">
                    管理员
                  </Badge>
                )}
              </DropdownMenuItem>
            ))}
          </>
        )}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
