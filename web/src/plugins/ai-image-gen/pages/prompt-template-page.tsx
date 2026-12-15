import { useState } from 'react'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Label } from '@/components/ui/label'
import { Badge } from '@/components/ui/badge'
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Plus, Pencil, Trash2, Loader2, Search, Copy } from 'lucide-react'
import {
  usePromptTemplates,
  useCreatePromptTemplate,
  useUpdatePromptTemplate,
  useDeletePromptTemplate,
} from '../hooks/use-prompt-template'
import type { PromptTemplate, CreatePromptTemplateRequest, UpdatePromptTemplateRequest } from '../types'
import { toast } from 'sonner'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'

export const PromptTemplatePage = () => {
  const [searchKeyword, setSearchKeyword] = useState('')
  const [dialogOpen, setDialogOpen] = useState(false)
  const [editingTemplate, setEditingTemplate] = useState<PromptTemplate | null>(null)
  const [formData, setFormData] = useState<CreatePromptTemplateRequest>({
    title: '',
    description: '',
    content: '',
    category: '',
    sort: 0,
  })

  const { data: templates = [], isLoading } = usePromptTemplates()
  const createMutation = useCreatePromptTemplate()
  const updateMutation = useUpdatePromptTemplate()
  const deleteMutation = useDeletePromptTemplate()
  const { confirm, ConfirmDialog } = useConfirmDialog()

  const filteredTemplates = templates.filter(
    (t: PromptTemplate) =>
      t.title.includes(searchKeyword) ||
      t.description?.includes(searchKeyword) ||
      t.content.includes(searchKeyword)
  )

  const handleOpenDialog = (template?: PromptTemplate) => {
    if (template) {
      setEditingTemplate(template)
      setFormData({
        title: template.title,
        description: template.description || '',
        content: template.content,
        category: template.category || '',
        sort: template.sort || 0,
      })
    } else {
      setEditingTemplate(null)
      setFormData({ title: '', description: '', content: '', category: '', sort: 0 })
    }
    setDialogOpen(true)
  }

  const handleSubmit = async () => {
    if (!formData.title.trim() || !formData.content.trim()) {
      toast.error('标题和内容不能为空')
      return
    }

    try {
      if (editingTemplate) {
        const updateData: UpdatePromptTemplateRequest = {
          id: editingTemplate.ID,
          ...formData,
        }
        await updateMutation.mutateAsync(updateData)
        toast.success('更新成功')
      } else {
        await createMutation.mutateAsync(formData)
        toast.success('创建成功')
      }
      setDialogOpen(false)
    } catch (error) {
      console.warn('[ai-image-gen] 保存提示词模板失败:', error)
      toast.error(editingTemplate ? '更新失败' : '创建失败')
    }
  }

  // 系统预设不可就地编辑，点复制即以「副本」形式预填新增弹窗，保存后归属当前用户
  const handleDuplicate = (template: PromptTemplate) => {
    setEditingTemplate(null)
    setFormData({
      title: `${template.title} 副本`,
      description: template.description || '',
      content: template.content,
      category: template.category || '',
      sort: template.sort || 0,
    })
    setDialogOpen(true)
  }

  const handleDelete = async (id: number) => {
    const ok = await confirm({
      title: '删除提示词模板',
      description: '删除后将无法恢复，是否继续？',
      confirmText: '删除',
      variant: 'destructive',
    })
    if (!ok) return
    try {
      await deleteMutation.mutateAsync(id)
      toast.success('删除成功')
    } catch (error) {
      console.warn('[ai-image-gen] 删除提示词模板失败:', error)
      toast.error('删除失败')
    }
  }

  return (
    <div className="w-full space-y-6">
      <Card>
        <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-4">
          <CardTitle>提示词库</CardTitle>
          <Button onClick={() => handleOpenDialog()}>
            <Plus className="h-4 w-4 mr-2" />
            新增
          </Button>
        </CardHeader>
        <CardContent>
          <div className="flex items-center gap-4 mb-4">
            <div className="relative flex-1 max-w-sm">
              <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
              <Input
                placeholder="搜索提示词..."
                value={searchKeyword}
                onChange={(e) => setSearchKeyword(e.target.value)}
                className="pl-9"
              />
            </div>
          </div>

          {isLoading ? (
            <div className="flex items-center justify-center py-8">
              <Loader2 className="h-6 w-6 animate-spin" />
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead className="w-[200px]">标题</TableHead>
                  <TableHead className="w-[120px]">分类</TableHead>
                  <TableHead>简介</TableHead>
                  <TableHead className="w-[80px]">排序</TableHead>
                  <TableHead className="w-[120px]">操作</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {filteredTemplates.length === 0 ? (
                  <TableRow>
                    <TableCell colSpan={5} className="text-center text-muted-foreground py-8">
                      暂无数据
                    </TableCell>
                  </TableRow>
                ) : (
                  filteredTemplates.map((template: PromptTemplate) => {
                    // 系统预设(后端 created_by 为 NULL)全员可读可套用，但不能就地改删，只能另存为自己的副本
                    const isSystem = template.createdBy == null
                    return (
                      <TableRow key={template.ID}>
                        <TableCell className="font-medium">
                          <div className="flex items-center gap-2">
                            <span>{template.title}</span>
                            {isSystem && <Badge variant="outline">系统预设</Badge>}
                          </div>
                        </TableCell>
                        <TableCell>
                          {template.category && (
                            <Badge variant="secondary">{template.category}</Badge>
                          )}
                        </TableCell>
                        <TableCell className="text-muted-foreground truncate max-w-[300px]">
                          {template.description || '-'}
                        </TableCell>
                        <TableCell>{template.sort}</TableCell>
                        <TableCell>
                          <div className="flex items-center gap-2">
                            {isSystem ? (
                              <Button
                                variant="ghost"
                                size="icon"
                                title="复制一份到我的提示词"
                                onClick={() => handleDuplicate(template)}
                              >
                                <Copy className="h-4 w-4" />
                              </Button>
                            ) : (
                              <>
                                <Button
                                  variant="ghost"
                                  size="icon"
                                  onClick={() => handleOpenDialog(template)}
                                >
                                  <Pencil className="h-4 w-4" />
                                </Button>
                                <Button
                                  variant="ghost"
                                  size="icon"
                                  onClick={() => handleDelete(template.ID)}
                                >
                                  <Trash2 className="h-4 w-4 text-destructive" />
                                </Button>
                              </>
                            )}
                          </div>
                        </TableCell>
                      </TableRow>
                    )
                  })
                )}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
        <DialogContent className="max-w-2xl">
          <DialogHeader>
            <DialogTitle>{editingTemplate ? '编辑提示词' : '新增提示词'}</DialogTitle>
          </DialogHeader>
          <div className="space-y-4 py-4">
            <div className="grid grid-cols-2 gap-4">
              <div className="space-y-2">
                <Label>标题 *</Label>
                <Input
                  value={formData.title}
                  onChange={(e) => setFormData({ ...formData, title: e.target.value })}
                  placeholder="输入标题"
                />
              </div>
              <div className="space-y-2">
                <Label>分类</Label>
                <Input
                  value={formData.category}
                  onChange={(e) => setFormData({ ...formData, category: e.target.value })}
                  placeholder="输入分类"
                />
              </div>
            </div>
            <div className="space-y-2">
              <Label>简介</Label>
              <Input
                value={formData.description}
                onChange={(e) => setFormData({ ...formData, description: e.target.value })}
                placeholder="输入简介"
              />
            </div>
            <div className="space-y-2">
              <Label>提示词内容 *</Label>
              <Textarea
                value={formData.content}
                onChange={(e) => setFormData({ ...formData, content: e.target.value })}
                placeholder="输入提示词内容"
                rows={6}
              />
            </div>
            <div className="space-y-2">
              <Label>排序</Label>
              <Input
                type="number"
                value={formData.sort}
                onChange={(e) => setFormData({ ...formData, sort: parseInt(e.target.value) || 0 })}
                placeholder="数字越大越靠前"
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setDialogOpen(false)}>
              取消
            </Button>
            <Button
              onClick={handleSubmit}
              disabled={createMutation.isPending || updateMutation.isPending}
            >
              {(createMutation.isPending || updateMutation.isPending) && (
                <Loader2 className="h-4 w-4 mr-2 animate-spin" />
              )}
              {editingTemplate ? '保存' : '创建'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
      <ConfirmDialog />
    </div>
  )
}
