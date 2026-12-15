import { useState } from 'react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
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
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog'
import { DownloadIcon, EditIcon, TrashIcon } from 'lucide-react'
import type { FileActionProps } from '../types'

export function FileActions({ file, onEdit, onDelete, onDownload }: FileActionProps) {
  const [editDialogOpen, setEditDialogOpen] = useState(false)
  const [newFileName, setNewFileName] = useState(file.name)

  const handleEdit = () => {
    if (newFileName.trim() && newFileName !== file.name) {
      onEdit(file, newFileName.trim())
      setEditDialogOpen(false)
    }
  }

  const handleEditDialogOpen = (open: boolean) => {
    setEditDialogOpen(open)
    if (open) {
      setNewFileName(file.name)
    }
  }

  return (
    <div className="flex items-center gap-1">
      {/* 下载按钮 */}
      <Button variant="ghost" size="sm" onClick={() => onDownload(file)} className="h-8 w-8 p-0">
        <DownloadIcon className="h-4 w-4" />
      </Button>

      {/* 编辑文件名对话框 */}
      <Dialog open={editDialogOpen} onOpenChange={handleEditDialogOpen}>
        <DialogTrigger asChild>
          <Button variant="ghost" size="sm" className="h-8 w-8 p-0">
            <EditIcon className="h-4 w-4" />
          </Button>
        </DialogTrigger>
        <DialogContent className="sm:max-w-[425px]">
          <DialogHeader>
            <DialogTitle>编辑文件名</DialogTitle>
            <DialogDescription>修改文件的显示名称或备注信息</DialogDescription>
          </DialogHeader>
          <div className="grid gap-4 py-4">
            <div className="grid gap-2">
              <label htmlFor="fileName" className="text-sm font-medium">
                文件名/备注
              </label>
              <Input
                id="fileName"
                value={newFileName}
                onChange={(e) => setNewFileName(e.target.value)}
                placeholder="请输入文件名或备注"
                onKeyDown={(e) => {
                  if (e.key === 'Enter') {
                    handleEdit()
                  }
                }}
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setEditDialogOpen(false)}>
              取消
            </Button>
            <Button onClick={handleEdit} disabled={!newFileName.trim()}>
              确定
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* 删除确认对话框 */}
      <AlertDialog>
        <AlertDialogTrigger asChild>
          <Button
            variant="ghost"
            size="sm"
            className="h-8 w-8 p-0 text-destructive hover:text-destructive"
          >
            <TrashIcon className="h-4 w-4" />
          </Button>
        </AlertDialogTrigger>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>确认删除</AlertDialogTitle>
            <AlertDialogDescription>
              此操作将永久删除文件 "{file.name}"，是否继续？
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              onClick={() => onDelete(file)}
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
            >
              删除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
