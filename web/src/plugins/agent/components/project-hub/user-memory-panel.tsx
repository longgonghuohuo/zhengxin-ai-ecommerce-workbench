import { useEffect, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { Copy, Loader2, Save, Trash2 } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'
import { Switch } from '@/components/ui/switch'
import { Badge } from '@/components/ui/badge'
import { Skeleton } from '@/components/ui/skeleton'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { copyText } from '@/lib/clipboard'
import { getMyUserMemory, saveUserMemory, deleteUserMemory } from '../../api'

/**
 * UserMemoryPanel 自定义视图里的「记忆」面板（类 Claude Memory 设置页）：
 * 记忆是一篇跨会话的私有文档，注入到当前用户的所有对话；对话结束闲置约 1 小时后，
 * 后台用快速模型把整段对话规整进这篇记忆。这里支持整篇直接编辑（复制/粘贴）、开关注入、清空。
 */
export function UserMemoryPanel() {
  const queryClient = useQueryClient()
  const [draft, setDraft] = useState('')
  const [dirty, setDirty] = useState(false)
  const [clearConfirmOpen, setClearConfirmOpen] = useState(false)

  const memoryQuery = useQuery({
    queryKey: ['agentUserMemory'],
    queryFn: getMyUserMemory,
  })
  const memory = memoryQuery.data

  // 服务端数据到达/更新时同步草稿；用户已手动编辑（dirty）则不覆盖
  useEffect(() => {
    if (memory && !dirty) {
      setDraft(memory.content ?? '')
    }
  }, [memory, dirty])

  const invalidate = () =>
    queryClient.invalidateQueries({ queryKey: ['agentUserMemory'] })

  const saveMutation = useMutation({
    mutationFn: saveUserMemory,
    onSuccess: async () => {
      await invalidate()
      setDirty(false)
      toast.success('记忆已保存')
    },
    onError: (e) => toast.error(`保存失败: ${e.message}`),
  })

  const toggleMutation = useMutation({
    mutationFn: (enabled: boolean) => saveUserMemory({ enabled }),
    onSuccess: async (_, enabled) => {
      await invalidate()
      toast.success(enabled ? '记忆已开启' : '记忆已关闭')
    },
    onError: (e) => toast.error(`操作失败: ${e.message}`),
  })

  const clearMutation = useMutation({
    mutationFn: deleteUserMemory,
    onSuccess: async () => {
      await invalidate()
      setDraft('')
      setDirty(false)
      setClearConfirmOpen(false)
      toast.success('记忆已清空')
    },
    onError: (e) => toast.error(`清空失败: ${e.message}`),
  })

  const handleCopy = async () => {
    if (await copyText(draft)) {
      toast.success('已复制到剪贴板')
    } else {
      toast.error('复制失败')
    }
  }

  const enabled = memory?.enabled !== false
  const updatedAt = memory?.UpdatedAt
    ? new Date(memory.UpdatedAt).toLocaleString('zh-CN', {
        month: 'short',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
      })
    : ''

  return (
    <div className="min-w-0 flex-1 overflow-y-auto">
      <div className="w-full px-8 py-8">
        {/* 标题区：与技能详情页对齐（标题 + 右侧开关/保存） */}
        <div className="flex items-start justify-between gap-4">
          <h1 className="text-xl font-semibold tracking-tight">记忆</h1>
          <div className="flex shrink-0 items-center gap-3">
            <label className="flex cursor-pointer items-center gap-2 text-sm text-muted-foreground">
              启用记忆
              <Switch
                checked={enabled}
                disabled={toggleMutation.isPending || memoryQuery.isLoading}
                onCheckedChange={(v) => toggleMutation.mutate(v)}
              />
            </label>
            <Button
              size="sm"
              disabled={!dirty || saveMutation.isPending || memoryQuery.isLoading}
              onClick={() => saveMutation.mutate({ content: draft })}
            >
              {saveMutation.isPending ? (
                <Loader2 className="mr-1.5 h-4 w-4 animate-spin" />
              ) : (
                <Save className="mr-1.5 h-4 w-4" />
              )}
              保存
            </Button>
          </div>
        </div>

        <p className="mt-2 max-w-2xl text-sm leading-relaxed text-muted-foreground">
          记忆是关于你的跨对话长期信息，会注入到你的所有对话（仅自己可见）。
          对话结束约 1 小时后，系统会用快速模型把整段对话自动规整进这篇记忆；
          你也可以随时在下方整篇编辑或复制粘贴调整。
        </p>

        {/* 元信息：来源 / 更新时间 */}
        <div className="mt-4 flex items-center gap-2 border-b border-border/60 pb-4 text-xs text-muted-foreground">
          {memory?.content?.trim() ? (
            <>
              <Badge variant="secondary" className="font-normal">
                {memory?.source === 'auto' ? '自动规整' : '手动编辑'}
              </Badge>
              {updatedAt && <span>更新于 {updatedAt}</span>}
            </>
          ) : (
            <span>还没有记忆——聊过的对话闲置 1 小时后会自动规整进来，也可以直接写一篇</span>
          )}
        </div>

        {/* 记忆正文：卡片内整篇编辑（复制/粘贴同一入口） */}
        <div className="mt-6">
          <div className="mb-2 flex items-center justify-between">
            <p className="text-xs text-muted-foreground">记忆内容</p>
            <div className="flex items-center gap-1">
              <Button
                type="button"
                variant="ghost"
                size="sm"
                className="h-7 gap-1.5 text-muted-foreground"
                disabled={!draft.trim()}
                onClick={handleCopy}
              >
                <Copy className="h-3.5 w-3.5" />
                复制
              </Button>
              <Button
                type="button"
                variant="ghost"
                size="sm"
                className="h-7 gap-1.5 text-muted-foreground hover:text-destructive"
                disabled={!memory?.content?.trim() || clearMutation.isPending}
                onClick={() => setClearConfirmOpen(true)}
              >
                <Trash2 className="h-3.5 w-3.5" />
                清空
              </Button>
            </div>
          </div>
          <div className="rounded-xl border border-border/60 bg-muted/20 p-6">
            {memoryQuery.isLoading ? (
              <div className="space-y-2">
                {Array.from({ length: 6 }).map((_, i) => (
                  <Skeleton key={i} className="h-4 w-full" />
                ))}
              </div>
            ) : (
              <Textarea
                value={draft}
                onChange={(e) => {
                  setDraft(e.target.value)
                  setDirty(true)
                }}
                rows={16}
                placeholder={
                  '例如：\n- 我是内容运营，主要负责新媒体渠道\n- 回答一律用中文，先给结论再给理由\n- 周报固定周五下午整理'
                }
                className="min-h-[320px] resize-y border-0 bg-transparent p-0 text-sm leading-relaxed shadow-none focus-visible:ring-0"
              />
            )}
          </div>
        </div>
      </div>

      {/* 清空确认 */}
      <AlertDialog open={clearConfirmOpen} onOpenChange={setClearConfirmOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>确认清空记忆？</AlertDialogTitle>
            <AlertDialogDescription>
              将删除整篇全局记忆，此操作无法撤销。之后的对话不再带有这些背景，
              新的记忆会随后续对话重新规整。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
              onClick={() => clearMutation.mutate()}
            >
              {clearMutation.isPending ? '清空中…' : '清空'}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
