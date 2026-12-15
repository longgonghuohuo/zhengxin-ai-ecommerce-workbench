import * as React from 'react'
import { Slot } from '@radix-ui/react-slot'
import { cva, type VariantProps } from 'class-variance-authority'

import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'

/**
 * Attachment —— 仿 shadcn radix Attachment 组件（卡片式附件：媒体预览 + 标题 + 描述 + 操作）。
 * 公网 registry 暂未提供该 item，按文档 API 手写实现。
 */

const attachmentVariants = cva(
  'group/attachment relative flex items-center gap-3 rounded-lg border bg-card text-card-foreground transition-colors',
  {
    variants: {
      size: {
        default: 'p-2',
        sm: 'gap-2 p-1.5',
        xs: 'gap-1.5 p-1',
      },
      orientation: {
        horizontal: 'flex-row',
        vertical: 'flex-col items-stretch',
      },
      state: {
        idle: '',
        uploading: '',
        processing: '',
        error: 'border-destructive/50',
        done: '',
      },
    },
    defaultVariants: { size: 'default', orientation: 'horizontal', state: 'done' },
  },
)

function Attachment({
  className,
  size,
  orientation,
  state = 'done',
  ...props
}: React.ComponentProps<'div'> & VariantProps<typeof attachmentVariants>) {
  return (
    <div
      data-slot="attachment"
      data-state={state}
      className={cn(attachmentVariants({ size, orientation, state }), className)}
      {...props}
    />
  )
}

const mediaVariants = cva(
  'flex shrink-0 items-center justify-center overflow-hidden rounded-md bg-muted text-muted-foreground',
  {
    variants: {
      variant: {
        icon: 'size-9 [&_svg]:size-4',
        image: 'size-9 [&_img]:size-full [&_img]:object-cover',
      },
    },
    defaultVariants: { variant: 'icon' },
  },
)

function AttachmentMedia({
  className,
  variant,
  ...props
}: React.ComponentProps<'div'> & VariantProps<typeof mediaVariants>) {
  return <div data-slot="attachment-media" className={cn(mediaVariants({ variant }), className)} {...props} />
}

function AttachmentContent({ className, ...props }: React.ComponentProps<'div'>) {
  return <div data-slot="attachment-content" className={cn('flex min-w-0 flex-1 flex-col justify-center', className)} {...props} />
}

function AttachmentTitle({ className, ...props }: React.ComponentProps<'div'>) {
  return (
    <div
      data-slot="attachment-title"
      className={cn('truncate text-sm font-medium leading-tight group-data-[state=uploading]/attachment:animate-pulse', className)}
      {...props}
    />
  )
}

function AttachmentDescription({ className, ...props }: React.ComponentProps<'div'>) {
  return <div data-slot="attachment-description" className={cn('truncate text-xs text-muted-foreground', className)} {...props} />
}

function AttachmentActions({ className, ...props }: React.ComponentProps<'div'>) {
  return <div data-slot="attachment-actions" className={cn('flex shrink-0 items-center gap-0.5', className)} {...props} />
}

function AttachmentAction({ className, ...props }: React.ComponentProps<typeof Button>) {
  return <Button data-slot="attachment-action" variant="ghost" size="icon" className={cn('size-7', className)} {...props} />
}

function AttachmentTrigger({
  asChild = false,
  className,
  ...props
}: React.ComponentProps<'button'> & { asChild?: boolean }) {
  const Comp = asChild ? Slot : 'button'
  return <Comp data-slot="attachment-trigger" className={cn('absolute inset-0 z-0', className)} {...props} />
}

function AttachmentGroup({ className, ...props }: React.ComponentProps<'div'>) {
  return <div data-slot="attachment-group" className={cn('flex flex-col gap-2', className)} {...props} />
}

export {
  Attachment,
  AttachmentMedia,
  AttachmentContent,
  AttachmentTitle,
  AttachmentDescription,
  AttachmentActions,
  AttachmentAction,
  AttachmentTrigger,
  AttachmentGroup,
}
