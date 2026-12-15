import { useState, useRef, useCallback } from 'react'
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

interface ConfirmDialogState extends ConfirmDialogOptions {
  open: boolean
}

export function useConfirmDialog() {
  const [state, setState] = useState<ConfirmDialogState>({
    open: false,
    title: '确认操作',
    description: '',
    confirmText: '确认',
    cancelText: '取消',
    variant: 'default',
  })

  const resolveRef = useRef<((value: boolean) => void) | null>(null)
  const isProcessingRef = useRef(false)

  const confirm = useCallback((options: ConfirmDialogOptions): Promise<boolean> => {
    // 防止重复调用
    if (isProcessingRef.current) {
      return Promise.resolve(false)
    }

    return new Promise((resolve) => {
      // 如果已经有一个对话框打开，先关闭前一个
      if (resolveRef.current) {
        resolveRef.current(false)
        resolveRef.current = null
      }

      isProcessingRef.current = true
      resolveRef.current = resolve

      setState({
        ...options,
        open: true,
        title: options.title || '确认操作',
        confirmText: options.confirmText || '确认',
        cancelText: options.cancelText || '取消',
        variant: options.variant || 'default',
      })
    })
  }, [])

  const handleConfirm = useCallback(() => {
    if (!isProcessingRef.current || !resolveRef.current) return

    const resolve = resolveRef.current
    resolveRef.current = null
    isProcessingRef.current = false

    setState((prev) => ({ ...prev, open: false }))
    resolve(true)
  }, [])

  const handleCancel = useCallback(() => {
    if (!isProcessingRef.current || !resolveRef.current) return

    const resolve = resolveRef.current
    resolveRef.current = null
    isProcessingRef.current = false

    setState((prev) => ({ ...prev, open: false }))
    resolve(false)
  }, [])

  const ConfirmDialog = useCallback(
    () => (
      <AlertDialog
        open={state.open}
        onOpenChange={(open) => {
          if (!open && isProcessingRef.current) {
            handleCancel()
          }
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{state.title}</AlertDialogTitle>
            <AlertDialogDescription>{state.description}</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel onClick={handleCancel}>{state.cancelText}</AlertDialogCancel>
            <AlertDialogAction
              onClick={handleConfirm}
              className={
                state.variant === 'destructive'
                  ? 'bg-destructive text-destructive-foreground hover:bg-destructive/90'
                  : undefined
              }
            >
              {state.confirmText}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    ),
    [state, handleConfirm, handleCancel]
  )

  return {
    confirm,
    ConfirmDialog,
  }
}
