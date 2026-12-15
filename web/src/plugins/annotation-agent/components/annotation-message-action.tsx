import { useEffect, useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { MessageSquareText, Pencil, Trash2 } from 'lucide-react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Textarea } from '@/components/ui/textarea'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'
import {
  useAnnotationSessionContext,
  useCreateMessageAnnotation,
  useDeleteMessageAnnotation,
  useOwnMessageAnnotations,
  useUpdateMessageAnnotation,
} from '../hooks'

const selectionInsideMessage = (messageID: string, fullText: string) => {
  const selection = window.getSelection()
  if (!selection || selection.isCollapsed || selection.rangeCount === 0) return ''
  const range = selection.getRangeAt(0)
  const node = range.commonAncestorContainer
  const element = node.nodeType === Node.ELEMENT_NODE ? (node as Element) : node.parentElement
  const container = element?.closest('[data-annotation-message-id]')
  if (container?.getAttribute('data-annotation-message-id') !== messageID) return ''
  const quote = selection.toString().trim()
  return quote && fullText.includes(quote) ? quote : ''
}

export const AnnotationMessageAction = ({
  sessionId,
  messageID,
  messageText,
}: {
  sessionId: string
  messageID?: string
  messageText: string
}) => {
  const queryClient = useQueryClient()
  const [open, setOpen] = useState(false)
  const [quote, setQuote] = useState('')
  const [note, setNote] = useState('')
  const [editingID, setEditingID] = useState<number | null>(null)
  const [editingNote, setEditingNote] = useState('')
  const { confirm, ConfirmDialog } = useConfirmDialog()
  const persistedMessageID = messageID ?? ''
  const contextQuery = useAnnotationSessionContext(sessionId, Boolean(sessionId))
  const notesQuery = useOwnMessageAnnotations(
    sessionId,
    persistedMessageID,
    open && contextQuery.data?.enabled === true && Boolean(persistedMessageID)
  )
  const createMutation = useCreateMessageAnnotation(sessionId, persistedMessageID)
  const deleteMutation = useDeleteMessageAnnotation(sessionId, persistedMessageID)
  const updateMutation = useUpdateMessageAnnotation(sessionId, persistedMessageID)

  useEffect(() => {
    if (messageID || contextQuery.data?.enabled !== true) return
    void queryClient
      .invalidateQueries({ queryKey: ['chatMessages', sessionId] })
      .catch((error) => console.warn('[annotation-agent] 回读已完成消息的正式编号失败:', error))
  }, [contextQuery.data?.enabled, messageID, queryClient, sessionId])

  if (!contextQuery.data?.enabled || !messageID) return null

  const openSheet = () => {
    setQuote(selectionInsideMessage(messageID, messageText))
    setOpen(true)
  }

  const submit = () => {
    if (!note.trim()) {
      toast.error('请填写批注')
      return
    }
    createMutation.mutate(
      { sessionID: sessionId, messageID, quote, note: note.trim() },
      {
        onSuccess: () => {
          setNote('')
          setQuote('')
        },
      }
    )
  }

  return (
    <>
      <Tooltip>
        <TooltipTrigger asChild>
          <Button
            type="button"
            variant="outline"
            size="sm"
            className="h-7 gap-1.5 rounded-lg px-2 text-xs text-muted-foreground hover:text-foreground"
            onClick={openSheet}
            aria-label="批注这条 AI 回复"
            data-persistent-message-action
          >
            <MessageSquareText className="h-3.5 w-3.5" />
            <span>批注</span>
          </Button>
        </TooltipTrigger>
        <TooltipContent side="bottom" className="text-xs">
          批注
        </TooltipContent>
      </Tooltip>
      <Sheet open={open} onOpenChange={setOpen}>
        <SheetContent className="w-full overflow-y-auto sm:w-[520px] sm:max-w-[520px]">
          <SheetHeader>
            <SheetTitle>批注这条 AI 回复</SheetTitle>
            <SheetDescription>
              自愿填写，不用于员工评分。批注意见会对使用同一智能体、同一提示词版本的成员可见；只有你主动公开对话后，成员才会看到对应问题和
              AI 回复。有权限的管理者仍可查看并导出这条批注及其对应会话。
            </SheetDescription>
          </SheetHeader>

          <div className="space-y-5 px-4 pb-4">
            <div className="rounded-xl border bg-muted/30 p-3 text-sm">
              <div className="mb-1 text-xs font-medium text-muted-foreground">
                {quote ? '已选中的原文' : '整条回复'}
              </div>
              <div className="line-clamp-5 whitespace-pre-wrap">{quote || messageText}</div>
            </div>
            <div className="space-y-2">
              <Textarea
                value={note}
                onChange={(event) => setNote(event.target.value)}
                maxLength={4000}
                rows={6}
                placeholder="哪里不准确、不实用，或者你希望它怎么回答？"
              />
              <div className="flex items-center justify-between">
                <span className="text-xs text-muted-foreground">一条回复可以提交多条批注</span>
                <Button onClick={submit} disabled={createMutation.isPending}>
                  保存批注
                </Button>
              </div>
            </div>

            <div className="space-y-2 border-t pt-4">
              <div className="text-sm font-medium">我对这条回复的批注</div>
              {notesQuery.isLoading && (
                <div className="text-sm text-muted-foreground">正在读取…</div>
              )}
              {!notesQuery.isLoading && (notesQuery.data?.length ?? 0) === 0 && (
                <div className="text-sm text-muted-foreground">还没有批注</div>
              )}
              {notesQuery.data?.map((item) => (
                <div key={item.ID} className="rounded-xl border p-3">
                  {item.quote && (
                    <div className="mb-2 border-l-2 pl-2 text-xs text-muted-foreground">
                      {item.quote}
                    </div>
                  )}
                  {editingID === item.ID ? (
                    <div className="space-y-2">
                      <Textarea
                        value={editingNote}
                        onChange={(event) => setEditingNote(event.target.value)}
                        maxLength={4000}
                        rows={4}
                        aria-label="编辑批注"
                      />
                      <div className="flex justify-end gap-2">
                        <Button
                          type="button"
                          variant="ghost"
                          size="sm"
                          onClick={() => {
                            setEditingID(null)
                            setEditingNote('')
                          }}
                        >
                          取消
                        </Button>
                        <Button
                          type="button"
                          size="sm"
                          disabled={!editingNote.trim() || updateMutation.isPending}
                          onClick={() =>
                            updateMutation.mutate(
                              { ID: item.ID, quote: item.quote, note: editingNote.trim() },
                              {
                                onSuccess: () => {
                                  setEditingID(null)
                                  setEditingNote('')
                                },
                              }
                            )
                          }
                        >
                          保存修改
                        </Button>
                      </div>
                    </div>
                  ) : (
                    <div className="whitespace-pre-wrap text-sm">{item.note}</div>
                  )}
                  <div className="mt-2 flex justify-end gap-1">
                    {editingID !== item.ID && (
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        className="text-muted-foreground"
                        onClick={() => {
                          setEditingID(item.ID)
                          setEditingNote(item.note)
                        }}
                      >
                        <Pencil className="mr-1 h-3.5 w-3.5" />
                        编辑
                      </Button>
                    )}
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      className="text-muted-foreground"
                      onClick={async () => {
                        const accepted = await confirm({
                          title: '删除批注',
                          description: '确认删除这条批注吗？删除后不可恢复。',
                          confirmText: '删除',
                          variant: 'destructive',
                        })
                        if (accepted) deleteMutation.mutate(item.ID)
                      }}
                    >
                      <Trash2 className="mr-1 h-3.5 w-3.5" />
                      删除
                    </Button>
                  </div>
                </div>
              ))}
            </div>
          </div>
        </SheetContent>
      </Sheet>
      <ConfirmDialog />
    </>
  )
}
