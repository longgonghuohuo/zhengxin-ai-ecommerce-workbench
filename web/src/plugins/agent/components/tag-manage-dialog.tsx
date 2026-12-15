/**
 * 标签管理对话框
 * 用于创建、编辑、删除标签
 */
import { useState, useEffect } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import { Tag, Pencil, Trash2, Plus, Loader2, Check, X } from 'lucide-react'
import { toast } from 'sonner'
import {
  getAllAgentTags,
  createAgentTag,
  updateAgentTag,
  deleteAgentTag,
} from '../api/agent-tag'
import type { AgentTag } from '../types'

interface TagManageDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function TagManageDialog({ open, onOpenChange }: TagManageDialogProps) {
  const queryClient = useQueryClient()
  const [newTagName, setNewTagName] = useState('')
  const [editingTagId, setEditingTagId] = useState<number | null>(null)
  const [editingTagName, setEditingTagName] = useState('')

  // 获取所有标签
  const { data: tags = [], isLoading } = useQuery({
    queryKey: ['agentTags', 'all'],
    queryFn: getAllAgentTags,
    enabled: open,
  })

  // 创建标签
  const createMutation = useMutation({
    mutationFn: createAgentTag,
    onSuccess: () => {
      toast.success('标签创建成功')
      setNewTagName('')
      queryClient.invalidateQueries({ queryKey: ['agentTags'] })
    },
    onError: (error: any) => {
      toast.error(error?.message || '创建失败')
    },
  })

  // 更新标签
  const updateMutation = useMutation({
    mutationFn: updateAgentTag,
    onSuccess: () => {
      toast.success('标签更新成功')
      setEditingTagId(null)
      setEditingTagName('')
      queryClient.invalidateQueries({ queryKey: ['agentTags'] })
    },
    onError: (error: any) => {
      toast.error(error?.message || '更新失败')
    },
  })

  // 删除标签
  const deleteMutation = useMutation({
    mutationFn: deleteAgentTag,
    onSuccess: () => {
      toast.success('标签删除成功')
      queryClient.invalidateQueries({ queryKey: ['agentTags'] })
      queryClient.invalidateQueries({ queryKey: ['agents'] })
    },
    onError: (error: any) => {
      toast.error(error?.message || '删除失败')
    },
  })

  // 处理创建
  const handleCreate = () => {
    if (!newTagName.trim()) return
    createMutation.mutate({ name: newTagName.trim() })
  }

  // 开始编辑
  const handleStartEdit = (tag: AgentTag) => {
    setEditingTagId(tag.ID)
    setEditingTagName(tag.name)
  }

  // 取消编辑
  const handleCancelEdit = () => {
    setEditingTagId(null)
    setEditingTagName('')
  }

  // 保存编辑
  const handleSaveEdit = () => {
    if (!editingTagName.trim() || editingTagId === null) return
    updateMutation.mutate({
      id: editingTagId,
      name: editingTagName.trim(),
    })
  }

  // 处理删除
  const handleDelete = (id: number) => {
    deleteMutation.mutate(id)
  }

  // 重置状态
  useEffect(() => {
    if (!open) {
      setNewTagName('')
      setEditingTagId(null)
      setEditingTagName('')
    }
  }, [open])

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-[400px]">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <Tag className="h-5 w-5" />
            管理标签
          </DialogTitle>
        </DialogHeader>

        <div className="space-y-4 py-4">
          {/* 创建新标签 */}
          <div className="flex gap-2">
            <Input
              placeholder="创建新标签"
              value={newTagName}
              onChange={(e) => setNewTagName(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === 'Enter') {
                  e.preventDefault()
                  handleCreate()
                }
              }}
              className="flex-1 h-9 border-dashed"
            />
            <Button
              size="sm"
              className="h-9 px-3"
              onClick={handleCreate}
              disabled={!newTagName.trim() || createMutation.isPending}
            >
              {createMutation.isPending ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : (
                <Plus className="h-4 w-4" />
              )}
            </Button>
          </div>

          {/* 标签列表 */}
          <div className="flex flex-wrap gap-2">
            {isLoading ? (
              <div className="flex items-center justify-center w-full py-8">
                <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
              </div>
            ) : tags.length === 0 ? (
              <p className="text-sm text-muted-foreground text-center w-full py-4">
                暂无标签，请在上方创建
              </p>
            ) : (
              tags.map((tag) => (
                <div
                  key={tag.ID}
                  className="inline-flex items-center gap-1 border rounded-md px-2 py-1 text-sm bg-muted/50"
                >
                  {editingTagId === tag.ID ? (
                    <>
                      <Input
                        value={editingTagName}
                        onChange={(e) => setEditingTagName(e.target.value)}
                        className="h-6 w-20 text-xs px-1"
                        autoFocus
                        onKeyDown={(e) => {
                          if (e.key === 'Enter') {
                            e.preventDefault()
                            handleSaveEdit()
                          } else if (e.key === 'Escape') {
                            handleCancelEdit()
                          }
                        }}
                      />
                      <button
                        className="p-0.5 hover:text-primary"
                        onClick={handleSaveEdit}
                        disabled={updateMutation.isPending}
                      >
                        {updateMutation.isPending ? (
                          <Loader2 className="h-3 w-3 animate-spin" />
                        ) : (
                          <Check className="h-3 w-3" />
                        )}
                      </button>
                      <button
                        className="p-0.5 hover:text-muted-foreground"
                        onClick={handleCancelEdit}
                      >
                        <X className="h-3 w-3" />
                      </button>
                    </>
                  ) : (
                    <>
                      <span>{tag.name}</span>
                      <button
                        className="p-0.5 hover:text-primary"
                        onClick={() => handleStartEdit(tag)}
                      >
                        <Pencil className="h-3 w-3" />
                      </button>
                      <button
                        className="p-0.5 hover:text-destructive"
                        onClick={() => handleDelete(tag.ID)}
                        disabled={deleteMutation.isPending}
                      >
                        {deleteMutation.isPending ? (
                          <Loader2 className="h-3 w-3 animate-spin" />
                        ) : (
                          <Trash2 className="h-3 w-3" />
                        )}
                      </button>
                    </>
                  )}
                </div>
              ))
            )}
          </div>
        </div>
      </DialogContent>
    </Dialog>
  )
}
