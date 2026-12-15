import React from 'react'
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
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Button } from '@/components/ui/button'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Checkbox } from '@/components/ui/checkbox'
import { InfoIcon } from 'lucide-react'
import type { CreatePackageRequest } from '../types'

// 自定义验证函数
const validatePackageName = (value: string) => {
  if (/[\u4E00-\u9FA5]/g.test(value)) {
    return '不能为中文'
  }
  if (/^\d+/.test(value)) {
    return '不能够以数字开头'
  }
  if (!/^[a-zA-Z0-9_]+$/.test(value)) {
    return '只能包含英文字母、数字和下划线'
  }
  return true
}

const formSchema = z.object({
  template: z.string().min(1, '请选择模板'),
  packageName: z
    .string()
    .min(1, '请输入包名')
    .refine((val) => validatePackageName(val) === true, {
      message: '包名格式不正确',
    })
    .transform((val) => {
      const result = validatePackageName(val)
      if (result !== true) throw new Error(result)
      return val
    }),
  label: z.string().min(1, '请输入展示名'),
  desc: z.string().min(1, '请输入描述'),
  generateWeb: z.boolean().default(true),
  generateServer: z.boolean().default(true),
})

interface PackageFormProps {
  open: boolean
  templates: string[]
  onCancel: () => void
  onFinish: (values: CreatePackageRequest) => Promise<boolean>
  loading?: boolean
}

export const PackageForm: React.FC<PackageFormProps> = ({
  open,
  templates,
  onCancel,
  onFinish,
  loading = false,
}) => {
  const form = useForm<z.infer<typeof formSchema>>({
    resolver: zodResolver(formSchema),
    defaultValues: {
      template: '',
      packageName: '',
      label: '',
      desc: '',
      generateWeb: true,
      generateServer: true,
    },
  })

  const handleSubmit = async (values: z.infer<typeof formSchema>) => {
    const success = await onFinish(values)
    if (success) {
      form.reset()
      onCancel()
    }
  }

  const handleClose = () => {
    form.reset()
    onCancel()
  }

  return (
    <Dialog open={open} onOpenChange={handleClose}>
      <DialogContent className="sm:max-w-[425px]">
        <DialogHeader>
          <DialogTitle>创建Package</DialogTitle>
          <DialogDescription>创建一个新的代码生成模板包</DialogDescription>
        </DialogHeader>

        <Alert className="mb-4">
          <InfoIcon className="h-4 w-4" />
          <AlertDescription>
            模板package会创建集成于项目本体中的代码包，模板plugin会创建插件包
          </AlertDescription>
        </Alert>

        <Form {...form}>
          <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-4">
            <FormField
              control={form.control}
              name="packageName"
              render={({ field, fieldState }) => (
                <FormItem>
                  <FormLabel>包名</FormLabel>
                  <FormControl>
                    <Input placeholder="请输入包名" {...field} />
                  </FormControl>
                  {fieldState.error?.message && (
                    <FormMessage>
                      {validatePackageName(field.value) !== true
                        ? validatePackageName(field.value)
                        : fieldState.error.message}
                    </FormMessage>
                  )}
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="template"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>模板</FormLabel>
                  <Select onValueChange={field.onChange} value={field.value}>
                    <FormControl>
                      <SelectTrigger>
                        <SelectValue placeholder="请选择模板" />
                      </SelectTrigger>
                    </FormControl>
                    <SelectContent>
                      {templates.map((template) => (
                        <SelectItem key={template} value={template}>
                          {template}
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
              name="label"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>展示名</FormLabel>
                  <FormControl>
                    <Input placeholder="请输入展示名" {...field} />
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
                  <FormLabel>描述</FormLabel>
                  <FormControl>
                    <Textarea
                      placeholder="请输入描述"
                      className="resize-none"
                      rows={3}
                      {...field}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <div className="space-y-3">
              <FormLabel className="text-sm font-medium">生成选项</FormLabel>
              <div className="space-y-2">
                <FormField
                  control={form.control}
                  name="generateServer"
                  render={({ field }) => (
                    <FormItem className="flex flex-row items-start space-x-3 space-y-0">
                      <FormControl>
                        <Checkbox checked={field.value} onCheckedChange={field.onChange} />
                      </FormControl>
                      <div className="space-y-1 leading-none">
                        <FormLabel className="font-normal">生成后端代码</FormLabel>
                        <FormDescription className="text-xs">
                          生成服务端API、路由、服务等代码
                        </FormDescription>
                      </div>
                    </FormItem>
                  )}
                />
                <FormField
                  control={form.control}
                  name="generateWeb"
                  render={({ field }) => (
                    <FormItem className="flex flex-row items-start space-x-3 space-y-0">
                      <FormControl>
                        <Checkbox checked={field.value} onCheckedChange={field.onChange} />
                      </FormControl>
                      <div className="space-y-1 leading-none">
                        <FormLabel className="font-normal">生成前端代码</FormLabel>
                        <FormDescription className="text-xs">
                          生成前端页面、组件、API等代码
                        </FormDescription>
                      </div>
                    </FormItem>
                  )}
                />
              </div>
            </div>

            <DialogFooter>
              <Button type="button" variant="outline" onClick={handleClose} disabled={loading}>
                取 消
              </Button>
              <Button type="submit" disabled={loading}>
                {loading ? '创建中...' : '确 定'}
              </Button>
            </DialogFooter>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  )
}
