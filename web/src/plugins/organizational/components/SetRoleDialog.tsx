/**
 * 设置组织角色对话框
 */

import React, { useState } from 'react'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { useSetMemberAuthority } from '../hooks/useOrganizationMembership'
import { useAuthStore } from '@/store/auth.store'

interface SetRoleDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  organizationId: number
  organizationName: string
  availableRoles: Array<{
    id: number
    name: string
  }>
}

export function SetRoleDialog({
  open,
  onOpenChange,
  organizationId,
  organizationName,
  availableRoles,
}: SetRoleDialogProps) {
  const user = useAuthStore((state) => state.user)
  const [selectedRoleId, setSelectedRoleId] = useState<number | null>(null)

  const setRole = useSetMemberAuthority()

  const handleSetRole = async () => {
    if (!user?.ID || !selectedRoleId) {
      return
    }

    await setRole.mutateAsync({
      user_ids: [user.ID],
      org_id: organizationId,
      authority_id: selectedRoleId,
    })

    onOpenChange(false)
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>设置组织角色</DialogTitle>
        </DialogHeader>

        <div className="space-y-4">
          <div>
            <Label className="text-sm font-medium">组织名称</Label>
            <div className="mt-1 text-sm text-muted-foreground">{organizationName}</div>
          </div>

          <div>
            <Label htmlFor="role-select" className="text-sm font-medium">
              选择角色 *
            </Label>
            <Select
              value={selectedRoleId?.toString() || ''}
              onValueChange={(value) => setSelectedRoleId(Number(value))}
            >
              <SelectTrigger className="mt-1">
                <SelectValue placeholder="请选择角色" />
              </SelectTrigger>
              <SelectContent>
                {availableRoles.map((role) => (
                  <SelectItem key={role.id} value={role.id.toString()}>
                    {role.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          <div className="text-xs text-muted-foreground bg-yellow-50 p-2 rounded">
            💡 设置角色后，您就可以切换到此组织了
          </div>
        </div>

        <DialogFooter>
          <Button
            variant="outline"
            onClick={() => onOpenChange(false)}
            disabled={setRole.isPending}
          >
            取消
          </Button>
          <Button onClick={handleSetRole} disabled={!selectedRoleId || setRole.isPending}>
            {setRole.isPending ? '设置中...' : '设置角色'}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
