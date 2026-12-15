import React from 'react'
import { format } from 'date-fns'
import {
  Activity,
  AlertTriangle,
  Copy,
  Database,
  ExternalLink,
  FileText,
  Layers3,
  ListTree,
  User,
} from 'lucide-react'
import { useNavigate } from 'react-router-dom'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Separator } from '@/components/ui/separator'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { toast } from 'sonner'
import type { KnowledgeActivityLog } from '../types'

interface KnowledgeLogDetailSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  log?: KnowledgeActivityLog | null
  knowledgeBaseName?: string
}

const actionLabelMap: Record<string, string> = {
  knowledge_base_created: '创建知识库',
  knowledge_base_updated: '更新知识库',
  knowledge_base_deleted: '删除知识库',
  document_uploaded: '上传文档',
  document_reprocessed: '重新处理文档',
  document_deleted: '删除文档',
  document_process_completed: '文档处理完成',
  document_process_failed: '文档处理失败',
  chunk_created: '新增知识块',
  chunk_updated: '更新知识块',
  chunk_deleted: '删除知识块',
  qa_item_created: '新增QA问答',
  qa_item_updated: '更新QA问答',
  qa_item_deleted: '删除QA问答',
  qa_item_imported: '导入QA问答',
  qa_item_import_failed: 'QA导入失败',
}

const resourceLabelMap: Record<string, string> = {
  knowledge_base: '知识库',
  document: '文档',
  chunk: '知识块',
  qa_item: 'QA问答',
}

const sourceLabelMap: Record<string, string> = {
  user: '用户操作',
  system: '系统处理',
}

const levelLabelMap: Record<string, string> = {
  info: '正常',
  error: '异常',
}

const formatDateTime = (value?: string) => {
  if (!value) return '-'
  return format(new Date(value), 'yyyy-MM-dd HH:mm:ss')
}

const getActionLabel = (action?: string) => {
  if (!action) return '-'
  return actionLabelMap[action] || action
}

const getResourceLabel = (resourceType?: string) => {
  if (!resourceType) return '-'
  return resourceLabelMap[resourceType] || resourceType
}

const getSourceLabel = (source?: string) => {
  if (!source) return '-'
  return sourceLabelMap[source] || source
}

const getLevelLabel = (level?: string) => {
  if (!level) return '-'
  return levelLabelMap[level] || level
}

const renderDelta = (log: KnowledgeActivityLog) => {
  const parts: string[] = []
  if (log.documentDelta) {
    parts.push(`文档 ${log.documentDelta > 0 ? '+' : ''}${log.documentDelta}`)
  }
  if (log.chunkDelta) {
    parts.push(`分块 ${log.chunkDelta > 0 ? '+' : ''}${log.chunkDelta}`)
  }
  return parts.length > 0 ? parts.join(' / ') : '无存量变化'
}

const getOperatorName = (log: KnowledgeActivityLog) => {
  return (
    log.operator?.nickName || log.operator?.userName || (log.source === 'system' ? '系统' : '-')
  )
}

const DetailItem = ({ label, value }: { label: string; value: React.ReactNode }) => (
  <div className="space-y-1">
    <div className="text-xs font-medium uppercase tracking-wide text-muted-foreground">{label}</div>
    <div className="text-sm text-foreground">{value}</div>
  </div>
)

export function KnowledgeLogDetailSheet({
  open,
  onOpenChange,
  log,
  knowledgeBaseName,
}: KnowledgeLogDetailSheetProps) {
  const navigate = useNavigate()

  if (!log) {
    return null
  }

  const hasDelta = Boolean(log.documentDelta || log.chunkDelta)
  const canViewKnowledgeBase =
    Boolean(log.knowledgeBaseID) && log.action !== 'knowledge_base_deleted'
  const canViewDocument = Boolean(log.documentID) && log.action !== 'document_deleted'
  const canViewChunk = Boolean(log.documentID && log.chunkID) && log.action !== 'chunk_deleted'

  const buildKnowledgeDetailPath = (target: 'knowledgeBase' | 'document' | 'chunk') => {
    const params = new URLSearchParams({
      kbId: String(log.knowledgeBaseID),
    })

    if (target === 'document' || target === 'chunk') {
      params.set('tab', 'documents')
      if (log.documentID) {
        params.set('documentId', String(log.documentID))
      }
    }

    if (target === 'chunk' && log.chunkID) {
      params.set('chunkId', String(log.chunkID))
    }

    return `/knowledge/kb/detail?${params.toString()}`
  }

  const handleNavigate = (target: 'knowledgeBase' | 'document' | 'chunk') => {
    navigate(buildKnowledgeDetailPath(target))
    onOpenChange(false)
  }

  const handleCopy = async () => {
    const lines = [
      `动作：${getActionLabel(log.action)}`,
      `时间：${formatDateTime(log.CreatedAt)}`,
      `知识库：${knowledgeBaseName || `#${log.knowledgeBaseID}`}`,
      `资源类型：${getResourceLabel(log.resourceType)}`,
      `资源 ID：${log.resourceID || '-'}`,
      `来源：${getSourceLabel(log.source)}`,
      `级别：${getLevelLabel(log.level)}`,
      `操作人：${getOperatorName(log)}`,
      `文档 ID：${log.documentID || '-'}`,
      `知识块 ID：${log.chunkID || '-'}`,
      `变化：${renderDelta(log)}`,
      `说明：${log.message}`,
      `详情：${log.detail || '暂无额外说明'}`,
    ]

    try {
      await navigator.clipboard.writeText(lines.join('\n'))
      toast.success('日志详情已复制')
    } catch {
      toast.error('复制失败，请稍后重试')
    }
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-full overflow-y-auto px-0 sm:max-w-2xl">
        <SheetHeader className="space-y-4 border-b bg-secondary/70 px-6 pb-5">
          <div className="space-y-3">
            <div className="flex flex-wrap items-center gap-2">
              <Badge variant={log.level === 'error' ? 'destructive' : 'secondary'}>
                {getActionLabel(log.action)}
              </Badge>
              <Badge variant="outline">{getResourceLabel(log.resourceType)}</Badge>
              <Badge variant="outline">{getSourceLabel(log.source)}</Badge>
              <Badge variant="outline">{getLevelLabel(log.level)}</Badge>
            </div>
            <div className="space-y-1">
              <SheetTitle className="text-xl">{log.message}</SheetTitle>
              <SheetDescription>
                {knowledgeBaseName
                  ? `知识库：${knowledgeBaseName}`
                  : `知识库 ID：${log.knowledgeBaseID}`}
              </SheetDescription>
            </div>
          </div>
        </SheetHeader>

        <div className="space-y-6 px-6 py-6">
          <div className="flex flex-wrap gap-2">
            <Button
              variant="outline"
              className="gap-2"
              onClick={() => handleNavigate('knowledgeBase')}
              disabled={!canViewKnowledgeBase}
            >
              <ExternalLink className="h-4 w-4" />
              去知识库
            </Button>
            <Button
              variant="outline"
              className="gap-2"
              onClick={() => handleNavigate('document')}
              disabled={!canViewDocument}
            >
              <FileText className="h-4 w-4" />
              看文档
            </Button>
            <Button
              variant="outline"
              className="gap-2"
              onClick={() => handleNavigate('chunk')}
              disabled={!canViewChunk}
            >
              <ListTree className="h-4 w-4" />
              看知识块
            </Button>
          </div>

          <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
            <Card className="border-border/80">
              <CardHeader className="pb-2">
                <CardTitle className="flex items-center gap-2 text-sm">
                  <Activity className="h-4 w-4" />
                  基本信息
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <DetailItem label="发生时间" value={formatDateTime(log.CreatedAt)} />
                <DetailItem label="动作类型" value={getActionLabel(log.action)} />
                <DetailItem label="资源类型" value={getResourceLabel(log.resourceType)} />
                <DetailItem label="资源 ID" value={log.resourceID || '-'} />
              </CardContent>
            </Card>

            <Card className="border-border/80">
              <CardHeader className="pb-2">
                <CardTitle className="flex items-center gap-2 text-sm">
                  <User className="h-4 w-4" />
                  操作上下文
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <DetailItem label="操作来源" value={getSourceLabel(log.source)} />
                <DetailItem label="操作人" value={getOperatorName(log)} />
                <DetailItem label="操作人 ID" value={log.operatorID || '-'} />
                <DetailItem label="状态级别" value={getLevelLabel(log.level)} />
              </CardContent>
            </Card>
          </div>

          <Card
            className={
              log.level === 'error' ? 'border-red-200 bg-red-50/60' : 'border-border/80'
            }
          >
            <CardHeader className="pb-2">
              <CardTitle className="flex items-center gap-2 text-sm">
                {log.level === 'error' ? (
                  <AlertTriangle className="h-4 w-4 text-red-600" />
                ) : (
                  <Database className="h-4 w-4" />
                )}
                变更摘要
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-3">
              <div className="text-sm text-muted-foreground">{renderDelta(log)}</div>
              {hasDelta ? (
                <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                  <div className="rounded-lg border border-border bg-background px-3 py-3">
                    <div className="mb-1 flex items-center gap-2 text-sm font-medium text-muted-foreground">
                      <FileText className="h-4 w-4" />
                      文档变化
                    </div>
                    <div className="text-lg font-semibold">
                      {log.documentDelta > 0 ? '+' : ''}
                      {log.documentDelta}
                    </div>
                  </div>
                  <div className="rounded-lg border border-border bg-background px-3 py-3">
                    <div className="mb-1 flex items-center gap-2 text-sm font-medium text-muted-foreground">
                      <Layers3 className="h-4 w-4" />
                      分块变化
                    </div>
                    <div className="text-lg font-semibold">
                      {log.chunkDelta > 0 ? '+' : ''}
                      {log.chunkDelta}
                    </div>
                  </div>
                </div>
              ) : null}
            </CardContent>
          </Card>

          <Card className="border-border/80">
            <CardHeader className="pb-2">
              <CardTitle className="text-sm">关联对象</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <DetailItem label="知识库 ID" value={log.knowledgeBaseID} />
              <DetailItem label="文档 ID" value={log.documentID || '-'} />
              <DetailItem label="知识块 ID" value={log.chunkID || '-'} />
              <DetailItem label="组织 ID" value={log.orgId || '-'} />
            </CardContent>
          </Card>

          <Separator />

          <div className="space-y-3">
            <div className="text-sm font-semibold text-foreground">详细说明</div>
            <div className="rounded-xl border border-border bg-secondary/70 p-4 text-sm leading-6 whitespace-pre-wrap break-words text-muted-foreground">
              {log.detail || '暂无额外说明'}
            </div>
          </div>
        </div>

        <SheetFooter className="border-t bg-secondary/70 px-6 py-4 sm:flex-row sm:justify-between">
          <div className="text-xs text-muted-foreground">日志 ID #{log.ID}</div>
          <div className="flex gap-2">
            <Button variant="outline" className="gap-2" onClick={handleCopy}>
              <Copy className="h-4 w-4" />
              复制详情
            </Button>
          </div>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  )
}
