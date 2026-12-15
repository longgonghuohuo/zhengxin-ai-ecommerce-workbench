import * as React from 'react'
import { Slot } from '@radix-ui/react-slot'
import { cva, type VariantProps } from 'class-variance-authority'

import { cn } from '@/lib/utils'

// Marker —— 对话流里的「动作标记 / 状态行」：图标 + 内容。
// variant：
//   default   —— 一行图标 + 灰字（状态/动作名）
//   border    —— 带边框的一行（系统提示等）
//   separator —— 居中标签 + 两侧分隔线
const markerVariants = cva(
  'flex items-center gap-1.5 text-xs font-medium text-muted-foreground',
  {
    variants: {
      variant: {
        default: 'py-0.5',
        border: 'rounded-md border bg-muted/30 px-2.5 py-1.5',
        separator:
          'gap-2 py-1 before:h-px before:flex-1 before:bg-border after:h-px after:flex-1 after:bg-border',
      },
    },
    defaultVariants: {
      variant: 'default',
    },
  }
)

function Marker({
  className,
  variant,
  asChild = false,
  ...props
}: React.ComponentProps<'div'> &
  VariantProps<typeof markerVariants> & { asChild?: boolean }) {
  const Comp = asChild ? Slot : 'div'
  return (
    <Comp
      data-slot="marker"
      className={cn(markerVariants({ variant }), className)}
      {...props}
    />
  )
}

function MarkerIcon({ className, ...props }: React.ComponentProps<'span'>) {
  return (
    <span
      data-slot="marker-icon"
      className={cn(
        'flex size-4 shrink-0 items-center justify-center text-muted-foreground/70 [&>svg]:size-3.5',
        className
      )}
      {...props}
    />
  )
}

function MarkerContent({ className, ...props }: React.ComponentProps<'span'>) {
  return (
    <span
      data-slot="marker-content"
      className={cn('min-w-0 truncate', className)}
      {...props}
    />
  )
}

export { Marker, MarkerIcon, MarkerContent, markerVariants }
