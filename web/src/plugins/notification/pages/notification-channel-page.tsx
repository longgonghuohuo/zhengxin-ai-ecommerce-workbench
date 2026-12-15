import { useState } from 'react'
import { Plus } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { PageHeader } from '@/components/ui/page-header'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'
import { ChannelTable, ChannelFormSheet } from '../components'
import type { SubmitValues } from '../components/channel-form-sheet'
import {
  useChannels,
  useCreateChannel,
  useUpdateChannel,
  useDeleteChannel,
  useToggleChannel,
  useTestSend,
} from '../hooks'
import type { NotificationChannel } from '../types'

export const NotificationChannelPage = () => {
  const { confirm, ConfirmDialog } = useConfirmDialog()

  const { data: channels = [], isLoading } = useChannels()

  const createMutation = useCreateChannel()
  const updateMutation = useUpdateChannel()
  const deleteMutation = useDeleteChannel()
  const toggleMutation = useToggleChannel()
  const testMutation = useTestSend()

  const [sheetOpen, setSheetOpen] = useState(false)
  const [editing, setEditing] = useState<NotificationChannel | undefined>()

  const handleCreate = () => {
    setEditing(undefined)
    setSheetOpen(true)
  }

  const handleEdit = (channel: NotificationChannel) => {
    setEditing(channel)
    setSheetOpen(true)
  }

  const handleSubmit = async (values: SubmitValues) => {
    if (editing) {
      await updateMutation.mutateAsync({ ...values, id: editing.ID })
    } else {
      await createMutation.mutateAsync(values)
    }
  }

  const handleDelete = async (channel: NotificationChannel) => {
    const ok = await confirm({
      title: '确认删除渠道',
      description: `删除「${channel.name}」后将不再接收通知，确定继续？`,
      variant: 'destructive',
    })
    if (ok) deleteMutation.mutate({ id: channel.ID })
  }

  const handleToggle = (channel: NotificationChannel, enabled: boolean) => {
    toggleMutation.mutate({ id: channel.ID, enabled })
  }

  const handleTest = (channel: NotificationChannel) => {
    testMutation.mutate({ id: channel.ID })
  }

  return (
    <div className="space-y-4">
      <PageHeader title="渠道管理" description="管理飞书 / 企微 / 邮箱通知渠道">
        <Button onClick={handleCreate}>
          <Plus className="mr-2 h-4 w-4" />
          新建渠道
        </Button>
      </PageHeader>

      <Card>
        <CardContent className="pt-6">
          <ChannelTable
            data={channels}
            loading={isLoading}
            togglingId={toggleMutation.isPending ? toggleMutation.variables?.id : null}
            testingId={testMutation.isPending ? testMutation.variables?.id : null}
            onEdit={handleEdit}
            onDelete={handleDelete}
            onToggle={handleToggle}
            onTest={handleTest}
          />
        </CardContent>
      </Card>

      <ChannelFormSheet
        open={sheetOpen}
        onOpenChange={setSheetOpen}
        initialData={editing}
        submitting={createMutation.isPending || updateMutation.isPending}
        onSubmit={handleSubmit}
      />
      <ConfirmDialog />
    </div>
  )
}

export default NotificationChannelPage
