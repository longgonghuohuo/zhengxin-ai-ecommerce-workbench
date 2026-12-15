import { ArrowLeft, FileText, Image as ImageIcon, LoaderCircle, LockKeyhole } from 'lucide-react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { PageHeader } from '@/components/ui/page-header'
import { Skeleton } from '@/components/ui/skeleton'
import { useAuthStore } from '@/store/auth.store'
import { useImportShare, useSharePreview } from '../hooks'
import type { ChatMessagePart } from '@/plugins/agent/types/chat'

function safeResourceURL(value?: string): string | null {
  if (!value) return null
  try {
    const url = new URL(value, window.location.origin)
    return url.protocol === 'http:' || url.protocol === 'https:' ? url.toString() : null
  } catch (error) {
    console.warn('[operations-analysis] 分享内容包含无效附件地址', error)
    return null
  }
}

function MessageContent({ content }: { content: string | ChatMessagePart[] }) {
  if (typeof content === 'string')
    return <p className="whitespace-pre-wrap break-words">{content}</p>
  return (
    <div className="space-y-2">
      {content.map((part, index) => {
        if (part.type === 'text')
          return (
            <p key={index} className="whitespace-pre-wrap break-words">
              {part.text}
            </p>
          )
        const url = safeResourceURL(
          part.url ??
            part.image_url?.URL ??
            part.audio_url?.URL ??
            part.video_url?.URL ??
            part.file_url?.URL
        )
        if (!url) return null
        if (part.type === 'image_url')
          return (
            <a key={index} href={url} target="_blank" rel="noreferrer" className="block">
              <img
                src={url}
                alt={part.name || '对话图片'}
                className="max-h-80 rounded-lg border object-contain"
              />
            </a>
          )
        return (
          <a
            key={index}
            href={url}
            target="_blank"
            rel="noreferrer"
            className="inline-flex items-center gap-2 rounded-md border px-3 py-2 text-sm hover:bg-muted"
          >
            <FileText className="size-4" /> {part.name || '查看附件'}
          </a>
        )
      })}
    </div>
  )
}

export function OperationsAnalysisSharePage() {
  const user = useAuthStore((state) => state.user)
  const scope = { userID: user?.ID ?? 0, orgID: user?.org_id ?? 0, tenantID: user?.tenant_id ?? 0 }
  const [searchParams] = useSearchParams()
  const navigate = useNavigate()
  const token = searchParams.get('token')?.trim() ?? ''
  const preview = useSharePreview(scope, token)
  const importMutation = useImportShare(scope)

  function inherit() {
    if (!token) return
    importMutation.mutate(token, {
      onSuccess: (result) => {
        const next = new URLSearchParams({ projectID: String(result.projectID) })
        if (result.memberKey) next.set('memberKey', result.memberKey)
        if (result.sessionID) next.set('sessionID', result.sessionID)
        navigate(`/operations-analysis?${next.toString()}`)
      },
    })
  }

  if (!token)
    return (
      <div className="w-full rounded-xl border p-8" role="alert">
        <h1 className="text-xl font-semibold">分享链接不完整</h1>
        <p className="mt-2 text-sm text-muted-foreground">请重新复制分享者发来的完整链接。</p>
      </div>
    )

  if (preview.isPending)
    return (
      <div className="w-full space-y-4" aria-label="正在加载分享内容" role="status">
        <Skeleton className="h-24 w-full" />
        <Skeleton className="h-64 w-full" />
      </div>
    )

  if (preview.isError || !preview.data)
    return (
      <div className="w-full rounded-xl border p-8" role="alert">
        <LockKeyhole className="size-8 text-muted-foreground" />
        <h1 className="mt-4 text-xl font-semibold">这份分享无法查看</h1>
        <p className="mt-2 text-sm text-muted-foreground">
          链接可能已过期、被撤销，或者当前账号无权访问。
        </p>
        <Button className="mt-5" variant="outline" onClick={() => navigate('/operations-analysis')}>
          返回运营分析
        </Button>
      </div>
    )

  const data = preview.data
  const configOnly = data.scope === 'project' && data.includeConversations === false
  return (
    <div className="w-full space-y-5">
      <Button
        variant="ghost"
        size="sm"
        className="-ml-2"
        onClick={() => navigate('/operations-analysis')}
      >
        <ArrowLeft className="size-4" /> 返回运营分析
      </Button>
      <PageHeader
        title={data.project.name}
        description={data.project.description || '来自女娲运营分析小组的分享快照'}
      >
        <Button onClick={inherit} disabled={importMutation.isPending}>
          {importMutation.isPending && <LoaderCircle className="size-4 animate-spin" />}
          {importMutation.isPending ? '正在继承…' : '继承到我的女娲项目'}
        </Button>
      </PageHeader>

      <div className="flex flex-wrap gap-2 text-sm">
        <Badge variant="secondary">
          {configOnly ? '仅小组配置' : data.scope === 'project' ? '整项目快照' : '单对话快照'}
        </Badge>
        <Badge variant="outline">{data.project.memberCount} 位成员</Badge>
        <Badge variant="outline">{data.project.conversationCount} 段对话</Badge>
        <span className="self-center text-xs text-muted-foreground">
          有效期至 {new Date(data.expiresAt).toLocaleString('zh-CN')}
        </span>
      </div>

      {data.conversations.length === 0 ? (
        <div className="rounded-xl border p-10 text-center text-sm text-muted-foreground">
          {configOnly
            ? '这份分享仅包含小组配置，不含聊天记录。继承后可在新项目中开始对话。'
            : '这份快照中暂无对话内容。'}
          {configOnly && (
            <ul className="mt-4 space-y-2 text-left">
              {data.members.map((member) => (
                <li key={member.memberKey}>
                  <span className="font-medium text-foreground">{member.name}</span>
                  {member.description && <span> · {member.description}</span>}
                </li>
              ))}
            </ul>
          )}
        </div>
      ) : (
        <div className="space-y-5">
          {data.conversations.map((conversation, conversationIndex) => (
            <article
              key={`${conversation.memberKey}:${conversationIndex}`}
              className="rounded-xl border bg-card"
            >
              <header className="flex flex-wrap items-center justify-between gap-2 border-b px-5 py-4">
                <div>
                  <h2 className="font-semibold">{conversation.title || '未命名对话'}</h2>
                  <p className="mt-1 text-xs text-muted-foreground">{conversation.memberKey}</p>
                </div>
                <ImageIcon className="size-4 text-muted-foreground" />
              </header>
              <div className="space-y-4 p-5">
                {conversation.messages.map((message, messageIndex) => (
                  <div
                    key={messageIndex}
                    className={`max-w-4xl rounded-xl px-4 py-3 text-sm leading-7 ${
                      message.role === 'user'
                        ? 'ml-auto bg-primary text-primary-foreground'
                        : 'bg-muted/60'
                    }`}
                  >
                    <p className="mb-1 text-xs opacity-70">
                      {message.role === 'user' ? '用户' : message.agentName || '分析员'}
                    </p>
                    <MessageContent content={message.content} />
                  </div>
                ))}
              </div>
            </article>
          ))}
        </div>
      )}
    </div>
  )
}

export default OperationsAnalysisSharePage
