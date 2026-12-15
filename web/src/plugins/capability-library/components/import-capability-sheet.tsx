import { useRef, useState } from 'react'
import { FileUp, Upload } from 'lucide-react'
import { toast } from 'sonner'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { parseCapabilityImport } from '../lib'
import type { CapabilityImportEnvelope } from '../types'

interface ImportCapabilitySheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  isImporting?: boolean
  onImport: (data: CapabilityImportEnvelope) => void
}

export function ImportCapabilitySheet({
  open,
  onOpenChange,
  isImporting,
  onImport,
}: ImportCapabilitySheetProps) {
  const inputRef = useRef<HTMLInputElement>(null)
  const [preview, setPreview] = useState<CapabilityImportEnvelope | null>(null)
  const [fileName, setFileName] = useState('')

  const readFile = async (file: File) => {
    try {
      const parsed = parseCapabilityImport(await file.text(), file.name)
      setPreview(parsed)
      setFileName(file.name)
      toast.success(`已解析 ${parsed.assets.length} 项能力`)
    } catch (error) {
      console.warn('[capability-library] 解析导入文件失败:', error)
      setPreview(null)
      toast.error(error instanceof Error ? error.message : '导入文件解析失败')
    }
  }

  return (
    <Sheet
      open={open}
      onOpenChange={(next) => {
        onOpenChange(next)
        if (!next) {
          setPreview(null)
          setFileName('')
        }
      }}
    >
      <SheetContent className="w-full overflow-y-auto sm:w-[620px] sm:max-w-[620px]">
        <SheetHeader>
          <SheetTitle>导入提示词或 Skill</SheetTitle>
          <SheetDescription>
            Markdown 用于单项副本导入，JSON 用于批量导入并保留 Skill 文件。
          </SheetDescription>
        </SheetHeader>
        <div className="space-y-5 px-4 py-2">
          <input
            ref={inputRef}
            type="file"
            accept=".md,.markdown,.json,text/markdown,application/json"
            className="hidden"
            onChange={(event) => {
              const file = event.target.files?.[0]
              if (file) void readFile(file)
              event.target.value = ''
            }}
          />
          <button
            type="button"
            onClick={() => inputRef.current?.click()}
            className="flex w-full flex-col items-center justify-center gap-3 rounded-lg border border-dashed px-6 py-12 text-center hover:bg-muted/50"
          >
            <FileUp className="size-8 text-muted-foreground" />
            <div>
              <p className="font-medium">选择 Markdown 或 JSON 文件</p>
              <p className="mt-1 text-sm text-muted-foreground">
                Markdown 导入单项；JSON 可批量并完整保留 Skill 文件。
              </p>
            </div>
          </button>
          {preview && (
            <Alert>
              <Upload className="size-4" />
              <AlertTitle>{fileName}</AlertTitle>
              <AlertDescription>
                共 {preview.assets.length} 项，其中 Agent{' '}
                {preview.assets.filter((item) => item.assetType === 'agent').length} 项、Skill{' '}
                {preview.assets.filter((item) => item.assetType === 'skill').length} 项。带 UUID
                的资产会更新原记录，无 UUID 的会新建。
              </AlertDescription>
            </Alert>
          )}
          <div className="rounded-lg bg-muted/50 p-3 text-xs leading-relaxed text-muted-foreground">
            导入由后端整批校验并在同一事务执行；任一项类型、内容或文件路径非法时，整批不会写入。
          </div>
        </div>
        <SheetFooter className="border-t">
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button
            type="button"
            disabled={!preview || isImporting}
            onClick={() => preview && onImport(preview)}
          >
            {isImporting ? '导入中…' : `导入${preview ? ` ${preview.assets.length} 项` : ''}`}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  )
}
