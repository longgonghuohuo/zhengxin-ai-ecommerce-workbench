import React from 'react'
import { createRoot } from 'react-dom/client'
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

interface ConfirmDialogOptions {
  title?: string
  description: string
  confirmText?: string
  cancelText?: string
  variant?: 'default' | 'destructive'
}

interface ConfirmDialogProps extends ConfirmDialogOptions {
  open: boolean
  onConfirm: () => void
  onCancel: () => void
}

const ConfirmDialogComponent: React.FC<ConfirmDialogProps> = ({
  open,
  title = '确认操作',
  description,
  confirmText = '确认',
  cancelText = '取消',
  variant = 'default',
  onConfirm,
  onCancel,
}) => {
  return (
    <AlertDialog open={open} onOpenChange={(open) => !open && onCancel()}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{title}</AlertDialogTitle>
          <AlertDialogDescription>{description}</AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel onClick={onCancel}>{cancelText}</AlertDialogCancel>
          <AlertDialogAction
            onClick={onConfirm}
            className={
              variant === 'destructive'
                ? 'bg-destructive text-destructive-foreground hover:bg-destructive/90'
                : undefined
            }
          >
            {confirmText}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}

class ConfirmDialogService {
  private container: HTMLDivElement | null = null
  private root: any = null

  private createContainer() {
    if (!this.container) {
      this.container = document.createElement('div')
      this.container.id = 'confirm-dialog-container'
      document.body.appendChild(this.container)
      this.root = createRoot(this.container)
    }
  }

  private cleanup() {
    if (this.container && this.root) {
      this.root.unmount()
      document.body.removeChild(this.container)
      this.container = null
      this.root = null
    }
  }

  confirm(options: ConfirmDialogOptions): Promise<boolean> {
    return new Promise((resolve) => {
      this.createContainer()

      const handleConfirm = () => {
        resolve(true)
        this.cleanup()
      }

      const handleCancel = () => {
        resolve(false)
        this.cleanup()
      }

      this.root.render(
        <ConfirmDialogComponent
          {...options}
          open={true}
          onConfirm={handleConfirm}
          onCancel={handleCancel}
        />
      )
    })
  }
}

export const confirmDialogService = new ConfirmDialogService()

// 全局确认对话框函数
export const confirm = (options: ConfirmDialogOptions): Promise<boolean> => {
  return confirmDialogService.confirm(options)
}

// 简化的确认函数，兼容 window.confirm 的使用方式
export const confirmMessage = (message: string, title?: string): Promise<boolean> => {
  return confirm({
    title: title || '确认操作',
    description: message,
    variant: 'default',
  })
}
