/**
 * 加入组织对话框组件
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
import { Checkbox } from '@/components/ui/checkbox'
import { useJoinAndSwitchOrganization } from '../hooks/useOrganizationMembership'
import { useAuthStore } from '@/store/auth.store'

interface JoinOrganizationDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  organizationId: number
  organizationName: string
  availableRoles: Array<{
    id: number
    name: string
  }>
}

export function JoinOrganizationDialog({
  open,
  onOpenChange,
  organizationId,
  organizationName,
  availableRoles,
}: JoinOrganizationDialogProps) {
  const user = useAuthStore((state) => state.user)
  const [selectedRoleId, setSelectedRoleId] = useState<number | null>(null)
  const [switchImmediately, setSwitchImmediately] = useState(false)

  const joinAndSwitch = useJoinAndSwitchOrganization()

  const handleJoin = async () => {
    if (!user?.ID || !selectedRoleId) {
      return
    }

    await joinAndSwitch.mutateAsync({
      user_ids: [user.ID],
      org_id: organizationId,
      authority_id: selectedRoleId,
      switch_immediately: switchImmediately,
    })

    onOpenChange(false)
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>加入组织</DialogTitle>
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

          <div className="flex items-center space-x-2">
            <Checkbox
              id="switch-immediately"
              checked={switchImmediately}
              onCheckedChange={(checked) => setSwitchImmediately(checked as boolean)}
            />
            <Label
              htmlFor="switch-immediately"
              className="text-sm font-medium leading-none peer-disabled:cursor-not-allowed peer-disabled:opacity-70"
            >
              立即切换到此组织
            </Label>
          </div>

          {switchImmediately && (
            <div className="text-xs text-muted-foreground bg-primary/10 p-2 rounded">
              💡 选择此选项将立即切换到新组织，页面会自动刷新
            </div>
          )}
        </div>

        <DialogFooter>
          <Button
            variant="outline"
            onClick={() => onOpenChange(false)}
            disabled={joinAndSwitch.isPending}
          >
            取消
          </Button>
          <Button onClick={handleJoin} disabled={!selectedRoleId || joinAndSwitch.isPending}>
            {joinAndSwitch.isPending ? '处理中...' : switchImmediately ? '加入并切换' : '加入组织'}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
