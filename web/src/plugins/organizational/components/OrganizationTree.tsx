/**
 * 组织架构树组件
 */

import React, { useState, useEffect, useCallback } from 'react'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { Switch } from '@/components/ui/switch'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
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
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import * as z from 'zod'
import { toast } from 'sonner'
import {
  ChevronRight,
  ChevronDown,
  MoreHorizontal,
  Plus,
  Edit,
  Trash2,
  Building2,
  Home,
  Monitor,
  Users,
  Briefcase,
  Coins,
  ImageIcon,
} from 'lucide-react'
import { cn } from '@/lib/utils'
import { formatMoney } from '@/lib/money'
import { useAuthStore } from '@/store/auth.store'
import { OrgBrandingDialog } from './org-branding-dialog'
import type { Organization, OrganizationFormData } from '../types'
import {
  getOrganizationalTree,
  createOrganizational,
  updateOrganizational,
  deleteOrganizational,
} from '../api'
import { ScrollArea } from '@/components/ui/scroll-area'

// 表单验证模式
const formSchema = z.object({
  name: z.string().min(1, '请输入组织名称'),
  type: z.number().min(1, '请选择组织类型'),
  parent_id: z.number(),
  sort: z.number().min(0, '排序号不能小于0'),
  status: z.number(),
})

interface OrganizationTreeProps {
  value?: number
  refreshKey?: number
  onChange?: (value: number | undefined, node?: Organization) => void
  onManagePoints?: (node: Organization) => void
}

interface TreeNodeProps {
  node: Organization
  level: number
  onSelect: (node: Organization) => void
  selectedId?: number
  onEdit: (node: Organization) => void
  onDelete: (node: Organization) => void
  onAddChild: (parentId: number) => void
  onManagePoints?: (node: Organization) => void
  onBranding?: (node: Organization) => void // 仅超管传入,品牌设置(名称+Logo)
}

// 组织类型选项
const organizationTypes = [
  { value: 1, label: '公司', icon: Building2 },
  { value: 2, label: '部门', icon: Home },
  { value: 3, label: '其他', icon: Monitor },
]

// 树节点组件
const TreeNode: React.FC<TreeNodeProps> = ({
  node,
  level,
  onSelect,
  selectedId,
  onEdit,
  onDelete,
  onAddChild,
  onManagePoints,
  onBranding,
}) => {
  const [expanded, setExpanded] = useState(true)
  const hasChildren = node.children && node.children.length > 0
  const isSelected = selectedId === node.ID

  const getIcon = () => {
    // 启用了品牌且设置过 Logo 的组织直接展示其 Logo
    if (node.brandEnabled && node.logo) {
      return <img src={node.logo} alt={node.name} className="h-4 w-4 rounded-sm object-cover" />
    }
    switch (node.type) {
      case 1:
        return <Building2 className="h-4 w-4" />
      case 2:
        return <Users className="h-4 w-4" />
      default:
        return <Briefcase className="h-4 w-4" />
    }
  }

  return (
    <div className="select-none">
      <div
        className={cn(
          'flex items-center gap-2 px-2 py-1.5 rounded-md cursor-pointer transition-colors group',
          isSelected ? 'bg-primary/10 text-primary' : 'hover:bg-muted'
        )}
        style={{ paddingLeft: `${level * 20 + 8}px` }}
        onClick={() => onSelect(node)}
      >
        {hasChildren && (
          <button
            onClick={(e) => {
              e.stopPropagation()
              setExpanded(!expanded)
            }}
            className="p-0.5 hover:bg-muted-foreground/20 rounded"
          >
            {expanded ? <ChevronDown className="h-3 w-3" /> : <ChevronRight className="h-3 w-3" />}
          </button>
        )}
        {!hasChildren && <div className="w-4" />}

        {getIcon()}

        <span className="flex-1 text-sm font-medium">{node.name}</span>

        {/* 账户余额显示 */}
        {node.pointsBalance !== undefined && (
          <span className="text-xs text-muted-foreground mr-2">{formatMoney(node.pointsBalance)}</span>
        )}

        {/* 操作下拉菜单 */}
        <div className="opacity-0 group-hover:opacity-100 transition-opacity">
          <DropdownMenu>
            <DropdownMenuTrigger asChild onClick={(e) => e.stopPropagation()}>
              <Button variant="ghost" size="icon" className="h-6 w-6">
                <MoreHorizontal className="h-3 w-3" />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuItem onClick={() => onAddChild(node.ID)}>
                <Plus className="h-4 w-4 mr-2" />
                添加子节点
              </DropdownMenuItem>
              <DropdownMenuItem onClick={() => onEdit(node)}>
                <Edit className="h-4 w-4 mr-2" />
                编辑
              </DropdownMenuItem>
              {onBranding && (
                <DropdownMenuItem onClick={() => onBranding(node)}>
                  <ImageIcon className="h-4 w-4 mr-2" />
                  品牌设置
                </DropdownMenuItem>
              )}
              {onManagePoints && (
                <DropdownMenuItem onClick={() => onManagePoints(node)}>
                  <Coins className="h-4 w-4 mr-2" />
                  余额管理
                </DropdownMenuItem>
              )}
              <DropdownMenuItem
                onClick={() => onDelete(node)}
                className="text-destructive focus:text-destructive"
              >
                <Trash2 className="h-4 w-4 mr-2" />
                删除
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </div>

      {expanded && hasChildren && (
        <div>
          {node.children!.map((child) => (
            <TreeNode
              key={child.ID}
              node={child}
              level={level + 1}
              onSelect={onSelect}
              selectedId={selectedId}
              onEdit={onEdit}
              onDelete={onDelete}
              onAddChild={onAddChild}
              onManagePoints={onManagePoints}
              onBranding={onBranding}
            />
          ))}
        </div>
      )}
    </div>
  )
}

export const OrganizationTree: React.FC<OrganizationTreeProps> = ({
  value,
  refreshKey = 0,
  onChange,
  onManagePoints,
}) => {
  const [treeData, setTreeData] = useState<Organization[]>([])
  const [loading, setLoading] = useState(false)
  const [dialogOpen, setDialogOpen] = useState(false)
  const [dialogTitle, setDialogTitle] = useState('')
  const [formType, setFormType] = useState<'addRoot' | 'addChild' | 'edit'>('addRoot')
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false)
  const [selectedNode, setSelectedNode] = useState<Organization | null>(null)
  const [brandingOpen, setBrandingOpen] = useState(false)
  const [brandingOrg, setBrandingOrg] = useState<Organization | null>(null)

  // 品牌设置仅超级管理员可见(后端接口另有二次校验)
  const isSuperAdmin = useAuthStore((state) => state.user?.authorityId === 888)
  // 企业根节点:父组织与类型都不可改(后端同样拦截)
  const isEditingRoot = formType === 'edit' && selectedNode?.parent_id === 0

  const form = useForm<OrganizationFormData>({
    resolver: zodResolver(formSchema),
    defaultValues: {
      name: '',
      type: 1,
      parent_id: 0,
      sort: 0,
      status: 1,
    },
  })

  // 获取组织架构树数据
  const fetchTreeData = useCallback(async () => {
    setLoading(true)
    try {
      const data = await getOrganizationalTree()
      setTreeData(data || [])
    } catch (error) {
      console.error('获取组织架构失败:', error)
    } finally {
      setLoading(false)
    }
  }, [])

  // 处理节点点击
  const handleSelect = (node: Organization) => {
    onChange?.(node.ID, node)
  }

  const handleAddRoot = () => {
    setDialogTitle('添加根公司')
    setFormType('addRoot')
    form.reset({
      name: '',
      type: 1,
      parent_id: 0,
      sort: 0,
      status: 1,
    })
    setDialogOpen(true)
  }

  // 处理添加子节点
  const handleAddChild = (parentId: number) => {
    setDialogTitle('添加子节点')
    setFormType('addChild')
    form.reset({
      name: '',
      type: 2,
      parent_id: parentId,
      sort: 0,
      status: 1,
    })
    setDialogOpen(true)
  }

  // 处理编辑
  const handleEdit = (node: Organization) => {
    setDialogTitle('编辑节点')
    setFormType('edit')
    setSelectedNode(node) // 保存当前编辑的节点
    form.reset({
      name: node.name,
      type: node.type,
      parent_id: node.parent_id,
      sort: node.sort,
      status: node.status,
    })
    setDialogOpen(true)
  }

  // 处理删除
  const handleDelete = async (node: Organization) => {
    setSelectedNode(node)
    setDeleteDialogOpen(true)
  }

  // 处理品牌设置(名称+Logo)
  const handleBranding = (node: Organization) => {
    setBrandingOrg(node)
    setBrandingOpen(true)
  }

  // 确认删除
  const confirmDelete = async () => {
    if (!selectedNode) return

    try {
      await deleteOrganizational(selectedNode.ID)
      fetchTreeData()
      toast.success('删除成功')
    } catch (error) {
      // 具体报错由 axios 拦截器 toast,这里只留痕
      console.warn('删除组织节点失败:', error)
    } finally {
      setDeleteDialogOpen(false)
      setSelectedNode(null)
    }
  }

  // 提交表单
  const onSubmit = async (data: OrganizationFormData) => {
    try {
      if (formType === 'edit' && selectedNode) {
        await updateOrganizational({ ...data, ID: selectedNode.ID })
      } else {
        await createOrganizational(data)
      }

      toast.success(formType === 'edit' ? '更新成功' : '添加成功')
      setDialogOpen(false)
      fetchTreeData()
    } catch (error) {
      // 具体报错由 axios 拦截器 toast，这里保留诊断信息。
      console.warn('保存组织节点失败:', error)
    }
  }

  // 构建父组织选择树
  const buildParentSelectTree = (nodes: Organization[], excludeId?: number): Organization[] => {
    return nodes
      .filter((node) => node.ID !== excludeId)
      .map((node) => ({
        ...node,
        children: node.children ? buildParentSelectTree(node.children, excludeId) : undefined,
      }))
  }

  // 渲染父组织选择选项
  const renderParentOptions = (nodes: Organization[], level = 0): React.ReactNode[] => {
    return nodes.flatMap((node) => [
      <SelectItem key={node.ID} value={node.ID.toString()}>
        {'  '.repeat(level) + node.name}
      </SelectItem>,
      ...(node.children ? renderParentOptions(node.children, level + 1) : []),
    ])
  }

  useEffect(() => {
    void fetchTreeData()
  }, [fetchTreeData, refreshKey])

  return (
    <div className="flex h-full min-h-0 flex-col">
      <div className="space-y-3 border-b p-4">
        <div>
          <h3 className="text-lg font-semibold">组织架构树</h3>
        </div>
        {isSuperAdmin && (
          <Button onClick={handleAddRoot} className="w-full">
            <Plus className="h-4 w-4 mr-2" />
            添加根公司
          </Button>
        )}
      </div>

      <ScrollArea className="min-h-0 flex-1 p-2">
        {loading ? (
          <div className="flex items-center justify-center h-32">
            <div className="text-sm text-muted-foreground">加载中...</div>
          </div>
        ) : treeData.length === 0 ? (
          <div className="flex items-center justify-center h-32">
            <div className="text-sm text-muted-foreground">暂无数据</div>
          </div>
        ) : (
          <div className="space-y-1">
            {treeData.map((node) => (
              <div key={node.ID} className="group">
                <TreeNode
                  node={node}
                  level={0}
                  onSelect={handleSelect}
                  selectedId={value}
                  onEdit={handleEdit}
                  onDelete={handleDelete}
                  onAddChild={handleAddChild}
                  onManagePoints={onManagePoints}
                  onBranding={isSuperAdmin ? handleBranding : undefined}
                />
              </div>
            ))}
          </div>
        )}
      </ScrollArea>

      {/* 添加/编辑对话框 */}
      <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
        <DialogContent className="sm:max-w-[425px]">
          <DialogHeader>
            <DialogTitle>{dialogTitle}</DialogTitle>
          </DialogHeader>
          <Form {...form}>
            <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-4">
              <FormField
                control={form.control}
                name="name"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>组织名称</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入组织名称" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="type"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>组织类型</FormLabel>
                    <FormControl>
                      <RadioGroup
                        value={field.value.toString()}
                        onValueChange={(value) => field.onChange(parseInt(value))}
                        disabled={formType === 'addRoot' || isEditingRoot}
                        className="flex flex-col space-y-2"
                      >
                        {organizationTypes
                          .filter((type) =>
                            formType === 'addRoot' || isEditingRoot
                              ? type.value === 1
                              : true
                          )
                          .map((type) => {
                            const Icon = type.icon
                            return (
                              <div key={type.value} className="flex items-center space-x-2">
                                <RadioGroupItem
                                  value={type.value.toString()}
                                  id={`type-${type.value}`}
                                />
                                <Label
                                  htmlFor={`type-${type.value}`}
                                  className="flex items-center space-x-2 cursor-pointer"
                                >
                                  <Icon className="h-4 w-4" />
                                  <span>{type.label}</span>
                                </Label>
                              </div>
                            )
                          })}
                      </RadioGroup>
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              {formType !== 'addRoot' && !isEditingRoot && (
                <FormField
                  control={form.control}
                  name="parent_id"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>父组织</FormLabel>
                      <Select
                        value={field.value.toString()}
                        onValueChange={(value) => field.onChange(parseInt(value))}
                      >
                        <FormControl>
                          <SelectTrigger>
                            <SelectValue placeholder="请选择父组织" />
                          </SelectTrigger>
                        </FormControl>
                        <SelectContent>
                          {/* 不提供「根节点」选项,并剔除自己及其子树:两者都会脱离企业或成环 */}
                          {renderParentOptions(
                            buildParentSelectTree(
                              treeData,
                              formType === 'edit' ? selectedNode?.ID : undefined
                            )
                          )}
                        </SelectContent>
                      </Select>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              )}

              <FormField
                control={form.control}
                name="sort"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>排序号</FormLabel>
                    <FormControl>
                      <Input
                        type="number"
                        min="0"
                        {...field}
                        onChange={(e) => field.onChange(parseInt(e.target.value) || 0)}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="status"
                render={({ field }) => (
                  <FormItem className="flex flex-row items-center justify-between rounded-lg border p-3 shadow-sm">
                    <div className="space-y-0.5">
                      <FormLabel>状态</FormLabel>
                      <div className="text-sm text-muted-foreground">
                        {field.value === 1 ? '正常' : '禁用'}
                      </div>
                    </div>
                    <FormControl>
                      <Switch
                        checked={field.value === 1}
                        onCheckedChange={(checked) => field.onChange(checked ? 1 : 2)}
                      />
                    </FormControl>
                  </FormItem>
                )}
              />

              <DialogFooter>
                <Button type="button" variant="outline" onClick={() => setDialogOpen(false)}>
                  取消
                </Button>
                <Button type="submit">确定</Button>
              </DialogFooter>
            </form>
          </Form>
        </DialogContent>
      </Dialog>

      {/* 品牌设置对话框(仅超管入口) */}
      <OrgBrandingDialog
        open={brandingOpen}
        onOpenChange={setBrandingOpen}
        org={brandingOrg}
        onSaved={fetchTreeData}
      />

      {/* 删除确认对话框 */}
      <AlertDialog open={deleteDialogOpen} onOpenChange={setDeleteDialogOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>确认删除</AlertDialogTitle>
            <AlertDialogDescription>
              确定要删除组织 "{selectedNode?.name}" 吗？此操作不可撤销。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              onClick={confirmDelete}
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
            >
              删除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
