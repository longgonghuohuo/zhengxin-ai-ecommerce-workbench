import { Bot, Copy, Download, ExternalLink, FileJson, Pencil, Trash2, Wrench } from 'lucide-react'
import { toast } from 'sonner'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import {
  downloadTextFile,
  exportCapabilityJSON,
  exportCapabilityMarkdown,
  toCapabilityInput,
} from '../lib'
import type { CapabilityAsset } from '../types'

interface CapabilityDetailSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  asset?: CapabilityAsset | null
  onEdit: () => void
  onDelete: () => void
}

const safeFileName = (name: string) => name.replace(/[\\/:*?"<>|]/g, '-').trim() || '能力资产'

export function CapabilityDetailSheet({
  open,
  onOpenChange,
  asset,
  onEdit,
  onDelete,
}: CapabilityDetailSheetProps) {
  if (!asset) return null

  const copyMaster = async () => {
    try {
      await navigator.clipboard.writeText(asset.masterContent)
      toast.success('公共母版已复制')
    } catch (error) {
      console.warn('[capability-library] 复制公共母版失败:', error)
      toast.error('复制失败，请手动选择文本')
    }
  }

  const openAgentCenter = () => {
    void copyMaster()
    window.open('/agent/list', '_blank', 'noopener,noreferrer')
  }

  const exportMarkdown = () => {
    try {
      downloadTextFile(
        `${safeFileName(asset.name)}.md`,
        exportCapabilityMarkdown(toCapabilityInput(asset)),
        'text/markdown;charset=utf-8'
      )
      toast.success('Markdown 已导出')
    } catch (error) {
      console.warn('[capability-library] 导出 Markdown 失败:', error)
      toast.error('Markdown 导出失败')
    }
  }

  const exportJSON = () => {
    try {
      downloadTextFile(
        `${safeFileName(asset.name)}.json`,
        exportCapabilityJSON([toCapabilityInput(asset)]),
        'application/json;charset=utf-8'
      )
      toast.success('JSON 已导出')
    } catch (error) {
      console.warn('[capability-library] 导出 JSON 失败:', error)
      toast.error('JSON 导出失败')
    }
  }

  const Icon = asset.assetType === 'agent' ? Bot : Wrench
  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-full overflow-y-auto sm:w-[760px] sm:max-w-[760px]">
        <SheetHeader>
          <SheetTitle className="flex items-center gap-2">
            <Icon className="size-5" />
            {asset.name}
          </SheetTitle>
          <SheetDescription>查看公共母版、适用场景、内部备注和导出操作。</SheetDescription>
        </SheetHeader>
        <div className="space-y-6 px-4 pb-6">
          <div className="flex flex-wrap gap-2">
            <Badge>{asset.assetType === 'agent' ? 'Agent' : 'Skill'}</Badge>
            <Badge variant="outline">{asset.businessModule || '未分类'}</Badge>
            <Badge variant="outline">{asset.scene || '未分类'}</Badge>
            {asset.primaryCategory && (
              <Badge variant="outline">
                {[asset.primaryCategory, asset.secondaryCategory].filter(Boolean).join(' / ')}
              </Badge>
            )}
            {asset.status === 0 && <Badge variant="secondary">已停用</Badge>}
          </div>
          <div className="grid gap-4 rounded-lg border p-4 sm:grid-cols-2">
            <div>
              <p className="text-xs text-muted-foreground">解决问题</p>
              <p className="mt-1 text-sm leading-relaxed">{asset.problem || '待补充'}</p>
            </div>
            <div>
              <p className="text-xs text-muted-foreground">输入</p>
              <p className="mt-1 text-sm leading-relaxed">{asset.input || '待补充'}</p>
            </div>
            <div>
              <p className="text-xs text-muted-foreground">输出</p>
              <p className="mt-1 text-sm leading-relaxed">{asset.output || '待补充'}</p>
            </div>
            <div>
              <p className="text-xs text-muted-foreground">平台与标签</p>
              <p className="mt-1 text-sm leading-relaxed">
                {[...(asset.platforms ?? []), ...(asset.tags ?? [])].join('、') || '无'}
              </p>
            </div>
            <div>
              <p className="text-xs text-muted-foreground">适用品类</p>
              <p className="mt-1 text-sm leading-relaxed">
                {[asset.primaryCategory, asset.secondaryCategory].filter(Boolean).join(' / ') ||
                  '待补充'}
              </p>
            </div>
          </div>
          <div>
            <div className="mb-2 flex items-center justify-between">
              <h3 className="font-medium">公共母版</h3>
              <Button type="button" size="sm" variant="ghost" onClick={copyMaster}>
                <Copy className="mr-1 size-4" />
                复制
              </Button>
            </div>
            <pre className="max-h-[420px] overflow-auto whitespace-pre-wrap rounded-lg border bg-muted/40 p-4 font-mono text-xs leading-relaxed">
              {asset.masterContent}
            </pre>
          </div>
          {asset.assetType === 'skill' && asset.files.length > 0 && (
            <div>
              <h3 className="mb-2 font-medium">Skill 文件</h3>
              <div className="space-y-2">
                {asset.files.map((file) => (
                  <div key={file.path} className="rounded-lg border px-3 py-2 font-mono text-xs">
                    {file.path}
                  </div>
                ))}
              </div>
            </div>
          )}
          {asset.internalNote && (
            <div>
              <h3 className="mb-2 font-medium">内部备注</h3>
              <p className="rounded-lg border p-3 text-sm leading-relaxed text-muted-foreground">
                {asset.internalNote}
              </p>
            </div>
          )}
          <div className="flex flex-wrap gap-2 border-t pt-4">
            <Button type="button" onClick={onEdit}>
              <Pencil className="mr-1 size-4" />
              编辑母版
            </Button>
            {asset.assetType === 'agent' && (
              <Button type="button" variant="outline" onClick={openAgentCenter}>
                <ExternalLink className="mr-1 size-4" />
                复制并打开智能体中心
              </Button>
            )}
            <Button type="button" variant="outline" onClick={exportMarkdown}>
              <Download className="mr-1 size-4" />
              Markdown
            </Button>
            <Button type="button" variant="outline" onClick={exportJSON}>
              <FileJson className="mr-1 size-4" />
              JSON
            </Button>
            <Button
              type="button"
              variant="ghost"
              className="ml-auto text-destructive hover:text-destructive"
              onClick={onDelete}
            >
              <Trash2 className="mr-1 size-4" />
              删除
            </Button>
          </div>
        </div>
      </SheetContent>
    </Sheet>
  )
}
