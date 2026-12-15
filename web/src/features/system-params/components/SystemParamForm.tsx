import React, { useEffect } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import * as z from 'zod'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Code, Info } from 'lucide-react'
import type { SystemParam, CreateSystemParamRequest, UpdateSystemParamRequest } from '../types'

const formSchema = z.object({
  name: z.string().min(1, '参数名称不能为空').max(100, '参数名称不能超过100个字符'),
  key: z.string().min(1, '参数键不能为空').max(100, '参数键不能超过100个字符'),
  value: z.string().min(1, '参数值不能为空'),
  desc: z.string().max(500, '参数说明不能超过500个字符').optional(),
})

type FormData = z.infer<typeof formSchema>

interface SystemParamFormProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  onSubmit: (data: CreateSystemParamRequest | UpdateSystemParamRequest) => void
  initialData?: SystemParam | null
  isEdit?: boolean
}

export function SystemParamForm({
  open,
  onOpenChange,
  onSubmit,
  initialData,
  isEdit = false,
}: SystemParamFormProps) {
  const form = useForm<FormData>({
    resolver: zodResolver(formSchema),
    defaultValues: {
      name: '',
      key: '',
      value: '',
      desc: '',
    },
  })

  const watchedKey = form.watch('key')

  useEffect(() => {
    if (open && initialData && isEdit) {
      form.reset({
        name: initialData.name,
        key: initialData.key,
        value: initialData.value,
        desc: initialData.desc || '',
      })
    } else if (open && !isEdit) {
      form.reset({
        name: '',
        key: '',
        value: '',
        desc: '',
      })
    }
  }, [open, initialData, isEdit, form])

  const handleSubmit = (data: FormData) => {
    if (isEdit && initialData) {
      onSubmit({
        ID: initialData.ID,
        ...data,
        desc: data.desc || '',
      })
    } else {
      onSubmit({
        ...data,
        desc: data.desc || '',
      })
    }
    onOpenChange(false)
  }

  const handleCancel = () => {
    form.reset()
    onOpenChange(false)
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-2xl max-h-[90vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>{isEdit ? '编辑参数' : '新增参数'}</DialogTitle>
          <DialogDescription>
            {isEdit ? '修改系统参数配置' : '创建新的系统参数配置'}
          </DialogDescription>
        </DialogHeader>

        <Form {...form}>
          <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-6">
            <div className="grid gap-4">
              <FormField
                control={form.control}
                name="name"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>参数名称 *</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入参数名称" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="key"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>参数键 *</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入参数键，如：system.title" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="value"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>参数值 *</FormLabel>
                    <FormControl>
                      <Textarea placeholder="请输入参数值" rows={5} {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="desc"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>参数说明</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入参数说明" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            {/* 使用说明 */}
            {watchedKey && (
              <Card className="bg-primary/10 border-primary/30">
                <CardHeader className="pb-3">
                  <CardTitle className="text-sm flex items-center gap-2">
                    <Info className="h-4 w-4" />
                    使用说明
                  </CardTitle>
                </CardHeader>
                <CardContent className="space-y-3 text-sm text-muted-foreground">
                  <div>
                    <p className="mb-2">前端可以通过以下方式获取参数：</p>
                    <div className="bg-primary/10 p-2 rounded font-mono text-xs">
                      <div>import &#123; getParams &#125; from '@/utils/params'</div>
                      <div className="mt-1">const value = await getParams("{watchedKey}")</div>
                    </div>
                  </div>
                  <div>
                    <p className="mb-2">后端可以通过以下方式获取参数：</p>
                    <div className="bg-primary/10 p-2 rounded font-mono text-xs">
                      <div>
                        import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/service/system"
                      </div>
                      <div className="mt-1">
                        value := new(system.SysParamsService).GetSysParam("{watchedKey}")
                      </div>
                    </div>
                  </div>
                </CardContent>
              </Card>
            )}

            <DialogFooter>
              <Button type="button" variant="outline" onClick={handleCancel}>
                取消
              </Button>
              <Button type="submit">{isEdit ? '更新' : '创建'}</Button>
            </DialogFooter>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  )
}
