import { useState } from 'react'
import { AlertCircle, Download, LoaderCircle, RotateCw } from 'lucide-react'
import { toast } from 'sonner'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { TaskImagePreview } from './task-image-preview'
import { downloadMediaAsset } from '@/plugins/detail-page-generator/utils'
import { useRetryApparelResult } from '../hooks'
import type { ApparelResult, ApparelResultStatus } from '../types'

const STATUS_LABEL: Record<ApparelResultStatus, string> = {
  queued: '排队中',
  processing: '生成中',
  succeeded: '已完成',
  failed: '失败',
  canceled: '已取消',
}

const STATUS_VARIANT: Record<ApparelResultStatus, 'default' | 'secondary' | 'destructive'> = {
  queued: 'secondary',
  processing: 'secondary',
  succeeded: 'default',
  failed: 'destructive',
  canceled: 'secondary',
}

interface ResultGridProps {
  canRetry?: boolean
  canManage?: boolean
  results: ApparelResult[]
  outputCount: number
  aspectRatio: string
}

export const ResultGrid = ({
  results,
  outputCount,
  aspectRatio,
  canRetry = false,
  canManage = false,
}: ResultGridProps) => {
  const retry = useRetryApparelResult()
  const [downloadingId, setDownloadingId] = useState<number | null>(null)
  const download = async (result: ApparelResult) => {
    if (!result.generatedAssetId || downloadingId !== null) return
    setDownloadingId(result.ID)
    try {
      await downloadMediaAsset(result.generatedAssetId, `apparel-${result.taskId}-${result.slot}`)
    } catch (error) {
      console.warn('[apparel-visual] 下载生成结果失败:', error)
      toast.error(error instanceof Error ? error.message : '图片下载失败')
    } finally {
      setDownloadingId(null)
    }
  }
  const slots = results.length > 0 ? results : []

  if (slots.length === 0) {
    return (
      <div className="text-muted-foreground grid grid-cols-2 gap-3">
        {Array.from({ length: outputCount }).map((_, index) => (
          <div
            key={index}
            className="bg-muted/30 grid place-items-center rounded-2xl border border-dashed text-xs"
            style={{ aspectRatio }}
          >
            #{index + 1}
          </div>
        ))}
      </div>
    )
  }

  return (
    <div className="grid grid-cols-2 gap-3">
      {slots.map((result) => (
        <figure key={result.ID} className="bg-card overflow-hidden rounded-2xl border">
          <div className="bg-muted relative" style={{ aspectRatio }}>
            {result.status === 'succeeded' && result.generatedAssetId ? (
              <TaskImagePreview
                assetId={result.generatedAssetId}
                title={`第 ${result.slot} 张结果`}
                className="h-full w-full object-contain"
              />
            ) : (
              <div className="text-muted-foreground grid h-full place-items-center gap-2 p-4 text-center">
                {result.status === 'processing' || result.status === 'queued' ? (
                  <LoaderCircle className="h-6 w-6 animate-spin" />
                ) : (
                  <AlertCircle className="h-6 w-6" />
                )}
                <span className="text-xs leading-5">
                  {result.errorMessage || STATUS_LABEL[result.status]}
                </span>
              </div>
            )}
            <span className="bg-background/90 pointer-events-none absolute top-2 left-2 rounded-full px-2 py-0.5 text-[11px] font-bold">
              #{result.slot}
            </span>
          </div>
          <figcaption className="flex items-center justify-between gap-2 px-3 py-2">
            <Badge variant={STATUS_VARIANT[result.status]} className="rounded-full">
              {STATUS_LABEL[result.status]}
            </Badge>
            {result.status === 'succeeded' && result.generatedAssetId && (
              <Button
                type="button"
                size="sm"
                variant="ghost"
                aria-label={`下载第 ${result.slot} 张结果`}
                disabled={downloadingId !== null}
                onClick={() => void download(result)}
              >
                {downloadingId === result.ID ? (
                  <LoaderCircle className="mr-1.5 h-3.5 w-3.5 animate-spin" />
                ) : (
                  <Download className="mr-1.5 h-3.5 w-3.5" />
                )}
                下载
              </Button>
            )}
            {canManage && (result.status === 'failed' || result.status === 'canceled') && (
              <Button
                type="button"
                size="sm"
                variant="ghost"
                disabled={retry.isPending || !canRetry}
                onClick={() => retry.mutate(result.ID)}
              >
                <RotateCw className="mr-1.5 h-3.5 w-3.5" />
                重试这张
              </Button>
            )}
          </figcaption>
        </figure>
      ))}
    </div>
  )
}
