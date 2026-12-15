import { FormEvent, useEffect, useMemo, useState } from 'react'
import { Bot, ChevronDown, ChevronUp, Pencil, SendHorizontal } from 'lucide-react'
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
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Textarea } from '@/components/ui/textarea'
import {
  useAskCustomerSession,
  useCreateCustomerSession,
  useCustomerChatHistory,
  useCustomerPromptSettings,
  useCustomerSessionTranscript,
  useUpdateCustomerPromptShortcut,
} from '../hooks'
import type {
  CustomerChatHistoryItem,
  CustomerChatMessage,
  CustomerPromptShortcut,
  CustomerSession,
  DataMode,
  TimelineEvent,
} from '../types'

interface CustomerAIChatSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  customerUid: string
  customerName: string
  event?: TimelineEvent
  dataMode: DataMode
}

const defaultShortcuts: CustomerPromptShortcut[] = [
  { key: 'deliverable', label: '产出物', prompt: '请基于已确认资料，整理该客户已经完成和仍需交付的产出物。' },
  { key: 'next_week', label: '下周计划', prompt: '请基于已确认资料，给出该客户下周最重要的三项行动计划。' },
  { key: 'risk', label: '风险梳理', prompt: '请基于已确认资料，梳理当前风险、证据和建议处理顺序。' },
]

const fixtureHistory: CustomerChatHistoryItem[] = [
  { session_id: 'fixture-history-1', customer_uid: 'cust_fixture_001', scope: 'customer', title: '客户现状和下一步', preview: '请总结客户当前的关注点和下一步行动。', message_count: 4, created_at: '2026-08-13T08:00:00+08:00', updated_at: '2026-08-13T08:18:00+08:00' },
  { session_id: 'fixture-history-2', customer_uid: 'cust_fixture_001', event_id: 'preview_meeting_002', scope: 'meeting', title: '首次上线检查会复盘', preview: '这场会议明确了哪些行动？', message_count: 6, created_at: '2026-08-12T16:00:00+08:00', updated_at: '2026-08-12T16:22:00+08:00' },
  { session_id: 'fixture-history-3', customer_uid: 'cust_fixture_001', scope: 'customer', title: '本周产出物整理', preview: '把本周完成的产出物列出来。', message_count: 2, created_at: '2026-08-10T11:00:00+08:00', updated_at: '2026-08-10T11:05:00+08:00' },
  { session_id: 'fixture-history-4', customer_uid: 'cust_fixture_001', event_id: 'preview_meeting_001', scope: 'meeting', title: '试用复盘会结论', preview: '客户在复盘会上提出了什么风险？', message_count: 4, created_at: '2026-08-09T15:00:00+08:00', updated_at: '2026-08-09T15:18:00+08:00' },
  { session_id: 'fixture-history-5', customer_uid: 'cust_fixture_001', scope: 'customer', title: '风险梳理', preview: '整理当前风险并给建议。', message_count: 4, created_at: '2026-08-08T09:00:00+08:00', updated_at: '2026-08-08T09:14:00+08:00' },
  { session_id: 'fixture-history-6', customer_uid: 'cust_fixture_001', scope: 'customer', title: '下周计划草案', preview: '生成下周计划。', message_count: 2, created_at: '2026-08-07T10:00:00+08:00', updated_at: '2026-08-07T10:06:00+08:00' },
  { session_id: 'fixture-history-7', customer_uid: 'cust_fixture_001', scope: 'customer', title: '微信反馈摘要', preview: '只看客户发言，总结反馈。', message_count: 4, created_at: '2026-08-06T18:00:00+08:00', updated_at: '2026-08-06T18:20:00+08:00' },
  { session_id: 'fixture-history-8', customer_uid: 'cust_fixture_001', scope: 'customer', title: '技能落地情况', preview: '哪些 Skill 已经开始使用？', message_count: 2, created_at: '2026-08-05T12:00:00+08:00', updated_at: '2026-08-05T12:08:00+08:00' },
]

const initialAssistantMessage = (event?: TimelineEvent): CustomerChatMessage => ({
  role: 'assistant',
  created_at: new Date().toISOString(),
  content: event
    ? `你好，我会只引用“${event.title}”这场会议的已确认原文。你可以问我会议结论、行动项或风险。`
    : '你好，我是你的客户助手。你可以问我关于该客户的任何问题，我会基于已有沟通和会议内容回答。',
})

const initialMessages = (event: TimelineEvent | undefined, fixtureMode: boolean): CustomerChatMessage[] => {
  const assistant = initialAssistantMessage(event)
  if (!fixtureMode) return [assistant]
  const question = event ? '请总结这场会议的结论和下一步。' : '请总结客户当前的关注点和下一步行动。'
  return [
    assistant,
    { role: 'user', content: question, created_at: '2026-08-13T09:12:00+08:00' },
    { role: 'assistant', content: fixtureAnswer(event), created_at: '2026-08-13T09:13:00+08:00' },
  ]
}

const fixtureAnswer = (event?: TimelineEvent) => event
  ? '会议结论\n• 已确认商品资料和生成流程\n• 两位运营先进行一周试用\n\n下一步行动\n1. 补齐失败样本\n2. 下一轮复盘重点关注最终采用率'
  : '基于最近的微信沟通和会议，客户的关注点和下一步行动如下：\n\n关注点\n• 商品资料流程的整体结构与优化点\n• 输出质量与校验规则的细节\n• 试用环境的开通和团队使用节奏\n\n下一步行动\n1. 完成流程校验并补齐失败样本\n2. 明天下午同步最新结果\n3. 会后整理初稿并同步客户'

const scopeText = (item: CustomerChatHistoryItem) => item.scope === 'meeting'
  ? `会议｜${item.title.replace(/复盘|结论/g, '')}`
  : '客户全部资料'

const relativeDate = (value: string) => {
  const delta = Date.now() - Date.parse(value)
  const hours = Math.max(1, Math.floor(delta / 3_600_000))
  if (hours < 24) return `${hours} 小时前`
  const days = Math.floor(hours / 24)
  return days === 1 ? '昨天' : value.slice(0, 10).replace(/-/g, '/')
}

export const CustomerAIChatSheet = ({
  open,
  onOpenChange,
  customerUid,
  customerName,
  event,
  dataMode,
}: CustomerAIChatSheetProps) => {
  const fixtureMode = dataMode === 'fixture'
  const [expandedHistory, setExpandedHistory] = useState(false)
  const [prompt, setPrompt] = useState('')
  const [session, setSession] = useState<CustomerSession>()
  const [messages, setMessages] = useState<CustomerChatMessage[]>(initialMessages(event, dataMode === 'fixture'))
  const [selectedSessionId, setSelectedSessionId] = useState<string>()
  const [editingShortcut, setEditingShortcut] = useState<CustomerPromptShortcut>()
  const [shortcutDraft, setShortcutDraft] = useState('')
  const [fixtureShortcuts, setFixtureShortcuts] = useState(defaultShortcuts)
  const createSession = useCreateCustomerSession()
  const askSession = useAskCustomerSession()
  const historyQuery = useCustomerChatHistory(customerUid, open && !fixtureMode)
  const transcriptQuery = useCustomerSessionTranscript(selectedSessionId, open && !fixtureMode)
  const promptQuery = useCustomerPromptSettings(customerUid, open && !fixtureMode)
  const updateShortcut = useUpdateCustomerPromptShortcut(customerUid)
  const pending = createSession.isPending || askSession.isPending
  const history = fixtureMode ? fixtureHistory : (historyQuery.data ?? [])
  const shortcuts = fixtureMode ? fixtureShortcuts : (promptQuery.data?.items ?? defaultShortcuts)

  useEffect(() => {
    if (!open) return
    setExpandedHistory(false)
    setPrompt('')
    setSelectedSessionId(undefined)
    setSession(undefined)
    setMessages(initialMessages(event, fixtureMode))
  }, [customerUid, event, fixtureMode, open])

  useEffect(() => {
    if (!transcriptQuery.data) return
    setSession(transcriptQuery.data.session)
    setMessages(transcriptQuery.data.messages.length ? transcriptQuery.data.messages : initialMessages(event, fixtureMode))
  }, [event, fixtureMode, transcriptQuery.data])

  const visibleHistory = useMemo(
    () => expandedHistory ? history : history.slice(0, 3),
    [expandedHistory, history]
  )

  const handleSubmit = async (submitEvent: FormEvent<HTMLFormElement>) => {
    submitEvent.preventDefault()
    const question = prompt.trim()
    if (!question || pending) return
    const userMessage: CustomerChatMessage = { role: 'user', content: question, created_at: new Date().toISOString() }
    setMessages((current) => [...current, userMessage])
    setPrompt('')

    if (fixtureMode) {
      window.setTimeout(() => {
        setMessages((current) => [...current, { role: 'assistant', content: fixtureAnswer(event), created_at: new Date().toISOString() }])
      }, 180)
      return
    }

    try {
      let activeSession = session
      if (!activeSession) {
        activeSession = await createSession.mutateAsync({ customerUid, eventId: event?.event_id })
        setSession(activeSession)
      }
      const answer = await askSession.mutateAsync({ sessionId: activeSession.session_id, prompt: question })
      const text = [answer.facts, answer.inferences, answer.suggestions].filter(Boolean).join('\n\n')
      setMessages((current) => [...current, { role: 'assistant', content: text, created_at: new Date().toISOString() }])
      void historyQuery.refetch()
    } catch (error) {
      console.warn('[customer-intelligence] 客户隔离问答失败:', error)
      setMessages((current) => current.filter((item) => item !== userMessage))
    }
  }

  const openShortcutEditor = (shortcut: CustomerPromptShortcut) => {
    setEditingShortcut(shortcut)
    setShortcutDraft(shortcut.prompt)
  }

  const saveShortcut = async () => {
    if (!editingShortcut || !shortcutDraft.trim()) return
    if (fixtureMode) {
      setFixtureShortcuts((current) => current.map((item) => item.key === editingShortcut.key ? { ...item, prompt: shortcutDraft.trim() } : item))
      toast.success('提示词已保存，只对这个客户生效')
    } else {
      await updateShortcut.mutateAsync({ customerUid, key: editingShortcut.key, prompt: shortcutDraft.trim() })
    }
    setEditingShortcut(undefined)
  }

  return (
    <>
      <Sheet open={open} onOpenChange={onOpenChange}>
        <SheetContent onOpenAutoFocus={(focusEvent) => focusEvent.preventDefault()} className="w-full gap-0 overflow-hidden border-l border-stone-200 bg-[#fbfaf7] p-0 sm:w-[500px] sm:max-w-[500px]">
          <SheetHeader className="border-b border-stone-200 px-5 py-5 pr-12 text-left">
            <div className="flex items-center gap-3">
              <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-[#fbe9e2] text-[#d95431]">
                <Bot className="h-5 w-5" />
              </span>
              <div className="min-w-0">
                <SheetTitle className="text-[17px] text-stone-900">{event ? '聊这场会议' : '聊这个客户'}</SheetTitle>
                <SheetDescription className="mt-0.5 truncate text-xs text-stone-500">
                  {event ? `只引用当前会议｜${event.title}` : `引用${customerName}的全部已确认资料`}
                </SheetDescription>
              </div>
            </div>
          </SheetHeader>

          <div className="flex min-h-0 flex-1 flex-col">
            <section className="border-b border-stone-200 px-5 py-3">
              <p className="mb-1.5 text-xs font-medium text-stone-700">历史聊天</p>
              <div className="overflow-hidden rounded-lg border border-stone-200 bg-white">
                {visibleHistory.length ? visibleHistory.map((item) => (
                  <button
                    key={item.session_id}
                    type="button"
                    className="grid w-full grid-cols-[minmax(0,1fr)_auto] gap-3 border-b border-stone-100 px-3 py-2 text-left last:border-b-0 hover:bg-stone-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-[#d95431]/25"
                    onClick={() => {
                      if (fixtureMode) {
                        setMessages([
                          { role: 'user', content: item.preview, created_at: item.created_at },
                          { role: 'assistant', content: fixtureAnswer(item.scope === 'meeting' ? event : undefined), created_at: item.updated_at },
                        ])
                      } else {
                        setSelectedSessionId(item.session_id)
                      }
                    }}
                  >
                    <span className="truncate text-[13px] font-medium text-stone-800">{item.title}</span>
                    <span className="text-[11px] text-stone-400">{relativeDate(item.updated_at)}</span>
                    <span className="truncate text-[11px] text-stone-500">{scopeText(item)}</span>
                    <span className="text-right text-[11px] text-stone-400">{item.message_count} 条</span>
                  </button>
                )) : (
                  <p className="px-3 py-4 text-center text-xs text-stone-400">你还没有和这个客户聊过</p>
                )}
                {history.length > 3 ? (
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    className="h-9 w-full rounded-none border-t border-stone-100 text-xs text-stone-600"
                    onClick={() => setExpandedHistory((value) => !value)}
                  >
                    {expandedHistory ? <ChevronUp className="mr-1 h-3.5 w-3.5" /> : <ChevronDown className="mr-1 h-3.5 w-3.5" />}
                    {expandedHistory ? '收起历史' : `展开全部（${history.length}）`}
                  </Button>
                ) : null}
              </div>
              <p className="mt-1.5 text-[11px] text-stone-400">这里只显示你本人和该客户的聊天，其他同事不可见。</p>
            </section>

            <section className="border-b border-stone-200 px-5 py-3">
              <div className="grid grid-cols-3 gap-2">
                {shortcuts.map((shortcut) => (
                  <div key={shortcut.key} className="flex min-w-0 items-center rounded-lg border border-stone-200 bg-white">
                    <button type="button" className="min-w-0 flex-1 truncate px-3 py-2.5 text-sm font-medium text-stone-800 hover:bg-stone-50" onClick={() => setPrompt(shortcut.prompt)}>
                      {shortcut.label}
                    </button>
                    <button type="button" aria-label={`编辑${shortcut.label}提示词`} className="mr-1 rounded-md p-2 text-stone-500 hover:bg-stone-100 hover:text-stone-900" onClick={() => openShortcutEditor(shortcut)}>
                      <Pencil className="h-3.5 w-3.5" />
                    </button>
                  </div>
                ))}
              </div>
              <p className="mt-2 text-[11px] text-stone-400">提示词修改仅对当前客户和你的账号生效。</p>
            </section>

            <div className="min-h-0 flex-1 overflow-y-auto px-5 py-4">
              <div className="space-y-4">
                {messages.map((message, index) => (
                  <div key={`${message.created_at}-${index}`} className={`flex ${message.role === 'user' ? 'justify-end' : 'justify-start'} gap-2`}>
                    {message.role === 'assistant' ? (
                      <span className="mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-[#fbe9e2] text-[#d95431]">
                        <Bot className="h-4 w-4" />
                      </span>
                    ) : null}
                    <div className={message.role === 'user'
                      ? 'max-w-[82%] whitespace-pre-wrap rounded-xl rounded-br-sm border border-[#efcfc3] bg-[#fff6f1] px-3.5 py-2.5 text-sm leading-6 text-stone-800'
                      : 'max-w-[88%] whitespace-pre-wrap rounded-xl rounded-tl-sm border border-stone-200 bg-white px-3.5 py-2.5 text-sm leading-6 text-stone-800'}>
                      {message.content}
                    </div>
                  </div>
                ))}
              </div>
            </div>

            <form onSubmit={handleSubmit} className="border-t border-stone-200 bg-white px-4 py-3">
              <div className="flex items-end gap-2 rounded-xl border border-stone-200 bg-white p-2 shadow-sm focus-within:border-[#d95431]">
                <Textarea
                  value={prompt}
                  onChange={(changeEvent) => setPrompt(changeEvent.target.value)}
                  onKeyDown={(keyboardEvent) => {
                    if (keyboardEvent.key === 'Enter' && !keyboardEvent.shiftKey) {
                      keyboardEvent.preventDefault()
                      keyboardEvent.currentTarget.form?.requestSubmit()
                    }
                  }}
                  placeholder="输入你的问题，Enter 发送"
                  maxLength={2000}
                  className="min-h-10 flex-1 resize-none border-0 bg-transparent px-2 py-2 text-sm shadow-none focus-visible:ring-0"
                />
                <Button type="submit" size="icon" aria-label="发送" disabled={!prompt.trim() || pending} className="h-10 w-10 shrink-0 bg-[#d94f2b] text-white hover:bg-[#c34424]">
                  <SendHorizontal className="h-4.5 w-4.5" />
                </Button>
              </div>
            </form>
          </div>
        </SheetContent>
      </Sheet>

      <Dialog open={Boolean(editingShortcut)} onOpenChange={(nextOpen) => !nextOpen && setEditingShortcut(undefined)}>
        <DialogContent className="sm:max-w-[520px]">
          <DialogHeader>
            <DialogTitle>编辑“{editingShortcut?.label}”提示词</DialogTitle>
            <DialogDescription>这次修改只影响你与“{customerName}”对谈时的这个按钮。</DialogDescription>
          </DialogHeader>
          <Textarea value={shortcutDraft} onChange={(changeEvent) => setShortcutDraft(changeEvent.target.value)} className="min-h-40" maxLength={2000} />
          <DialogFooter>
            <Button variant="outline" onClick={() => setEditingShortcut(undefined)}>取消</Button>
            <Button onClick={() => void saveShortcut()} disabled={!shortcutDraft.trim() || updateShortcut.isPending}>保存提示词</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  )
}

export const CustomerAIPanel = CustomerAIChatSheet
