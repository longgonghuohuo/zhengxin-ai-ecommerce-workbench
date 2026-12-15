import { useRef, useState } from 'react'
import { AlertTriangle, CheckCircle2, Database, RefreshCw, Upload } from 'lucide-react'
import { toast } from 'sonner'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import type { DataMode, SourceHealthItem } from '../types'

interface CustomerDataSourcePanelProps {
  dataMode: DataMode
  dataAsOf?: string
  sourceHealth?: SourceHealthItem[]
}

const formatSourceTime = (value?: string | null) => value
  ? new Intl.DateTimeFormat('zh-CN', { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(value))
  : '尚未确认'

export const CustomerDataSourcePanel = ({ dataMode, dataAsOf, sourceHealth = [] }: CustomerDataSourcePanelProps) => {
  const fileInputRef = useRef<HTMLInputElement>(null)
  const [rosterFile, setRosterFile] = useState('AI陪跑客户记录表.xlsx')
  const [previewSyncAt, setPreviewSyncAt] = useState(dataAsOf || '2026-08-13T10:30:00+08:00')
  const wechat = sourceHealth.find((item) => item.source_type === 'wechat_chat')
  const feishu = sourceHealth.find((item) => item.source_type === 'feishu_meeting')
    ?? sourceHealth.find((item) => item.source_type.includes('feishu'))
  const wechatCaptureScope = wechat?.metadata?.capture_scope
  const wechatAtMeOnly = wechatCaptureScope === 'at_me_only'
    || wechat?.error_code === 'partial_capture'
    || wechat?.message === 'partial_capture'
  const wechatNeedsUpdate = wechat?.status === 'stale'
    || wechat?.error_code === 'source_stale'
    || wechat?.message === 'source_stale'
  const wechatRecordCount = typeof wechat?.record_count === 'number'
    ? wechat.record_count.toLocaleString('zh-CN')
    : null

  const chooseRoster = (file?: File) => {
    if (!file) return
    setRosterFile(file.name)
    toast.success('已在本地预览中替换客户名单', {
      description: '这是界面演示，没有上传服务器或修改真实数据。',
    })
  }

  const simulateSync = () => {
    setPreviewSyncAt(new Date().toISOString())
    toast.success('已完成模拟同步', {
      description: '会议状态已刷新；微信消息仍未真实接入 MCP。',
    })
  }

  return (
    <Card>
      <CardHeader className="pb-3">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div>
            <CardTitle className="flex items-center gap-2 text-base">
              <Database className="h-4 w-4" />
              数据来源与同步
            </CardTitle>
            <p className="mt-1 text-sm text-muted-foreground">
              客户名单决定谁是正式客户；聊天和会议明细由客户数据 MCP 持续更新。
            </p>
          </div>
          <Badge variant="outline">{dataMode === 'fixture' ? '本地模拟数据' : '正式数据'}</Badge>
        </div>
      </CardHeader>
      <CardContent className="space-y-3">
        <div className="grid gap-3 lg:grid-cols-3">
          <div className="rounded-lg border p-3">
            <div className="flex items-center justify-between gap-2">
              <p className="text-sm font-medium">客户名单正本</p>
              <Badge variant="secondary">已读取</Badge>
            </div>
            <p className="mt-2 truncate text-sm">{rosterFile}</p>
            <p className="mt-1 text-xs leading-5 text-muted-foreground">
              使用客户经理、等级、期数、服务日期、微信群名、需求和交付字段；NO 或黑色标记按退费处理。
            </p>
          </div>
          <div className="rounded-lg border p-3">
            <div className="flex items-center justify-between gap-2">
              <p className="text-sm font-medium">飞书会议 / 妙记</p>
              <Badge variant={dataMode === 'fixture' || feishu?.status === 'healthy' ? 'secondary' : 'outline'}>
                {dataMode === 'fixture' || feishu?.status === 'healthy'
                  ? <CheckCircle2 className="mr-1 h-3 w-3" />
                  : <AlertTriangle className="mr-1 h-3 w-3" />}
                {dataMode === 'fixture' ? '模拟已配置' : feishu?.status === 'healthy' ? '同步正常' : '状态需检查'}
              </Badge>
            </div>
            <p className="mt-2 text-sm">自动同步会议时间、原文和摘要</p>
            <p className="mt-1 text-xs text-muted-foreground">
              {dataMode === 'fixture' ? '合成会议仅用于界面验收。' : `数据截止：${formatSourceTime(feishu?.data_as_of)}`}
            </p>
          </div>
          <div className={`rounded-lg border p-3 ${dataMode === 'remote' && (!wechat || wechat.status !== 'healthy' || wechatAtMeOnly) ? 'border-amber-500/60 bg-amber-500/5' : ''}`}>
            <div className="flex items-center justify-between gap-2">
              <p className="text-sm font-medium">微信聊天</p>
              <Badge variant="outline">
                <AlertTriangle className="mr-1 h-3 w-3" />
                {dataMode === 'fixture'
                  ? '模拟数据'
                  : wechatAtMeOnly
                    ? '仅含 @ 机器人消息'
                    : wechatNeedsUpdate
                      ? '来源需更新'
                      : wechat?.status === 'healthy'
                        ? '已连接'
                        : wechat
                          ? '采集范围待核验'
                          : '健康状态缺失'}
              </Badge>
            </div>
            <p className="mt-2 text-sm">
              {dataMode === 'fixture'
                ? '本地页面使用模拟消息验证发言人、时间和内容'
                : `${wechatRecordCount ? `已导入 ${wechatRecordCount} 条记录` : '已有微信导入记录'}，最近入库 ${formatSourceTime(wechat?.data_as_of)}`}
            </p>
            <p className="mt-1 text-xs leading-5 text-muted-foreground">
              {dataMode === 'fixture'
                ? '不代表真实微信群消息。'
                : wechatAtMeOnly
                  ? '当前仅覆盖 @ 机器人消息；普通群聊可能真实存在，但不会出现在客户时间线。'
                  : wechatNeedsUpdate
                    ? '已有记录不会消失，但来源最新入库时间落后；此日期不代表客户此后没有发言。'
                    : '当前日期只代表最近已导入证据，不能证明此后群内没有客户发言。'}
            </p>
          </div>
        </div>

        <div className="flex flex-wrap items-center justify-between gap-3 border-t pt-3">
          <p className="text-xs text-muted-foreground">
            客户看台数据截止：{formatSourceTime(previewSyncAt)}
          </p>
          {dataMode === 'fixture' ? (
            <div className="flex flex-wrap gap-2">
              <input
                ref={fileInputRef}
                type="file"
                accept=".xlsx"
                className="hidden"
                onChange={(event) => chooseRoster(event.target.files?.[0])}
              />
              <Button type="button" variant="outline" onClick={() => fileInputRef.current?.click()}>
                <Upload className="mr-2 h-4 w-4" />
                替换客户名单
              </Button>
              <Button type="button" variant="outline" onClick={simulateSync}>
                <RefreshCw className="mr-2 h-4 w-4" />
                模拟立即同步
              </Button>
            </div>
          ) : (
            <p className="text-xs text-muted-foreground">会议与妙记由 MCP 自动增量更新；进度与异常请查看“数据健康”。</p>
          )}
        </div>
      </CardContent>
    </Card>
  )
}
