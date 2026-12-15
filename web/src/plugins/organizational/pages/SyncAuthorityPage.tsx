/**
 * 同步权限页面
 */

import React, { useState, useEffect } from 'react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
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
import { Skeleton } from '@/components/ui/skeleton'
import { toast } from 'sonner'
import { RefreshCw, Shield, Settings } from 'lucide-react'
import { SvgIcon } from '@/lib/icons/SvgIcon'
import type { AuthorityListItem } from '../types'
import { getSysAuthorityList, syncAuthority, setAuthorityLevel } from '../api'

// 权限级别选项
const PERMISSION_OPTIONS = [
  { value: 0, label: '无权限' },
  { value: 1, label: '所有权限' },
  { value: 2, label: '公司及子公司' },
  { value: 3, label: '本公司' },
  { value: 4, label: '部门及子部门 本公司范围' },
  { value: 5, label: '本部门' },
  { value: 6, label: '仅自己' },
]

export const SyncAuthorityPage: React.FC = () => {
  const [authorityList, setAuthorityList] = useState<AuthorityListItem[]>([])
  const [loading, setLoading] = useState(false)
  const [syncing, setSyncing] = useState(false)
  const [updatingId, setUpdatingId] = useState<number | null>(null)

  // 获取权限角色列表
  const fetchAuthorityList = async () => {
    try {
      setLoading(true)
      const response = await getSysAuthorityList()
      setAuthorityList(response || [])
    } catch (error) {
      console.error('获取权限角色列表失败:', error)
      toast.error('获取权限角色列表失败')
      setAuthorityList([])
    } finally {
      setLoading(false)
    }
  }

  // 同步权限角色
  const handleSyncAuthority = async () => {
    try {
      setSyncing(true)
      await syncAuthority()
      toast.success('同步权限角色成功')
      await fetchAuthorityList()
    } catch (error) {
      console.error('同步权限角色失败:', error)
      toast.error('同步权限角色失败')
    } finally {
      setSyncing(false)
    }
  }

  // 设置权限级别
  const handleSetAuthorityLevel = async (authorityId: number, level: number) => {
    try {
      setUpdatingId(authorityId)
      await setAuthorityLevel({
        authorityId: authorityId,
        level: level,
      })
      toast.success('设置权限级别成功')
      await fetchAuthorityList()
    } catch (error) {
      console.error('设置权限级别失败:', error)
      toast.error('设置权限级别失败')
    } finally {
      setUpdatingId(null)
    }
  }

  // 获取权限级别标签
  const getPermissionLabel = (level: number | null | undefined) => {
    const option = PERMISSION_OPTIONS.find((opt) => opt.value === level)
    return option?.label || '未设置'
  }

  useEffect(() => {
    fetchAuthorityList()
  }, [])

  return (
    <div className="container mx-auto space-y-6">
      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <div className="flex items-center space-x-2">
              <SvgIcon name="organizational-organization" className="h-6 w-6 text-primary" />
              <CardTitle>权限角色管理</CardTitle>
            </div>
            <AlertDialog>
              <AlertDialogTrigger asChild>
                <Button
                  variant="outline"
                  disabled={syncing}
                  className="flex items-center space-x-2"
                >
                  <RefreshCw className={`h-4 w-4 ${syncing ? 'animate-spin' : ''}`} />
                  <span>{syncing ? '同步中...' : '同步角色'}</span>
                </Button>
              </AlertDialogTrigger>
              <AlertDialogContent>
                <AlertDialogHeader>
                  <AlertDialogTitle>确认同步</AlertDialogTitle>
                  <AlertDialogDescription>
                    是否同步系统权限角色？此操作将从系统角色表同步最新的角色信息到组织架构权限表中。
                  </AlertDialogDescription>
                </AlertDialogHeader>
                <AlertDialogFooter>
                  <AlertDialogCancel>取消</AlertDialogCancel>
                  <AlertDialogAction onClick={handleSyncAuthority}>确认同步</AlertDialogAction>
                </AlertDialogFooter>
              </AlertDialogContent>
            </AlertDialog>
          </div>
        </CardHeader>
        <CardContent>
          {loading ? (
            <div className="space-y-4">
              {[...Array(5)].map((_, index) => (
                <div key={index} className="flex items-center space-x-4">
                  <Skeleton className="h-4 w-20" />
                  <Skeleton className="h-4 w-40" />
                  <Skeleton className="h-8 w-32" />
                </div>
              ))}
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead className="w-32">角色ID</TableHead>
                  <TableHead className="w-48">角色名称</TableHead>
                  <TableHead>权限级别</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {authorityList.length === 0 ? (
                  <TableRow>
                    <TableCell colSpan={3} className="text-center text-muted-foreground py-8">
                      暂无权限角色数据
                    </TableCell>
                  </TableRow>
                ) : (
                  authorityList.map((authority) => (
                    <TableRow key={authority.authority_id}>
                      <TableCell className="font-mono">{authority.authority_id}</TableCell>
                      <TableCell className="font-medium">
                        {authority.authority?.authorityName || '未知角色'}
                      </TableCell>
                      <TableCell>
                        <div className="flex items-center space-x-2">
                          <Select
                            value={authority.level?.toString() || '0'}
                            onValueChange={(value) =>
                              handleSetAuthorityLevel(authority.authority_id!, parseInt(value))
                            }
                            disabled={updatingId === authority.authority_id}
                          >
                            <SelectTrigger className="w-48">
                              <SelectValue placeholder="选择权限级别" />
                            </SelectTrigger>
                            <SelectContent>
                              {PERMISSION_OPTIONS.map((option) => (
                                <SelectItem key={option.value} value={option.value.toString()}>
                                  {option.label}
                                </SelectItem>
                              ))}
                            </SelectContent>
                          </Select>
                          {updatingId === authority.authority_id && (
                            <Settings className="h-4 w-4 animate-spin text-muted-foreground" />
                          )}
                        </div>
                      </TableCell>
                    </TableRow>
                  ))
                )}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className="text-sm font-medium text-muted-foreground">权限级别说明</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4 text-sm">
            {PERMISSION_OPTIONS.map((option) => (
              <div key={option.value} className="flex items-center space-x-2">
                <span className="font-mono text-xs bg-muted px-2 py-1 rounded">{option.value}</span>
                <span>{option.label}</span>
              </div>
            ))}
          </div>
        </CardContent>
      </Card>
    </div>
  )
}
