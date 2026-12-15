import { useState } from 'react'
import { Download, FileSpreadsheet, UploadCloud } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { downloadMetricTemplate } from '../api'
import { useImportMetrics } from '../hooks'
import type { MetricImportResult } from '../types'

interface MetricImportSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
}

export const MetricImportSheet = ({ open, onOpenChange }: MetricImportSheetProps) => {
  const [result, setResult] = useState<MetricImportResult | null>(null)
  const [downloading, setDownloading] = useState(false)
  const importMetrics = useImportMetrics()

  const download = async () => {
    setDownloading(true)
    try {
      const blob = await downloadMetricTemplate()
      const url = URL.createObjectURL(blob)
      const anchor = document.createElement('a')
      anchor.href = url
      anchor.download = 'visual-asset-metrics-template.csv'
      anchor.click()
      URL.revokeObjectURL(url)
    } catch (error) {
      console.warn('[visual-asset-center] metric template download failed:', error)
    } finally {
      setDownloading(false)
    }
  }

  const upload = async (file?: File) => {
    if (!file) return
    try {
      setResult(await importMetrics.mutateAsync(file))
    } catch (error) {
      console.warn('[visual-asset-center] metric import rejected:', error)
    }
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="flex w-full flex-col gap-0 p-0 sm:max-w-xl">
        <SheetHeader className="border-b px-5 py-5">
          <SheetTitle>导入真实经营数据</SheetTitle>
          <SheetDescription>
            当前支持 CSV / XLSX。系统会校验曝光、点击、订单和 GMV，并跳过重复行。
          </SheetDescription>
        </SheetHeader>
        <div className="space-y-5 px-5 py-5">
          <Button
            variant="outline"
            className="w-full"
            onClick={() => void download()}
            disabled={downloading}
          >
            <Download className="mr-2 h-4 w-4" />
            下载标准模板
          </Button>
          <label className="hover:bg-muted/40 flex min-h-40 cursor-pointer flex-col items-center justify-center rounded-2xl border border-dashed p-6 text-center transition">
            <UploadCloud className="mb-3 h-8 w-8" />
            <span className="font-semibold">选择填写完成的数据文件</span>
            <span className="text-muted-foreground mt-1 text-sm">
              单文件最大 5 MB，最多 5000 行
            </span>
            <input
              type="file"
              accept=".csv,.xlsx,text/csv,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
              className="sr-only"
              onChange={(event) => {
                void upload(event.target.files?.[0])
                event.target.value = ''
              }}
            />
          </label>
          {importMetrics.isPending && (
            <div className="text-muted-foreground flex items-center justify-center gap-2 text-sm">
              <FileSpreadsheet className="h-4 w-4 animate-pulse" />
              正在校验并导入…
            </div>
          )}
          {result && (
            <Alert>
              <FileSpreadsheet className="h-4 w-4" />
              <AlertTitle>导入批次 #{result.batchId}</AlertTitle>
              <AlertDescription>
                共 {result.totalRows} 行，成功 {result.importedRows} 行，重复跳过{' '}
                {result.skippedRows} 行，错误 {result.errorRows} 行。
                {result.errors.length > 0 && (
                  <div className="mt-2 max-h-32 overflow-y-auto text-xs">
                    {result.errors.slice(0, 20).map((error) => (
                      <p key={`${error.row}-${error.message}`}>
                        第 {error.row} 行：{error.message}
                      </p>
                    ))}
                  </div>
                )}
              </AlertDescription>
            </Alert>
          )}
        </div>
      </SheetContent>
    </Sheet>
  )
}
