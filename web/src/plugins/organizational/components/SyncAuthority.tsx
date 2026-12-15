/**
 * 权限同步组件
 */

import React, { useState } from 'react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from '@/components/ui/alert-dialog'
import { toast } from 'sonner'
import { RefreshCw, Shield } from 'lucide-react'
import { syncAuthority } from '../api'

export const SyncAuthority: React.FC = () => {
  const [syncing, setSyncing] = useState(false)

  const handleSyncAuthority = async () => {
    try {
      setSyncing(true)
      await syncAuthority()
      toast.success('权限同步成功')
    } catch (error) {
      toast.error('权限同步失败')
    } finally {
      setSyncing(false)
    }
  }

  return (
    <div className="container mx-auto p-6">
      <Card className="max-w-2xl mx-auto">
        <CardHeader>
          <CardTitle className="flex items-center space-x-2">
            <Shield className="h-5 w-5" />
            <span>权限同步</span>
          </CardTitle>
          <CardDescription>同步系统权限角色到组织架构模块，确保权限数据的一致性。</CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="bg-muted/50 p-4 rounded-lg">
            <h4 className="font-medium mb-2">同步说明：</h4>
            <ul className="text-sm text-muted-foreground space-y-1">
              <li>• 将系统中的权限角色同步到组织架构模块</li>
              <li>• 确保组织成员可以正确分配权限角色</li>
              <li>• 建议在权限角色发生变更后执行同步</li>
            </ul>
          </div>

          <AlertDialog>
            <AlertDialogTrigger asChild>
              <Button className="w-full" disabled={syncing}>
                <RefreshCw className={`h-4 w-4 mr-2 ${syncing ? 'animate-spin' : ''}`} />
                {syncing ? '同步中...' : '开始同步权限'}
              </Button>
            </AlertDialogTrigger>
            <AlertDialogContent>
              <AlertDialogHeader>
                <AlertDialogTitle>确认同步权限</AlertDialogTitle>
                <AlertDialogDescription>
                  此操作将同步系统权限角色到组织架构模块。确定要继续吗？
                </AlertDialogDescription>
              </AlertDialogHeader>
              <AlertDialogFooter>
                <AlertDialogCancel>取消</AlertDialogCancel>
                <AlertDialogAction onClick={handleSyncAuthority}>确认同步</AlertDialogAction>
              </AlertDialogFooter>
            </AlertDialogContent>
          </AlertDialog>
        </CardContent>
      </Card>
    </div>
  )
}
