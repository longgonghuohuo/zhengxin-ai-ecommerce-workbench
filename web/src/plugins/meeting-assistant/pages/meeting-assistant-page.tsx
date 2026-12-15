import { useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { PanelLeftClose, PanelLeftOpen, Plus } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { PageHeader } from '@/components/ui/page-header'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'
import { cn } from '@/lib/utils'
import { MeetingHistoryList, MeetingInputPanel, MeetingMinutesView } from '../components'

/**
 * 会议助理工作台：左侧会议历史（可折叠）+ 右侧工作区（新建 / 详情两种形态）。
 * 定高布局：整屏不滚，左右分区各自滚动。
 */
export const MeetingAssistantPage = () => {
  // null = 新建形态；选中历史记录 = 详情形态
  const [selectedId, setSelectedId] = useState<number | null>(null)
  const [collapsed, setCollapsed] = useState(false)

  // 「一键录音」入口：?record=1 → 进入新建工作区并自动开始录音。
  // 消费后 replace 掉 query，避免刷新重复自动启动；token 递增驱动一次性触发。
  const [searchParams, setSearchParams] = useSearchParams()
  const [autoRecordToken, setAutoRecordToken] = useState(0)
  useEffect(() => {
    if (searchParams.get('record') !== '1') return
    setSelectedId(null)
    setAutoRecordToken((t) => t + 1)
    const next = new URLSearchParams(searchParams)
    next.delete('record')
    setSearchParams(next, { replace: true })
  }, [searchParams, setSearchParams])

  // 录音占用中（录制/待上传/待重传）切走视图会卸载录音组件导致录音丢失：
  // 由输入面板上报占用状态，用户主动切换前先确认
  const { confirm, ConfirmDialog } = useConfirmDialog()
  const [recorderBusy, setRecorderBusy] = useState(false)

  // 任何主动切换视图都清掉 token：之后手动回到新建工作区不该再次自动开录
  const applySelection = (id: number | null) => {
    setAutoRecordToken(0)
    setSelectedId(id)
  }

  /** 用户主动切换（点历史/新建）：录音占用中且会卸载新建面板时先确认 */
  const selectRecord = async (id: number | null) => {
    const willUnmountPanel = selectedId === null && id !== null
    if (recorderBusy && willUnmountPanel) {
      const ok = await confirm({
        title: '确认离开录音',
        description: '当前录音尚未上传保存，离开后录音内容将丢失，确定继续？',
        variant: 'destructive',
        confirmText: '丢弃录音并离开',
        cancelText: '留在录音',
      })
      if (!ok) return
      setRecorderBusy(false)
    }
    applySelection(id)
  }

  return (
    <div className="flex h-[calc(100dvh-80px)] w-full flex-col gap-4 md:h-[calc(100dvh-112px)]">
      <PageHeader
        title="会议助理"
        description="把会议转写稿、文稿或现场录音提炼成结构化纪要，一键沉淀进知识库"
      />

      <div className="flex min-h-0 flex-1 gap-4">
        {/* 左：历史列表（可折叠窄栏） */}
        <aside
          className={cn(
            'flex shrink-0 flex-col overflow-hidden rounded-lg border bg-card',
            collapsed ? 'w-12' : 'w-64 md:w-72'
          )}
        >
          {collapsed ? (
            <div className="flex flex-col items-center gap-1 py-2">
              <Button
                variant="ghost"
                size="icon"
                aria-label="展开会议历史"
                className="h-8 w-8"
                onClick={() => setCollapsed(false)}
              >
                <PanelLeftOpen className="h-4 w-4" />
              </Button>
              <Button
                variant="ghost"
                size="icon"
                aria-label="新建会议纪要"
                className="h-8 w-8"
                onClick={() => void selectRecord(null)}
              >
                <Plus className="h-4 w-4" />
              </Button>
            </div>
          ) : (
            <>
              <div className="flex items-center justify-between border-b py-1.5 pl-3 pr-1.5">
                <span className="text-sm font-medium">会议历史</span>
                <Button
                  variant="ghost"
                  size="icon"
                  aria-label="收起会议历史"
                  className="h-7 w-7 text-muted-foreground"
                  onClick={() => setCollapsed(true)}
                >
                  <PanelLeftClose className="h-4 w-4" />
                </Button>
              </div>
              <div className="min-h-0 flex-1">
                <MeetingHistoryList
                  selectedId={selectedId}
                  onSelect={(id) => void selectRecord(id)}
                  onCreateNew={() => void selectRecord(null)}
                  onDeleted={(id) => {
                    if (id === selectedId) applySelection(null)
                  }}
                />
              </div>
            </>
          )}
        </aside>

        {/* 右：工作区（key=id，切换记录时编辑态自动重置） */}
        <section className="flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden rounded-lg border bg-card">
          {selectedId != null ? (
            <MeetingMinutesView key={selectedId} id={selectedId} />
          ) : (
            <MeetingInputPanel
              autoRecordToken={autoRecordToken}
              // 成功链路的自动跳转不走确认（录音已上传保存），直接切详情
              onCreated={(record) => applySelection(record.ID)}
              onRecorderBusyChange={setRecorderBusy}
            />
          )}
        </section>
      </div>

      <ConfirmDialog />
    </div>
  )
}

export default MeetingAssistantPage
