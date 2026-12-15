import { toast as sonnerToast } from 'sonner'

export interface ToastOptions {
  title?: string
  description?: string
  variant?: 'default' | 'destructive'
}

// A compatibility wrapper around sonner to match the expected API
export function toast({ title, description, variant }: ToastOptions) {
  if (variant === 'destructive') {
    return sonnerToast.error(title, {
      description,
    })
  }

  return sonnerToast.success(title, {
    description,
  })
}

// Standard useToast hook for compatibility
export function useToast() {
  return {
    toast,
    toasts: [],
    dismiss: () => {},
  }
}
