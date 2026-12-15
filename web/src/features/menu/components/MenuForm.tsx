import { useEffect, useMemo } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import {
  Check,
  ChevronsUpDown,
  Info,
  Route,
  Eye,
  EyeOff,
  Hash,
  Layers,
  Zap,
  Settings,
  FileText,
} from 'lucide-react'

import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
} from '@/components/ui/command'
import { Input } from '@/components/ui/input'

import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Separator } from '@/components/ui/separator'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'

import { ComponentSelector } from './ComponentSelector'
import { IconSelector } from './IconSelector'
import type { MenuResponse, CreateMenuRequest, UpdateMenuRequest } from '../types'

// 菜单表单验证模式
const menuFormSchema = z.object({
  ID: z.number().optional(),
  parentId: z.number().default(0),
  path: z.string().min(1, { message: '路径不能为空' }),
  name: z.string().min(1, { message: '名称不能为空' }),
  hidden: z.boolean().default(false),
  component: z.string().min(1, { message: '组件路径不能为空' }),
  sort: z.coerce.number().min(0, { message: '排序值必须大于等于0' }),
  meta: z.object({
    title: z.string().min(1, { message: '标题不能为空' }),
    icon: z.string().optional(),
    activeName: z.string().optional(),
    keepAlive: z.boolean().default(false),
    closeTab: z.boolean().default(false),
    defaultMenu: z.boolean().default(false),
    layoutMode: z.enum(['main', 'blank']).default('main'),
  }),
})

type MenuFormValues = z.infer<typeof menuFormSchema>

interface MenuFormProps {
  menu?: MenuResponse
  onSubmit: (data: CreateMenuRequest | UpdateMenuRequest) => void
  menuOptions: MenuOption[]
  isLoading?: boolean
}

type MenuOption = {
  label: string
  value: number
  children?: MenuOption[]
}

export function MenuForm({ menu, onSubmit, menuOptions, isLoading = false }: MenuFormProps) {
  const flattenedMenuOptions = useMemo(() => {
    const walk = (options: MenuOption[], level = 0): Array<{ label: string; value: number; level: number }> => {
      return options.flatMap((option) => {
        const current = [{ label: option.label, value: option.value, level }]
        if (!option.children?.length) {
          return current
        }
        return [...current, ...walk(option.children, level + 1)]
      })
    }
    return walk(menuOptions)
  }, [menuOptions])

  const form = useForm<MenuFormValues>({
    resolver: zodResolver(menuFormSchema),
    defaultValues: {
      ID: 0,
      parentId: 0,
      path: '',
      name: '',
      hidden: false,
      component: '',
      sort: 0,
      meta: {
        title: '',
        icon: '',
        activeName: '',
        keepAlive: false,
        closeTab: false,
        defaultMenu: false,
        layoutMode: 'main',
      },
    },
  })

  // 当传入的菜单数据变化时，更新表单数据
  useEffect(() => {
    if (menu) {
      form.reset({
        ID: menu.ID,
        parentId: menu.parentId || 0,
        path: menu.path || '',
        name: menu.name || '',
        hidden: menu.hidden ?? false,
        component: menu.component || '',
        sort: menu.sort || 0,
        meta: {
          title: menu.meta?.title || '',
          icon: menu.meta?.icon || '',
          activeName: menu.meta?.activeName || '',
          keepAlive: menu.meta?.keepAlive ?? false,
          closeTab: menu.meta?.closeTab ?? false,
          defaultMenu: menu.meta?.defaultMenu ?? false,
          layoutMode: menu.meta?.layoutMode || 'main',
        },
      })
    }
  }, [menu, form])

  // 提交表单
  const handleSubmit = (values: MenuFormValues) => {
    // 处理组件路径，去掉plugin:前缀
    const processedValues = {
      ...values,
      component: values.component.startsWith('plugin:')
        ? values.component.replace('plugin:', '')
        : values.component,
    }

    onSubmit(processedValues)
  }

  return (
    <TooltipProvider>
      <Form {...form}>
        <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-8">
          {/* 隐藏的ID字段 */}
          <input type="hidden" {...form.register('ID')} />

          {/* 基础信息卡片 */}
          <Card>
            <CardHeader className="pb-4">
              <CardTitle className="flex items-center gap-2">
                <FileText className="h-5 w-5" />
                基础信息
              </CardTitle>
              <CardDescription>配置菜单的基本信息，包括文件路径和显示名称</CardDescription>
            </CardHeader>
            <CardContent className="space-y-6">
              {/* 第一行：组件路径和展示名称 */}
              <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
                <div className="lg:col-span-2">
                  <FormField
                    control={form.control}
                    name="component"
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel className="flex items-center gap-2">
                          <Layers className="h-4 w-4" />
                          文件路径
                          <Badge variant="secondary" className="text-xs">
                            必填
                          </Badge>
                        </FormLabel>
                        <FormControl>
                          <ComponentSelector
                            value={field.value}
                            onChange={field.onChange}
                            placeholder="请选择组件文件"
                          />
                        </FormControl>
                        <FormDescription className="flex items-start gap-2">
                          <Info className="h-4 w-4 mt-0.5 text-muted-foreground" />
                          <span>
                            选择对应的页面组件文件。如果菜单包含子菜单，请创建router-view二级路由页面或者
                          </span>
                          <Button
                            type="button"
                            variant="outline"
                            size="sm"
                            className="ml-2"
                            onClick={() => field.onChange('components/layout/RouterHolder.tsx')}
                          >
                            点我设置RouterHolder
                          </Button>
                        </FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                </div>
                <div>
                  <FormField
                    control={form.control}
                    name="meta.title"
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel className="flex items-center gap-2">
                          <FileText className="h-4 w-4" />
                          展示名称
                          <Badge variant="secondary" className="text-xs">
                            必填
                          </Badge>
                        </FormLabel>
                        <FormControl>
                          <Input placeholder="如：仪表盘" {...field} />
                        </FormControl>
                        <FormDescription>在菜单中显示的中文名称</FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                </div>
              </div>
            </CardContent>
          </Card>

          {/* 路由配置卡片 */}
          <Card>
            <CardHeader className="pb-4">
              <CardTitle className="flex items-center gap-2">
                <Route className="h-5 w-5" />
                路由配置
              </CardTitle>
              <CardDescription>配置菜单的路由信息和显示设置</CardDescription>
            </CardHeader>
            <CardContent className="space-y-6">
              {/* 第二行：路由Name、路由Path、是否隐藏 */}
              <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
                <div>
                  <FormField
                    control={form.control}
                    name="name"
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel className="flex items-center gap-2">
                          <Hash className="h-4 w-4" />
                          路由Name
                          <Badge variant="secondary" className="text-xs">
                            必填
                          </Badge>
                          <Tooltip>
                            <TooltipTrigger asChild>
                              <Info className="h-4 w-4 text-muted-foreground cursor-help" />
                            </TooltipTrigger>
                            <TooltipContent>
                              <p>路由的唯一标识符，用于程序内部识别</p>
                            </TooltipContent>
                          </Tooltip>
                        </FormLabel>
                        <FormControl>
                          <Input
                            placeholder="唯一英文字符串，如：dashboard"
                            {...field}
                            onChange={(e) => {
                              field.onChange(e)
                              // 自动同步到path字段
                              form.setValue('path', e.target.value)
                            }}
                          />
                        </FormControl>
                        <FormDescription>输入后会自动同步到路由Path</FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                </div>
                <div>
                  <FormField
                    control={form.control}
                    name="path"
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel className="flex items-center gap-2">
                          <Route className="h-4 w-4" />
                          路由Path
                          <Badge variant="secondary" className="text-xs">
                            必填
                          </Badge>
                        </FormLabel>
                        <FormControl>
                          <Input placeholder="建议只在后方拼接参数" {...field} />
                        </FormControl>
                        <FormDescription>浏览器地址栏中显示的路径</FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                </div>
                <div>
                  <FormField
                    control={form.control}
                    name="hidden"
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel className="flex items-center gap-2">
                          {field.value ? (
                            <EyeOff className="h-4 w-4" />
                          ) : (
                            <Eye className="h-4 w-4" />
                          )}
                          是否隐藏
                        </FormLabel>
                        <Select
                          key={`hidden-${menu?.ID || 'new'}`}
                          value={field.value === true ? 'true' : 'false'}
                          onValueChange={(value) => {
                            // 只处理有效的字符串值，避免空字符串干扰
                            if (value === 'true' || value === 'false') {
                              field.onChange(value === 'true')
                            }
                          }}
                        >
                          <FormControl>
                            <SelectTrigger>
                              <SelectValue placeholder="是否在菜单列表中隐藏" />
                            </SelectTrigger>
                          </FormControl>
                          <SelectContent>
                            <SelectItem value="false">
                              <div className="flex items-center gap-2">
                                <Eye className="h-4 w-4" />
                                显示
                              </div>
                            </SelectItem>
                            <SelectItem value="true">
                              <div className="flex items-center gap-2">
                                <EyeOff className="h-4 w-4" />
                                隐藏
                              </div>
                            </SelectItem>
                          </SelectContent>
                        </Select>
                        <FormDescription>
                          隐藏的菜单不会在侧边栏显示，但仍可通过URL访问
                        </FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                </div>
              </div>
            </CardContent>
          </Card>

          {/* 层级和样式配置卡片 */}
          <Card>
            <CardHeader className="pb-4">
              <CardTitle className="flex items-center gap-2">
                <Settings className="h-5 w-5" />
                层级和样式
              </CardTitle>
              <CardDescription>配置菜单的层级关系、图标和排序</CardDescription>
            </CardHeader>
            <CardContent className="space-y-6">
              {/* 第三行：父节点ID、图标、排序标记 */}
              <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
                <div>
                  <FormField
                    control={form.control}
                    name="parentId"
                    render={({ field }) => (
                      <FormItem className="flex flex-col">
                        <FormLabel className="flex items-center gap-2">
                          <Layers className="h-4 w-4" />
                          父节点
                        </FormLabel>
                        <Popover>
                          <PopoverTrigger asChild>
                            <FormControl>
                              <Button
                                variant="outline"
                                role="combobox"
                                className={cn(
                                  'justify-between',
                                  !field.value && 'text-muted-foreground'
                                )}
                              >
                                {field.value
                                  ? flattenedMenuOptions.find(
                                      (option) => option.value === field.value
                                    )
                                      ?.label
                                  : '根菜单'}
                                <ChevronsUpDown className="ml-2 h-4 w-4 shrink-0 opacity-50" />
                              </Button>
                            </FormControl>
                          </PopoverTrigger>
                          <PopoverContent className="p-0">
                            <Command>
                              <CommandInput placeholder="搜索菜单..." />
                              <CommandEmpty>未找到菜单</CommandEmpty>
                              <CommandGroup>
                                <CommandItem
                                  onSelect={() => {
                                    form.setValue('parentId', 0)
                                  }}
                                  value="root"
                                  className="flex items-center"
                                >
                                  <Check
                                    className={cn(
                                      'mr-2 h-4 w-4',
                                      field.value === 0 ? 'opacity-100' : 'opacity-0'
                                    )}
                                  />
                                  <span>根菜单</span>
                                </CommandItem>

                                {flattenedMenuOptions.map((option) => (
                                  <CommandItem
                                    key={option.value}
                                    onSelect={() => {
                                      form.setValue('parentId', option.value)
                                    }}
                                    value={option.label}
                                    className="flex items-center"
                                  >
                                    <Check
                                      className={cn(
                                        'mr-2 h-4 w-4',
                                        field.value === option.value ? 'opacity-100' : 'opacity-0'
                                      )}
                                    />
                                    <span>{`${'　'.repeat(option.level)}${option.label}`}</span>
                                  </CommandItem>
                                ))}
                              </CommandGroup>
                            </Command>
                          </PopoverContent>
                        </Popover>
                        <FormDescription>选择此菜单的上级菜单，根菜单为顶级菜单</FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                </div>
                <div>
                  <FormField
                    control={form.control}
                    name="meta.icon"
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel className="flex items-center gap-2">
                          <Zap className="h-4 w-4" />
                          图标
                        </FormLabel>
                        <FormControl>
                          <IconSelector
                            value={field.value}
                            onChange={field.onChange}
                            placeholder="选择图标"
                          />
                        </FormControl>
                        <FormDescription>在菜单中显示的图标</FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                </div>
                <div>
                  <FormField
                    control={form.control}
                    name="sort"
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel className="flex items-center gap-2">
                          <Hash className="h-4 w-4" />
                          排序标记
                        </FormLabel>
                        <FormControl>
                          <Input type="number" min={0} placeholder="数字越小越靠前" {...field} />
                        </FormControl>
                        <FormDescription>控制菜单在同级中的显示顺序</FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                </div>
              </div>
            </CardContent>
          </Card>

          {/* 高级配置卡片 */}
          <Card>
            <CardHeader className="pb-4">
              <CardTitle className="flex items-center gap-2">
                <Settings className="h-5 w-5" />
                高级配置
              </CardTitle>
              <CardDescription>配置菜单的高级功能和行为</CardDescription>
            </CardHeader>
            <CardContent className="space-y-6">
              {/* 第四行：高亮菜单、KeepAlive、CloseTab */}
              <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
                <div>
                  <FormField
                    control={form.control}
                    name="meta.activeName"
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel className="flex items-center gap-2">
                          <Zap className="h-4 w-4" />
                          高亮菜单
                          <Tooltip>
                            <TooltipTrigger asChild>
                              <Info className="h-4 w-4 text-muted-foreground cursor-help" />
                            </TooltipTrigger>
                            <TooltipContent>
                              <p>当访问此路由时，指定的菜单项会保持高亮状态</p>
                            </TooltipContent>
                          </Tooltip>
                        </FormLabel>
                        <FormControl>
                          <Input placeholder={form.watch('name') || '当前菜单名称'} {...field} />
                        </FormControl>
                        <FormDescription>
                          当到达此路由时，指定左侧菜单会处于活跃状态
                        </FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                </div>
                <div>
                  <FormField
                    control={form.control}
                    name="meta.keepAlive"
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel className="flex items-center gap-2">
                          <Layers className="h-4 w-4" />
                          KeepAlive缓存
                        </FormLabel>
                        <Select
                          value={field.value ? 'true' : 'false'}
                          onValueChange={(value) => field.onChange(value === 'true')}
                        >
                          <FormControl>
                            <SelectTrigger>
                              <SelectValue placeholder="是否缓存页面状态" />
                            </SelectTrigger>
                          </FormControl>
                          <SelectContent>
                            <SelectItem value="false">不缓存</SelectItem>
                            <SelectItem value="true">缓存</SelectItem>
                          </SelectContent>
                        </Select>
                        <FormDescription>开启后页面切换时会保持状态，提升用户体验</FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                </div>
                <div>
                  <FormField
                    control={form.control}
                    name="meta.closeTab"
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel className="flex items-center gap-2">
                          <FileText className="h-4 w-4" />
                          自动关闭标签
                        </FormLabel>
                        <Select
                          value={field.value ? 'true' : 'false'}
                          onValueChange={(value) => field.onChange(value === 'true')}
                        >
                          <FormControl>
                            <SelectTrigger>
                              <SelectValue placeholder="是否自动关闭tab" />
                            </SelectTrigger>
                          </FormControl>
                          <SelectContent>
                            <SelectItem value="false">不自动关闭</SelectItem>
                            <SelectItem value="true">自动关闭</SelectItem>
                          </SelectContent>
                        </Select>
                        <FormDescription>开启后离开页面时会自动关闭对应的标签页</FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                </div>
              </div>

              <Separator />

              {/* 第五行：页面布局 */}
              <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
                <div>
                  <FormField
                    control={form.control}
                    name="meta.layoutMode"
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel className="flex items-center gap-2">
                          <Settings className="h-4 w-4" />
                          页面布局模式
                          <Badge variant="outline" className="text-xs">
                            推荐
                          </Badge>
                        </FormLabel>
                        <Select value={field.value || 'main'} onValueChange={field.onChange}>
                          <FormControl>
                            <SelectTrigger>
                              <SelectValue placeholder="请选择页面布局模式" />
                            </SelectTrigger>
                          </FormControl>
                          <SelectContent>
                            <SelectItem value="main">普通页面（主布局）</SelectItem>
                            <SelectItem value="blank">独立页面（无侧边栏）</SelectItem>
                          </SelectContent>
                        </Select>
                        <FormDescription className="flex items-start gap-2">
                          <Info className="h-4 w-4 mt-0.5 text-muted-foreground" />
                          <span>独立页面会自动以新窗口打开，不渲染左侧菜单和顶部导航，适合会话、全屏工作台等沉浸式页面</span>
                        </FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                </div>
              </div>
            </CardContent>
          </Card>

          {/* 提交按钮 */}
          <div className="flex justify-end space-x-4 pt-6">
            <Button type="submit" disabled={isLoading} size="lg" className="min-w-[120px]">
              {isLoading ? '提交中...' : '保存菜单'}
            </Button>
          </div>
        </form>
      </Form>
    </TooltipProvider>
  )
}
