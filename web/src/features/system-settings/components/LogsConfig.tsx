/**
 * 日志配置组件
 */

import React from 'react'
import { UseFormReturn } from 'react-hook-form'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { FileText } from 'lucide-react'
import type { SystemConfig } from '../types'

interface LogsConfigProps {
  form: UseFormReturn<SystemConfig>
}

export function LogsConfigComponent({ form }: LogsConfigProps) {
  return (
    <div className="space-y-6">
      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        <FormField
          control={form.control}
          name="zap.level"
          render={({ field }) => (
            <FormItem>
              <FormLabel>级别</FormLabel>
              <Select onValueChange={field.onChange} defaultValue={field.value}>
                <FormControl>
                  <SelectTrigger>
                    <SelectValue placeholder="选择日志级别" />
                  </SelectTrigger>
                </FormControl>
                <SelectContent>
                  <SelectItem value="off">关闭</SelectItem>
                  <SelectItem value="fatal">致命</SelectItem>
                  <SelectItem value="error">错误</SelectItem>
                  <SelectItem value="warn">警告</SelectItem>
                  <SelectItem value="info">信息</SelectItem>
                  <SelectItem value="debug">调试</SelectItem>
                  <SelectItem value="trace">跟踪</SelectItem>
                </SelectContent>
              </Select>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="zap.format"
          render={({ field }) => (
            <FormItem>
              <FormLabel>输出</FormLabel>
              <Select onValueChange={field.onChange} defaultValue={field.value}>
                <FormControl>
                  <SelectTrigger>
                    <SelectValue placeholder="选择输出格式" />
                  </SelectTrigger>
                </FormControl>
                <SelectContent>
                  <SelectItem value="console">console</SelectItem>
                  <SelectItem value="json">json</SelectItem>
                </SelectContent>
              </Select>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="zap.prefix"
          render={({ field }) => (
            <FormItem>
              <FormLabel>日志前缀</FormLabel>
              <FormControl>
                <Input placeholder="请输入日志前缀" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="zap.director"
          render={({ field }) => (
            <FormItem>
              <FormLabel>日志文件夹</FormLabel>
              <FormControl>
                <Input placeholder="请输入日志文件夹" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="zap.encode-level"
          render={({ field }) => (
            <FormItem>
              <FormLabel>编码级</FormLabel>
              <Select onValueChange={field.onChange} defaultValue={field.value}>
                <FormControl>
                  <SelectTrigger>
                    <SelectValue placeholder="选择编码级" />
                  </SelectTrigger>
                </FormControl>
                <SelectContent>
                  <SelectItem value="LowercaseLevelEncoder">LowercaseLevelEncoder</SelectItem>
                  <SelectItem value="LowercaseColorLevelEncoder">
                    LowercaseColorLevelEncoder
                  </SelectItem>
                  <SelectItem value="CapitalLevelEncoder">CapitalLevelEncoder</SelectItem>
                  <SelectItem value="CapitalColorLevelEncoder">CapitalColorLevelEncoder</SelectItem>
                </SelectContent>
              </Select>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="zap.stacktrace-key"
          render={({ field }) => (
            <FormItem>
              <FormLabel>栈名</FormLabel>
              <FormControl>
                <Input placeholder="请输入栈名" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="zap.retention-day"
          render={({ field }) => (
            <FormItem>
              <FormLabel>日志留存时间(默认以天为单位)</FormLabel>
              <FormControl>
                <Input
                  type="number"
                  {...field}
                  onChange={(e) => field.onChange(Number(e.target.value))}
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        <FormField
          control={form.control}
          name="zap.show-line"
          render={({ field }) => (
            <FormItem className="flex flex-row items-center justify-between rounded-lg border p-4">
              <div className="space-y-0.5">
                <FormLabel className="text-base">显示行</FormLabel>
              </div>
              <FormControl>
                <Switch checked={field.value} onCheckedChange={field.onChange} />
              </FormControl>
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="zap.log-in-console"
          render={({ field }) => (
            <FormItem className="flex flex-row items-center justify-between rounded-lg border p-4">
              <div className="space-y-0.5">
                <FormLabel className="text-base">输出控制台</FormLabel>
              </div>
              <FormControl>
                <Switch checked={field.value} onCheckedChange={field.onChange} />
              </FormControl>
            </FormItem>
          )}
        />
      </div>
    </div>
  )
}
