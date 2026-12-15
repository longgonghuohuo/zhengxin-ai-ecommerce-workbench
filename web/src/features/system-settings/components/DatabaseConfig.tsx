/**
 * 数据库配置组件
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
import { Database } from 'lucide-react'
import type { SystemConfig } from '../types'

interface DatabaseConfigProps {
  form: UseFormReturn<SystemConfig>
}

export function DatabaseConfigComponent({ form }: DatabaseConfigProps) {
  const dbType = form.watch('system.db-type')

  const renderDatabaseFields = (type: 'mysql' | 'pgsql') => {
    const displayName = type === 'mysql' ? 'MySQL' : 'PostgreSQL'
    const defaultPort = type === 'mysql' ? '3306' : '5432'

    return (
      <div className="space-y-6">
        <h3 className="text-lg font-medium flex items-center gap-2">
          <Database className="h-5 w-5" />
          {displayName} 配置
        </h3>
        <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
          <FormField
            control={form.control}
            name={`${type}.username`}
            render={({ field }) => (
              <FormItem>
                <FormLabel>用户名</FormLabel>
                <FormControl>
                  <Input placeholder="请输入用户名" {...field} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name={`${type}.password`}
            render={({ field }) => (
              <FormItem>
                <FormLabel>密码</FormLabel>
                <FormControl>
                  <Input type="password" placeholder="请输入密码" {...field} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name={`${type}.path`}
            render={({ field }) => (
              <FormItem>
                <FormLabel>地址</FormLabel>
                <FormControl>
                  <Input placeholder="请输入地址" {...field} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name={`${type}.port`}
            render={({ field }) => (
              <FormItem>
                <FormLabel>端口</FormLabel>
                <FormControl>
                  <Input placeholder={defaultPort} {...field} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name={`${type}.db-name`}
            render={({ field }) => (
              <FormItem>
                <FormLabel>数据库名称</FormLabel>
                <FormControl>
                  <Input placeholder="请输入数据库名称" {...field} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name={`${type}.prefix`}
            render={({ field }) => (
              <FormItem>
                <FormLabel>表前缀</FormLabel>
                <FormControl>
                  <Input placeholder="默认为空" {...field} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name={`${type}.config`}
            render={({ field }) => (
              <FormItem>
                <FormLabel>连接参数</FormLabel>
                <FormControl>
                  <Input
                    placeholder={
                      type === 'mysql'
                        ? 'charset=utf8mb4&parseTime=True&loc=Local'
                        : 'sslmode=disable TimeZone=Asia/Shanghai'
                    }
                    {...field}
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name={`${type}.engine`}
            render={({ field }) => (
              <FormItem>
                <FormLabel>引擎</FormLabel>
                <FormControl>
                  <Input placeholder={type === 'mysql' ? 'InnoDB' : ''} {...field} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name={`${type}.max-idle-conns`}
            render={({ field }) => (
              <FormItem>
                <FormLabel>最大空闲连接数</FormLabel>
                <FormControl>
                  <Input
                    type="number"
                    min="1"
                    {...field}
                    onChange={(e) => field.onChange(Number(e.target.value))}
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name={`${type}.max-open-conns`}
            render={({ field }) => (
              <FormItem>
                <FormLabel>最大打开连接数</FormLabel>
                <FormControl>
                  <Input
                    type="number"
                    min="1"
                    {...field}
                    onChange={(e) => field.onChange(Number(e.target.value))}
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name={`${type}.log-mode`}
            render={({ field }) => (
              <FormItem>
                <FormLabel>日志模式</FormLabel>
                <Select onValueChange={field.onChange} defaultValue={field.value}>
                  <FormControl>
                    <SelectTrigger>
                      <SelectValue placeholder="选择日志模式" />
                    </SelectTrigger>
                  </FormControl>
                  <SelectContent>
                    <SelectItem value="off">关闭</SelectItem>
                    <SelectItem value="error">错误</SelectItem>
                    <SelectItem value="warn">警告</SelectItem>
                    <SelectItem value="info">信息</SelectItem>
                    <SelectItem value="debug">调试</SelectItem>
                  </SelectContent>
                </Select>
                <FormMessage />
              </FormItem>
            )}
          />
        </div>
        <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
          <FormField
            control={form.control}
            name={`${type}.singular`}
            render={({ field }) => (
              <FormItem className="flex flex-row items-center justify-between rounded-lg border p-4">
                <div className="space-y-0.5">
                  <FormLabel className="text-base">禁用复数表名</FormLabel>
                </div>
                <FormControl>
                  <Switch checked={field.value} onCheckedChange={field.onChange} />
                </FormControl>
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name={`${type}.log-zap`}
            render={({ field }) => (
              <FormItem className="flex flex-row items-center justify-between rounded-lg border p-4">
                <div className="space-y-0.5">
                  <FormLabel className="text-base">启用Zap日志</FormLabel>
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

  if (dbType === 'mysql') {
    return renderDatabaseFields('mysql')
  }

  if (dbType === 'pgsql') {
    return renderDatabaseFields('pgsql')
  }

  return (
    <div className="text-center py-12">
      <Database className="h-12 w-12 mx-auto text-muted-foreground mb-4" />
      <h3 className="text-lg font-medium mb-2">{dbType?.toUpperCase()} 配置</h3>
      <p className="text-muted-foreground">
        该数据库类型的配置界面已准备就绪，可以按需添加更多字段
      </p>
    </div>
  )
}
