import React, { useState } from 'react'
import { Trash2Icon } from 'lucide-react'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import type { AutoCodePackage } from '../types'

interface PackageListProps {
  packages: AutoCodePackage[]
  loading?: boolean
  onDelete: (id: number) => Promise<boolean>
  deleting?: boolean
}

export const PackageList: React.FC<PackageListProps> = ({
  packages,
  loading = false,
  onDelete,
  deleting = false,
}) => {
  const [deleteConfirm, setDeleteConfirm] = useState<{
    open: boolean
    packageId: number | null
    packageName: string
  }>({
    open: false,
    packageId: null,
    packageName: '',
  })

  const handleDeleteConfirm = (pkg: AutoCodePackage) => {
    setDeleteConfirm({
      open: true,
      packageId: pkg.ID || null,
      packageName: pkg.packageName || '未命名包',
    })
  }

  const confirmDelete = async () => {
    if (deleteConfirm.packageId !== null) {
      const success = await onDelete(deleteConfirm.packageId)
      if (success) {
        setDeleteConfirm({ open: false, packageId: null, packageName: '' })
      }
    }
  }

  const handleOpenChange = (open: boolean) => {
    if (!open) {
      setDeleteConfirm({ open: false, packageId: null, packageName: '' })
    }
  }

  return (
    <>
      <div className="w-full">
        <div className="rounded-md border max-h-[60vh] overflow-auto">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead className="w-[80px]">ID</TableHead>
                <TableHead className="w-[150px]">包名</TableHead>
                <TableHead className="w-[150px]">模板</TableHead>
                <TableHead className="w-[150px]">展示名</TableHead>
                <TableHead>描述</TableHead>
                <TableHead className="w-[100px] text-right">操作</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {loading ? (
                <TableRow>
                  <TableCell colSpan={6} className="h-24 text-center">
                    加载中...
                  </TableCell>
                </TableRow>
              ) : packages.length === 0 ? (
                <TableRow>
                  <TableCell colSpan={6} className="h-24 text-center">
                    暂无数据
                  </TableCell>
                </TableRow>
              ) : (
                packages.map((pkg) => (
                  <TableRow key={pkg.ID}>
                    <TableCell className="font-mono text-sm">{pkg.ID}</TableCell>
                    <TableCell className="font-medium">{pkg.packageName}</TableCell>
                    <TableCell>
                      <Badge variant={pkg.template === 'package' ? 'default' : 'secondary'}>
                        {pkg.template}
                      </Badge>
                    </TableCell>
                    <TableCell>{pkg.label}</TableCell>
                    <TableCell className="max-w-[300px] truncate" title={pkg.desc}>
                      {pkg.desc}
                    </TableCell>
                    <TableCell className="text-right">
                      <Button
                        className="bg-destructive/70 text-white"
                        size="sm"
                        onClick={() => handleDeleteConfirm(pkg)}
                        disabled={deleting}
                      >
                        <Trash2Icon className="h-4 w-4" />
                        <span className="ml-2">删除</span>
                      </Button>
                    </TableCell>
                  </TableRow>
                ))
              )}
            </TableBody>
          </Table>
        </div>
      </div>

      {/* 删除确认对话框 */}
      <AlertDialog open={deleteConfirm.open} onOpenChange={handleOpenChange}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>提示</AlertDialogTitle>
            <AlertDialogDescription className="space-y-2">
              <p>此操作仅删除数据库中的pkg存储，后端相应目录结构请自行删除与数据库保持一致！</p>
              <p className="font-medium">确定要删除模板包 "{deleteConfirm.packageName}" 吗？</p>
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction onClick={confirmDelete} disabled={deleting}>
              {deleting ? '删除中...' : '确定'}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  )
}
