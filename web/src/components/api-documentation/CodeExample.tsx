import React from 'react'
import { Button } from '@/components/ui/button'
import { Copy } from 'lucide-react'
import { CopyHandler } from './types'

interface CodeExampleProps {
  title: string
  code: string
  language?: string
  onCopy: CopyHandler
  copyMessage?: string
}

export function CodeExample({ title, code, onCopy, copyMessage = '代码已复制' }: CodeExampleProps) {
  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h3 className="text-lg font-semibold">{title}</h3>
        <Button size="sm" variant="outline" onClick={() => onCopy(code, copyMessage)}>
          <Copy className="h-4 w-4" />
        </Button>
      </div>
      <div className="bg-background border rounded-lg overflow-hidden">
        <pre className="text-sm p-4 whitespace-pre-wrap break-all">
          <code>{code}</code>
        </pre>
      </div>
    </div>
  )
}
