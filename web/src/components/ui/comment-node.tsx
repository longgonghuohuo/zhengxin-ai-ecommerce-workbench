'use client'

import * as React from 'react'

import type { TCommentText } from 'platejs'
import type { PlateLeafProps } from 'platejs/react'

import { PlateLeaf } from 'platejs/react'

import { cn } from '@/lib/utils'

export function CommentLeaf(props: PlateLeafProps<TCommentText>) {
  const { children } = props

  return (
    <PlateLeaf
      {...props}
      className={cn(
        'border-b-2 border-b-primary/50 bg-primary/30 transition-colors duration-200',
        'hover:border-b-primary hover:bg-primary/50',
        'cursor-pointer'
      )}
    >
      {children}
    </PlateLeaf>
  )
}
