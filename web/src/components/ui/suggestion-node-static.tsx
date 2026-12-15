import * as React from 'react'

import type { SlateLeafProps, TSuggestionText } from 'platejs'

import { BaseSuggestionPlugin } from '@platejs/suggestion'
import { SlateLeaf } from 'platejs'

import { cn } from '@/lib/utils'

export function SuggestionLeafStatic(props: SlateLeafProps<TSuggestionText>) {
  const { editor, leaf } = props

  const dataList = editor.getApi(BaseSuggestionPlugin).suggestion.dataList(leaf)
  const hasRemove = dataList.some((data) => data.type === 'remove')
  const diffOperation = { type: hasRemove ? 'delete' : 'insert' } as const

  const Component = ({ delete: 'del', insert: 'ins', update: 'span' } as const)[diffOperation.type]

  return (
    <SlateLeaf
      {...props}
      as={Component}
      className={cn(
        'border-b-2 border-b-brand/[.24] bg-brand/[.08] text-brand/80 no-underline transition-colors duration-200',
        hasRemove && 'border-b-border bg-muted/25 text-muted-foreground line-through'
      )}
    >
      {props.children}
    </SlateLeaf>
  )
}
