import { useEffect, useMemo } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
import type { Role } from '@/features/role/types'
import type { AgentSkill } from '@/plugins/agent/types/agent-skill'
import { WORKSPACE_PAGE_TOOLS } from '../config/workspace-page-tools'
import type { WorkspaceCapabilityType, WorkspaceRoleTask, WorkspaceRoleTaskInput } from '../types'

const CAPABILITY_TYPES: Array<{ value: WorkspaceCapabilityType; label: string; hint: string }> = [
  { value: 'agent', label: '智能体', hint: '今天有该智能体的会话即视为已完成' },
  { value: 'scheduled', label: '定时任务', hint: '按任务名称关键词匹配本人定时任务，今日已运行即已完成' },
  { value: 'skill', label: 'Skill', hint: '无法自动判断完成态，只提供打开入口' },
  { value: 'tool', label: '页面工具', hint: '无法自动判断完成态，只提供打开入口' },
]

const schema = z
  .object({
    authorityId: z.number().int().positive('请选择角色'),
    title: z.string().trim().min(1, '请填写事项标题').max(120, '最多 120 字'),
    description: z.string().max(500, '最多 500 字'),
    capabilityType: z.enum(['agent', 'skill', 'tool', 'scheduled']),
    agentUUID: z.string(),
    skillID: z.number().int().nonnegative(),
    menuName: z.string(),
    taskKeyword: z.string().trim(),
    sortOrder: z.number().int(),
    enabled: z.boolean(),
  })
  .superRefine((values, ctx) => {
    if (values.capabilityType === 'agent' && !values.agentUUID) {
      ctx.addIssue({ code: z.ZodIssueCode.custom, path: ['agentUUID'], message: '请选择要绑定的智能体' })
    }
    if (values.capabilityType === 'skill' && !values.skillID) {
      ctx.addIssue({ code: z.ZodIssueCode.custom, path: ['skillID'], message: '请选择要绑定的 Skill' })
    }
    if (values.capabilityType === 'tool' && !values.menuName) {
      ctx.addIssue({ code: z.ZodIssueCode.custom, path: ['menuName'], message: '请选择页面工具' })
    }
    if (values.capabilityType === 'scheduled' && !values.taskKeyword) {
      ctx.addIssue({ code: z.ZodIssueCode.custom, path: ['taskKeyword'], message: '请填写任务名称关键词' })
    }
  })

type FormValues = z.infer<typeof schema>

const emptyValues: FormValues = {
  authorityId: 0,
  title: '',
  description: '',
  capabilityType: 'agent',
  agentUUID: '',
  skillID: 0,
  menuName: '',
  taskKeyword: '',
  sortOrder: 0,
  enabled: true,
}

export interface RoleTaskAgentOption {
  uuid: string
  name: string
}

interface RoleTaskFormSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  initialData?: WorkspaceRoleTask | null
  /** 新建时默认选中的角色 */
  defaultAuthorityId?: number
  roles: Role[]
  agents: RoleTaskAgentOption[]
  skills: AgentSkill[]
  submitting?: boolean
  onSubmit: (data: WorkspaceRoleTaskInput, id?: number) => Promise<unknown> | void
}

/** 岗位工作模板表单：角色 + 标题 + 载体类型 + 按类型的绑定项。 */
export function RoleTaskFormSheet({
  open,
  onOpenChange,
  initialData,
  defaultAuthorityId,
  roles,
  agents,
  skills,
  submitting = false,
  onSubmit,
}: RoleTaskFormSheetProps) {
  const form = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: emptyValues,
  })

  useEffect(() => {
    if (!open) return
    if (initialData) {
      form.reset({
        authorityId: initialData.authorityId,
        title: initialData.title,
        description: initialData.description ?? '',
        capabilityType: initialData.capabilityType,
        agentUUID: initialData.agentUUID ?? '',
        skillID: initialData.skillID ?? 0,
        menuName: initialData.menuName ?? '',
        taskKeyword: initialData.taskKeyword ?? '',
        sortOrder: initialData.sortOrder ?? 0,
        enabled: initialData.enabled,
      })
    } else {
      form.reset({ ...emptyValues, authorityId: defaultAuthorityId ?? 0 })
    }
  }, [open, initialData, defaultAuthorityId, form])

  const capabilityType = form.watch('capabilityType')
  const typeHint = useMemo(
    () => CAPABILITY_TYPES.find((item) => item.value === capabilityType)?.hint ?? '',
    [capabilityType]
  )

  const handleSubmit = async (values: FormValues) => {
    const payload: WorkspaceRoleTaskInput = {
      authorityId: values.authorityId,
      title: values.title,
      description: values.description,
      capabilityType: values.capabilityType,
      sortOrder: values.sortOrder,
      enabled: values.enabled,
      agentUUID: values.capabilityType === 'agent' ? values.agentUUID : undefined,
      skillID: values.capabilityType === 'skill' ? values.skillID : null,
      menuName: values.capabilityType === 'tool' ? values.menuName : '',
      taskKeyword: values.capabilityType === 'scheduled' ? values.taskKeyword : '',
    }
    await onSubmit(payload, initialData?.ID)
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-full overflow-y-auto sm:w-[520px] sm:max-w-[520px]">
        <SheetHeader>
          <SheetTitle>{initialData ? '编辑工作模板' : '新建工作模板'}</SheetTitle>
          <SheetDescription>
            为某个岗位预置一条日常事项，并绑定执行它的载体。完成态由系统从真实数据推导，不需要人工勾选。
          </SheetDescription>
        </SheetHeader>

        <Form {...form}>
          <form onSubmit={form.handleSubmit(handleSubmit)} className="flex flex-col">
            <div className="space-y-5 px-4 py-6">
              <FormField
                control={form.control}
                name="authorityId"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>岗位（角色）</FormLabel>
                    <Select
                      value={field.value ? String(field.value) : ''}
                      onValueChange={(value) => field.onChange(Number(value))}
                      disabled={Boolean(initialData)}
                    >
                      <FormControl>
                        <SelectTrigger>
                          <SelectValue placeholder="选择岗位" />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        {roles.map((role) => (
                          <SelectItem key={role.authorityId} value={String(role.authorityId)}>
                            {role.authorityName}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="title"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>事项标题</FormLabel>
                    <FormControl>
                      <Input placeholder="如：回复今日新增评价" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="description"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>一句话说明</FormLabel>
                    <FormControl>
                      <Textarea rows={2} placeholder="员工看到这条事项时需要知道的背景" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="capabilityType"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>执行载体</FormLabel>
                    <Select value={field.value} onValueChange={field.onChange}>
                      <FormControl>
                        <SelectTrigger>
                          <SelectValue placeholder="选择载体类型" />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        {CAPABILITY_TYPES.map((item) => (
                          <SelectItem key={item.value} value={item.value}>
                            {item.label}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                    <FormDescription>{typeHint}</FormDescription>
                    <FormMessage />
                  </FormItem>
                )}
              />

              {capabilityType === 'agent' && (
                <FormField
                  control={form.control}
                  name="agentUUID"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>绑定智能体</FormLabel>
                      <Select value={field.value || ''} onValueChange={field.onChange}>
                        <FormControl>
                          <SelectTrigger>
                            <SelectValue placeholder="选择智能体" />
                          </SelectTrigger>
                        </FormControl>
                        <SelectContent>
                          {agents.map((agent) => (
                            <SelectItem key={agent.uuid} value={agent.uuid}>
                              {agent.name}
                            </SelectItem>
                          ))}
                        </SelectContent>
                      </Select>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              )}

              {capabilityType === 'skill' && (
                <FormField
                  control={form.control}
                  name="skillID"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>绑定 Skill</FormLabel>
                      <Select
                        value={field.value ? String(field.value) : ''}
                        onValueChange={(value) => field.onChange(Number(value))}
                      >
                        <FormControl>
                          <SelectTrigger>
                            <SelectValue placeholder="选择 Skill" />
                          </SelectTrigger>
                        </FormControl>
                        <SelectContent>
                          {skills.map((skill) => (
                            <SelectItem key={skill.ID} value={String(skill.ID)}>
                              {skill.name}
                            </SelectItem>
                          ))}
                        </SelectContent>
                      </Select>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              )}

              {capabilityType === 'tool' && (
                <FormField
                  control={form.control}
                  name="menuName"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>绑定页面工具</FormLabel>
                      <Select value={field.value || ''} onValueChange={field.onChange}>
                        <FormControl>
                          <SelectTrigger>
                            <SelectValue placeholder="选择页面工具" />
                          </SelectTrigger>
                        </FormControl>
                        <SelectContent>
                          {WORKSPACE_PAGE_TOOLS.map((tool) => (
                            <SelectItem key={tool.menuName} value={tool.menuName}>
                              {tool.label}
                            </SelectItem>
                          ))}
                        </SelectContent>
                      </Select>
                      <FormDescription>员工没有该工具菜单权限时，这条事项会显示为"暂无权限"。</FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              )}

              {capabilityType === 'scheduled' && (
                <FormField
                  control={form.control}
                  name="taskKeyword"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>定时任务名称关键词</FormLabel>
                      <FormControl>
                        <Input placeholder="如：竞品价格" {...field} />
                      </FormControl>
                      <FormDescription>匹配员工自己创建的、名称包含该关键词的定时任务。</FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              )}

              <div className="grid gap-5 sm:grid-cols-2">
                <FormField
                  control={form.control}
                  name="sortOrder"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>排序</FormLabel>
                      <FormControl>
                        <Input
                          type="number"
                          value={field.value}
                          onChange={(event) => field.onChange(Number(event.target.value) || 0)}
                        />
                      </FormControl>
                      <FormDescription>数字越小越靠前</FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={form.control}
                  name="enabled"
                  render={({ field }) => (
                    <FormItem className="flex flex-col">
                      <FormLabel>启用</FormLabel>
                      <FormControl>
                        <div className="flex h-9 items-center">
                          <Switch checked={field.value} onCheckedChange={field.onChange} />
                        </div>
                      </FormControl>
                      <FormDescription>停用后员工首页不再显示</FormDescription>
                    </FormItem>
                  )}
                />
              </div>
            </div>

            <SheetFooter className="px-4 pb-6">
              <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                取消
              </Button>
              <Button type="submit" disabled={submitting}>
                {submitting ? '保存中…' : '保存'}
              </Button>
            </SheetFooter>
          </form>
        </Form>
      </SheetContent>
    </Sheet>
  )
}
