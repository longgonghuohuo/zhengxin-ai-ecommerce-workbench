import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { PageHeader } from '@/components/ui/page-header'
import { Card, CardContent } from '@/components/ui/card'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { Badge } from '@/components/ui/badge'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { CustomPagination } from '@/components/ui/custom-pagination'
import { Skeleton } from '@/components/ui/skeleton'
import { DateDisplay } from '@/components/ui/date-display'
import { Loader2, Plus, RefreshCw, Search, Trash2 } from 'lucide-react'
import { toast } from 'sonner'
import type { CreateProjectRequest, Project, ProjectVisibilityScope } from '../types'
import { createProject, deleteProject, getProjectList } from '../api'
import { KnowledgeBaseMultiSelect } from '../components/knowledge-base-multi-select'

const VISIBILITY_OPTIONS: { value: ProjectVisibilityScope; label: string }[] = [
  { value: 'organization', label: '组织可见' },
  { value: 'private', label: '仅自己' },
]

interface ProjectFormState {
  name: string
  icon: string
  description: string
  instructions: string
  visibilityScope: ProjectVisibilityScope
  kbIDs: number[]
}

const emptyForm: ProjectFormState = {
  name: '',
  icon: '',
  description: '',
  instructions: '',
  visibilityScope: 'organization',
  kbIDs: [],
}

const getErrorMessage = (error: unknown, fallback: string) =>
  error instanceof Error ? error.message : fallback

export default function ProjectPage() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(30)
  const [keyword, setKeyword] = useState('')
  const [searchName, setSearchName] = useState('')

  const [createOpen, setCreateOpen] = useState(false)
  const [form, setForm] = useState<ProjectFormState>(emptyForm)
  const [deleteTarget, setDeleteTarget] = useState<Project | null>(null)

  const listQuery = useQuery({
    queryKey: ['agentProjectList', page, pageSize, searchName],
    queryFn: () => getProjectList({ page, pageSize, name: searchName || undefined }),
  })

  const createMutation = useMutation({
    mutationFn: (data: CreateProjectRequest) => createProject(data),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['agentProjectList'] })
      toast.success('项目已创建')
      setCreateOpen(false)
      setForm(emptyForm)
    },
    onError: (error: unknown) => {
      toast.error(getErrorMessage(error, '创建项目失败'))
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (uuid: string) => deleteProject(uuid),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['agentProjectList'] })
      toast.success('项目已删除')
      setDeleteTarget(null)
    },
    onError: (error: unknown) => {
      toast.error(getErrorMessage(error, '删除项目失败'))
    },
  })

  const total = listQuery.data?.total || 0
  const listErrorMessage = listQuery.error instanceof Error ? listQuery.error.message : ''

  const handleSearch = () => {
    setPage(1)
    setSearchName(keyword.trim())
  }

  const handleSubmit = () => {
    if (!form.name.trim()) {
      toast.error('请填写项目名称')
      return
    }
    createMutation.mutate({
      name: form.name.trim(),
      icon: form.icon.trim() || undefined,
      description: form.description.trim() || undefined,
      instructions: form.instructions.trim() || undefined,
      visibilityScope: form.visibilityScope,
      kbIDs: form.kbIDs.length ? form.kbIDs : undefined,
    })
  }

  return (
    <div className="flex h-[calc(100dvh-80px)] flex-col gap-6 overflow-hidden md:h-[calc(100dvh-112px)]">
      <PageHeader
        className="shrink-0"
        title="项目"
        description="组织级项目空间：项目指令、关联知识库与项目记忆，可在项目内发起对话"
      >
        <Button
          onClick={() => {
            setForm(emptyForm)
            setCreateOpen(true)
          }}
        >
          <Plus className="mr-2 h-4 w-4" />
          新建项目
        </Button>
      </PageHeader>

      <Card className="flex min-h-0 flex-1 flex-col overflow-hidden py-0">
        <CardContent className="flex min-h-0 flex-1 flex-col gap-4 p-4 sm:p-6">
          {/* 工具栏 */}
          <div className="flex shrink-0 flex-col gap-3 rounded-xl border border-border/60 bg-muted/20 p-3 lg:flex-row lg:items-center lg:justify-between">
            <div className="relative w-full sm:max-w-sm">
              <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
              <Input
                value={keyword}
                onChange={(event) => setKeyword(event.target.value)}
                onKeyDown={(event) => {
                  if (event.key === 'Enter') {
                    handleSearch()
                  }
                }}
                placeholder="搜索项目名称"
                className="bg-background pl-9"
              />
            </div>
            <div className="flex items-center gap-2">
              <span className="mr-1 text-sm text-muted-foreground">共 {total} 条</span>
              <Button variant="outline" onClick={handleSearch}>
                查询
              </Button>
              <Button
                variant="outline"
                onClick={() => {
                  setKeyword('')
                  setSearchName('')
                  setPage(1)
                  void queryClient.invalidateQueries({ queryKey: ['agentProjectList'] })
                }}
              >
                <RefreshCw className="mr-2 h-4 w-4" />
                刷新
              </Button>
            </div>
          </div>

          {/* 表格 */}
          <div className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-xl border border-border/70 bg-background">
            <div className="flex-1 overflow-auto">
              <Table>
                <TableHeader className="sticky top-0 z-10 bg-background [&_th]:bg-background">
                  <TableRow className="bg-muted/20 hover:bg-muted/20">
                    <TableHead className="min-w-[240px] whitespace-nowrap">项目</TableHead>
                    <TableHead className="min-w-[200px] whitespace-nowrap">描述</TableHead>
                    <TableHead className="whitespace-nowrap text-center">关联知识库</TableHead>
                    <TableHead className="whitespace-nowrap">可见范围</TableHead>
                    <TableHead className="whitespace-nowrap">创建时间</TableHead>
                    <TableHead className="whitespace-nowrap text-right">操作</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {listQuery.isLoading &&
                    Array.from({ length: 6 }).map((_, index) => (
                      <TableRow key={`skeleton-${index}`}>
                        <TableCell colSpan={6} className="py-4">
                          <Skeleton className="h-6 w-full" />
                        </TableCell>
                      </TableRow>
                    ))}
                  {(listQuery.data?.list || []).map((item) => (
                    <TableRow
                      key={item.uuid}
                      className="cursor-pointer"
                      onClick={() => navigate(`/agent/project-detail?uuid=${item.uuid}`)}
                    >
                      <TableCell className="min-w-[240px]">
                        <div className="flex items-center gap-2">
                          <span className="text-lg leading-none">{item.icon || '📁'}</span>
                          <span className="font-medium">{item.name}</span>
                        </div>
                      </TableCell>
                      <TableCell className="max-w-[280px] truncate text-muted-foreground">
                        {item.description || '—'}
                      </TableCell>
                      <TableCell className="text-center">{item.kbs?.length || 0}</TableCell>
                      <TableCell>
                        <Badge variant="secondary">
                          {item.visibilityScope === 'private' ? '仅自己' : '组织可见'}
                        </Badge>
                      </TableCell>
                      <TableCell className="text-muted-foreground">
                        <DateDisplay date={item.CreatedAt} />
                      </TableCell>
                      <TableCell className="text-right">
                        <Button
                          variant="ghost"
                          size="icon"
                          className="text-muted-foreground hover:text-destructive"
                          onClick={(event) => {
                            event.stopPropagation()
                            setDeleteTarget(item)
                          }}
                        >
                          <Trash2 className="h-4 w-4" />
                        </Button>
                      </TableCell>
                    </TableRow>
                  ))}
                  {!listQuery.isLoading && (listQuery.data?.list || []).length === 0 && (
                    <TableRow>
                      <TableCell colSpan={6} className="py-12 text-center text-muted-foreground">
                        {listErrorMessage || '暂无项目，点击右上角新建'}
                      </TableCell>
                    </TableRow>
                  )}
                </TableBody>
              </Table>
            </div>
          </div>

          {total > 0 && (
            <div className="shrink-0 rounded-xl border border-border/60 bg-muted/20 px-4 py-3">
              <CustomPagination
                current={page}
                pageSize={pageSize}
                total={total}
                onChange={(nextPage, nextSize) => {
                  setPage(nextPage)
                  if (nextSize !== pageSize) {
                    setPageSize(nextSize)
                  }
                }}
              />
            </div>
          )}
        </CardContent>
      </Card>

      {/* 新建项目 Sheet */}
      <Sheet open={createOpen} onOpenChange={setCreateOpen}>
        <SheetContent className="flex w-full flex-col gap-0 p-0 sm:max-w-[560px]">
          <SheetHeader className="shrink-0 space-y-1 border-b px-6 py-4 pr-12">
            <SheetTitle>新建项目</SheetTitle>
            <SheetDescription>项目指令与项目记忆会拼入归属该项目的会话上下文</SheetDescription>
          </SheetHeader>

          <div className="min-h-0 flex-1 space-y-5 overflow-y-auto px-6 py-4">
            <div className="space-y-2">
              <Label>
                项目名称 <span className="text-destructive">*</span>
              </Label>
              <Input
                value={form.name}
                onChange={(event) => setForm((prev) => ({ ...prev, name: event.target.value }))}
                placeholder="请输入项目名称"
              />
            </div>

            <div className="space-y-2">
              <Label>描述</Label>
              <Textarea
                value={form.description}
                onChange={(event) =>
                  setForm((prev) => ({ ...prev, description: event.target.value }))
                }
                placeholder="项目简介（可选）"
                rows={2}
              />
            </div>

            <div className="space-y-2">
              <Label>项目指令</Label>
              <Textarea
                value={form.instructions}
                onChange={(event) =>
                  setForm((prev) => ({ ...prev, instructions: event.target.value }))
                }
                placeholder="项目级 system prompt，将拼入该项目下所有会话"
                rows={6}
              />
            </div>

            <div className="space-y-2">
              <Label>可见范围</Label>
              <Select
                value={form.visibilityScope}
                onValueChange={(value) =>
                  setForm((prev) => ({ ...prev, visibilityScope: value as ProjectVisibilityScope }))
                }
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {VISIBILITY_OPTIONS.map((option) => (
                    <SelectItem key={option.value} value={option.value}>
                      {option.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>

            <div className="space-y-2">
              <Label>关联知识库</Label>
              <KnowledgeBaseMultiSelect
                value={form.kbIDs}
                onChange={(ids) => setForm((prev) => ({ ...prev, kbIDs: ids }))}
                placeholder="选择关联知识库（可选）"
              />
            </div>
          </div>

          <SheetFooter className="shrink-0 flex-row justify-end gap-2 border-t px-6 py-3">
            <Button variant="outline" onClick={() => setCreateOpen(false)}>
              取消
            </Button>
            <Button onClick={handleSubmit} disabled={createMutation.isPending}>
              {createMutation.isPending ? <Loader2 className="mr-2 h-4 w-4 animate-spin" /> : null}
              创建
            </Button>
          </SheetFooter>
        </SheetContent>
      </Sheet>

      {/* 删除确认 */}
      <AlertDialog open={!!deleteTarget} onOpenChange={(open) => !open && setDeleteTarget(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>删除项目</AlertDialogTitle>
            <AlertDialogDescription>
              确认删除项目「{deleteTarget?.name}」？该操作不可撤销，项目记忆将一并删除。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
              disabled={deleteMutation.isPending}
              onClick={() => {
                if (deleteTarget) {
                  deleteMutation.mutate(deleteTarget.uuid)
                }
              }}
            >
              删除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
