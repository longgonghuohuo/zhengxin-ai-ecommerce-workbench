/**
 * 创建 Agent 快速弹窗
 * 第一步：只需填写名称、头像
 * 创建成功后自动跳转到编辑页面
 */
import { useState, useEffect } from 'react'
import { useNavigate } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Loader2 } from 'lucide-react'
import { AvatarPicker, DEFAULT_AVATAR, type AvatarData } from './avatar-picker'
import { createAgent } from '../api/agent'
import { uploadAgentAvatar } from '../api/upload'
import { getDefaults } from '@/plugins/model-manager/api'

interface CreateAgentDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function CreateAgentDialog({ open, onOpenChange }: CreateAgentDialogProps) {
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  // 表单状态
  const [name, setName] = useState('')
  const [avatar, setAvatar] = useState<AvatarData>(DEFAULT_AVATAR)

  // 获取默认 LLM 配置
  const { data: defaults } = useQuery({
    queryKey: ['model-defaults'],
    queryFn: getDefaults,
    enabled: open,
  })

  // 创建 Agent
  const createMutation = useMutation({
    mutationFn: createAgent,
    onSuccess: async (data) => {
      toast.success('创建成功')
      await queryClient.invalidateQueries({ queryKey: ['agents'] })
      await queryClient.refetchQueries({ queryKey: ['agents'], type: 'active' })
      onOpenChange(false)
      const agentUuid = data.uuid || (data as any).UUID
      if (agentUuid) {
        setTimeout(() => {
          navigate(`/agent/edit?id=${agentUuid}`)
        }, 180)
      }
    },
    onError: (error: any) => {
      toast.error(error?.message || '创建失败')
    },
  })

  // 重置表单
  useEffect(() => {
    if (open) {
      setName('')
      setAvatar(DEFAULT_AVATAR)
    }
  }, [open])

  // 处理头像上传
  const handleAvatarUpload = async (file: File): Promise<string> => {
    const url = await uploadAgentAvatar(file)
    return url
  }

  // 处理提交
  const handleSubmit = () => {
    if (!name.trim()) {
      toast.error('请输入 Agent 名称')
      return
    }

    // 获取默认 LLM ID
    const defaultLLMId = defaults?.llm?.modelId
    if (!defaultLLMId) {
      toast.error('请先配置默认 LLM 模型')
      return
    }

    // 生成头像值
    let avatarValue = avatar.value
    if (avatar.type === 'emoji' || avatar.type === 'default') {
      // 对于 emoji，直接存储 emoji 字符
      avatarValue = avatar.value
    }

    createMutation.mutate({
      name: name.trim(),
      avatar: avatarValue,
      llmID: defaultLLMId,
      status: 1, // 默认启用
    })
  }

  const canSubmit = Boolean(name.trim()) && Boolean(defaults?.llm?.modelId) && !createMutation.isPending

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-sm">
        <DialogHeader>
          <DialogTitle className="text-lg font-semibold tracking-tight">创建 Agent</DialogTitle>
        </DialogHeader>

        {/* 头像(点击弹选择器) + 名称，一行完成；其余配置进工作台再补 */}
        <div className="flex items-center gap-3">
          <AvatarPicker
            value={avatar}
            onChange={setAvatar}
            onUpload={handleAvatarUpload}
            size="md"
          />
          <Input
            id="name"
            placeholder="名称"
            value={name}
            onChange={(e) => setName(e.target.value)}
            maxLength={50}
            autoFocus
            className="flex-1"
            onKeyDown={(e) => {
              if (e.key === 'Enter' && canSubmit) handleSubmit()
            }}
          />
        </div>

        <div className="flex justify-end gap-2">
          <Button
            type="button"
            variant="ghost"
            onClick={() => onOpenChange(false)}
            disabled={createMutation.isPending}
          >
            取消
          </Button>
          <Button type="button" onClick={handleSubmit} disabled={!canSubmit}>
            {createMutation.isPending && <Loader2 className="mr-2 size-4 animate-spin" />}
            创建
          </Button>
        </div>
      </DialogContent>
    </Dialog>
  )
}
