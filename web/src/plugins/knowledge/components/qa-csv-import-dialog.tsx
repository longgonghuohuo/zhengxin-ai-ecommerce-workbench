import { useState } from 'react'
import { Download, FileSpreadsheet, Upload } from 'lucide-react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { ScrollArea } from '@/components/ui/scroll-area'
import { downloadQaTemplate, importQaCsv } from '../api'
import type { ImportQaResult } from '../types'

interface QaCsvImportDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  knowledgeBaseID: number
  onSuccess: () => void
}

export function QaCsvImportDialog({
  open,
  onOpenChange,
  knowledgeBaseID,
  onSuccess,
}: QaCsvImportDialogProps) {
  const [file, setFile] = useState<File | null>(null)
  const [result, setResult] = useState<ImportQaResult | null>(null)
  const [isSubmitting, setIsSubmitting] = useState(false)

  const handleImport = async () => {
    if (!file) {
      toast.error('请先选择 CSV 文件')
      return
    }

    try {
      setIsSubmitting(true)
      const importResult = await importQaCsv(knowledgeBaseID, file)
      setResult(importResult)
      if (importResult.failed > 0) {
        toast.warning(`导入完成：成功 ${importResult.success} 条，失败 ${importResult.failed} 条`)
      } else {
        toast.success(`成功导入 ${importResult.success} 条 QA 问答`)
      }
      onSuccess()
    } catch (error: unknown) {
      toast.error(error instanceof Error ? error.message : '导入失败')
    } finally {
      setIsSubmitting(false)
    }
  }

  const handleDownloadTemplate = async () => {
    try {
      await downloadQaTemplate()
    } catch (error: unknown) {
      toast.error(error instanceof Error ? error.message : '下载模板失败')
    }
  }

  const handleOpenChange = (nextOpen: boolean) => {
    if (!nextOpen) {
      setFile(null)
      setResult(null)
    }
    onOpenChange(nextOpen)
  }

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent className="max-w-2xl">
        <DialogHeader>
          <DialogTitle>导入 QA CSV</DialogTitle>
          <DialogDescription>
            模板列固定为“标准问、相似问、答案”，相似问建议用 <code>|</code> 分隔。
          </DialogDescription>
        </DialogHeader>

        <div className="space-y-4">
          <div className="rounded-2xl border border-dashed p-6">
            <div className="flex items-center gap-3 text-sm text-muted-foreground">
              <FileSpreadsheet className="h-5 w-5 text-muted-foreground" />
              <span>{file ? file.name : '请选择一个 CSV 文件'}</span>
            </div>
            <input
              type="file"
              accept=".csv,text/csv"
              className="mt-4 block w-full text-sm"
              onChange={(event) => setFile(event.target.files?.[0] || null)}
            />
          </div>

          {result?.errors?.length ? (
            <div className="rounded-2xl border bg-secondary p-4">
              <div className="mb-3 text-sm font-medium">失败明细</div>
              <ScrollArea className="h-48">
                <div className="space-y-2">
                  {result.errors.map((error) => (
                    <div key={`${error.row}-${error.message}`} className="text-sm text-muted-foreground">
                      第 {error.row} 行：{error.message}
                    </div>
                  ))}
                </div>
              </ScrollArea>
            </div>
          ) : null}
        </div>

        <DialogFooter className="justify-between sm:justify-between">
          <Button type="button" variant="outline" onClick={handleDownloadTemplate}>
            <Download className="mr-2 h-4 w-4" />
            下载模板
          </Button>
          <div className="flex items-center gap-2">
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
              取消
            </Button>
            <Button type="button" onClick={handleImport} disabled={!file || isSubmitting}>
              <Upload className="mr-2 h-4 w-4" />
              {isSubmitting ? '导入中...' : '开始导入'}
            </Button>
          </div>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
