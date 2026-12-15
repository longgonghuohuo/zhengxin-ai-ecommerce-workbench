/**
 * 卡片标签选择器
 * 用于在 Agent 卡片上选择/管理标签
 */
import { useState, useEffect } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover'
import { Input } from '@/components/ui/input'
import { Checkbox } from '@/components/ui/checkbox'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Tag, Search, Settings, Plus, Loader2 } from 'lucide-react'
import { toast } from 'sonner'
import { getAllAgentTags, createAgentTag } from '../api/agent-tag'
import { updateAgent } from '../api/agent'
import type { AgentTag } from '../types'
import type { AgentResponse as Agent } from '../api'

interface CardTagSelectorProps {
  agent: Agent
  onOpenManageDialog: () => void
  children: React.ReactNode
}

export function CardTagSelector({
  agent,
  onOpenManageDialog,
  children,
}: CardTagSelectorProps) {
  const queryClient = useQueryClient()
  const [open, setOpen] = useState(false)
  const [searchQuery, setSearchQuery] = useState('')
  const [selectedTagIds, setSelectedTagIds] = useState<number[]>([])

  // 获取所有标签
  const { data: allTags = [], isLoading: isLoadingTags } = useQuery({
    queryKey: ['agentTags', 'all'],
    queryFn: getAllAgentTags,
    enabled: open,
  })

  // 初始化选中的标签
  useEffect(() => {
    if (open && agent.tags) {
      setSelectedTagIds(agent.tags.map((tag) => tag.ID))
    }
  }, [open, agent.tags])

  // 创建标签
  const createTagMutation = useMutation({
    mutationFn: createAgentTag,
    onSuccess: (newTag) => {
      toast.success('标签创建成功')
      setSearchQuery('')
      // 自动选中新标签
      setSelectedTagIds((prev) => [...prev, newTag.ID])
      queryClient.invalidateQueries({ queryKey: ['agentTags'] })
    },
    onError: (error: any) => {
      toast.error(error?.message || '创建失败')
    },
  })

  // 更新 Agent 标签
  const updateTagsMutation = useMutation({
    mutationFn: (tagIds: number[]) =>
      updateAgent({
        uuid: agent.uuid!,
        tagIDs: tagIds,
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['agents'] })
    },
    onError: (error: any) => {
      toast.error(error?.message || '更新失败')
    },
  })

  // 处理标签选择变化
  const handleTagChange = (tagId: number, checked: boolean) => {
    const newSelectedIds = checked
      ? [...selectedTagIds, tagId]
      : selectedTagIds.filter((id) => id !== tagId)

    setSelectedTagIds(newSelectedIds)
    // 立即更新
    updateTagsMutation.mutate(newSelectedIds)
  }

  // 创建新标签
  const handleCreateTag = () => {
    if (!searchQuery.trim()) return
    createTagMutation.mutate({ name: searchQuery.trim() })
  }

  // 筛选标签
  const filteredTags = allTags.filter((tag) =>
    tag.name.toLowerCase().includes(searchQuery.toLowerCase())
  )

  // 检查是否可以创建新标签（搜索词不为空且没有完全匹配的标签）
  const canCreateNew =
    searchQuery.trim() &&
    !allTags.some(
      (tag) => tag.name.toLowerCase() === searchQuery.toLowerCase()
    )

  // 处理管理标签点击
  const handleManageClick = () => {
    setOpen(false)
    onOpenManageDialog()
  }

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild onClick={(e) => e.stopPropagation()}>
        {children}
      </PopoverTrigger>
      <PopoverContent
        className="w-64 p-0"
        align="start"
        onClick={(e) => e.stopPropagation()}
      >
        {/* 搜索/创建输入框 */}
        <div className="p-2 border-b">
          <div className="relative">
            <Search className="absolute left-2.5 top-1/2 -translate-y-1/2 h-3.5 w-3.5 text-muted-foreground" />
            <Input
              placeholder="搜索或者创建"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              className="h-8 pl-8 text-sm"
              onKeyDown={(e) => {
                if (e.key === 'Enter' && canCreateNew) {
                  e.preventDefault()
                  handleCreateTag()
                }
              }}
            />
          </div>
        </div>

        {/* 标签列表 */}
        <ScrollArea className="max-h-[200px]">
          <div className="p-2 space-y-1">
            {isLoadingTags ? (
              <div className="flex items-center justify-center py-4">
                <Loader2 className="h-5 w-5 animate-spin text-muted-foreground" />
              </div>
            ) : filteredTags.length === 0 && !canCreateNew ? (
              <p className="text-sm text-muted-foreground text-center py-4">
                {searchQuery ? '没有匹配的标签' : '暂无标签'}
              </p>
            ) : (
              <>
                {/* 创建新标签选项 */}
                {canCreateNew && (
                  <button
                    className="flex items-center gap-2 w-full px-2 py-1.5 rounded-md hover:bg-muted text-sm text-left"
                    onClick={handleCreateTag}
                    disabled={createTagMutation.isPending}
                  >
                    {createTagMutation.isPending ? (
                      <Loader2 className="h-4 w-4 animate-spin" />
                    ) : (
                      <Plus className="h-4 w-4 text-primary" />
                    )}
                    <span>
                      创建 "<span className="font-medium">{searchQuery}</span>"
                    </span>
                  </button>
                )}

                {/* 现有标签 */}
                {filteredTags.map((tag) => (
                  <label
                    key={tag.ID}
                    className="flex items-center gap-2 px-2 py-1.5 rounded-md hover:bg-muted cursor-pointer"
                  >
                    <Checkbox
                      checked={selectedTagIds.includes(tag.ID)}
                      onCheckedChange={(checked) =>
                        handleTagChange(tag.ID, checked as boolean)
                      }
                      disabled={updateTagsMutation.isPending}
                    />
                    <span className="text-sm truncate flex-1">{tag.name}</span>
                  </label>
                ))}
              </>
            )}
          </div>
        </ScrollArea>

        {/* 管理标签按钮 */}
        <div className="border-t p-2">
          <button
            className="flex items-center gap-2 w-full px-2 py-1.5 rounded-md hover:bg-muted text-sm text-muted-foreground"
            onClick={handleManageClick}
          >
            <Tag className="h-4 w-4" />
            管理标签
          </button>
        </div>
      </PopoverContent>
    </Popover>
  )
}
