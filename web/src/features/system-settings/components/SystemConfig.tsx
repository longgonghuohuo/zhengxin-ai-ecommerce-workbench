/**
 * 系统配置组件
 */

import React from 'react'
import { UseFormReturn } from 'react-hook-form'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import { Separator } from '@/components/ui/separator'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Server } from 'lucide-react'
import type { SystemConfig } from '../types'

interface SystemConfigProps {
  form: UseFormReturn<SystemConfig>
}

export function SystemConfigComponent({ form }: SystemConfigProps) {
  return (
    <div className="space-y-6">
      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        <FormField
          control={form.control}
          name="system.addr"
          render={({ field }) => (
            <FormItem>
              <FormLabel className="flex items-center gap-2">
                <Server className="h-4 w-4" />
                端口值
              </FormLabel>
              <FormControl>
                <Input
                  type="number"
                  {...field}
                  onChange={(e) => field.onChange(Number(e.target.value))}
                  placeholder="请输入端口值"
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="system.db-type"
          render={({ field }) => (
            <FormItem>
              <FormLabel>数据库类型</FormLabel>
              <Select onValueChange={field.onChange} defaultValue={field.value}>
                <FormControl>
                  <SelectTrigger>
                    <SelectValue placeholder="选择数据库类型" />
                  </SelectTrigger>
                </FormControl>
                <SelectContent>
                  <SelectItem value="mysql">mysql</SelectItem>
                  <SelectItem value="pgsql">pgsql</SelectItem>
                  <SelectItem value="mssql">mssql</SelectItem>
                  <SelectItem value="sqlite">sqlite</SelectItem>
                  <SelectItem value="oracle">oracle</SelectItem>
                </SelectContent>
              </Select>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="system.oss-type"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Oss类型</FormLabel>
              <Select onValueChange={field.onChange} defaultValue={field.value}>
                <FormControl>
                  <SelectTrigger>
                    <SelectValue placeholder="选择存储类型" />
                  </SelectTrigger>
                </FormControl>
                <SelectContent>
                  <SelectItem value="local">本地</SelectItem>
                  <SelectItem value="qiniu">七牛</SelectItem>
                  <SelectItem value="tencent-cos">腾讯云COS</SelectItem>
                  <SelectItem value="aliyun-oss">阿里云OSS</SelectItem>
                  <SelectItem value="huawei-obs">华为云OBS</SelectItem>
                  <SelectItem value="cloudflare-r2">cloudflare R2</SelectItem>
                </SelectContent>
              </Select>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="system.router-prefix"
          render={({ field }) => (
            <FormItem>
              <FormLabel>全局路由前缀</FormLabel>
              <FormControl>
                <Input placeholder="请输入全局路由前缀" {...field} />
              </FormControl>
              <FormDescription>
                请修改完成后，注意一并修改前端env环境下的VITE_BASE_PATH
              </FormDescription>
              <FormMessage />
            </FormItem>
          )}
        />
      </div>

      <Separator />

      <div className="space-y-4">
        <h3 className="text-lg font-medium">功能开关</h3>
        <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
          <FormField
            control={form.control}
            name="system.use-multipoint"
            render={({ field }) => (
              <FormItem className="flex flex-row items-center justify-between rounded-lg border p-4">
                <div className="space-y-0.5">
                  <FormLabel className="text-base">多点登录拦截</FormLabel>
                </div>
                <FormControl>
                  <Switch checked={field.value} onCheckedChange={field.onChange} />
                </FormControl>
              </FormItem>
            )}
          />

          <FormField
            control={form.control}
            name="system.use-redis"
            render={({ field }) => (
              <FormItem className="flex flex-row items-center justify-between rounded-lg border p-4">
                <div className="space-y-0.5">
                  <FormLabel className="text-base">开启redis</FormLabel>
                </div>
                <FormControl>
                  <Switch checked={field.value} onCheckedChange={field.onChange} />
                </FormControl>
              </FormItem>
            )}
          />

          <FormField
            control={form.control}
            name="system.use-mongo"
            render={({ field }) => (
              <FormItem className="flex flex-row items-center justify-between rounded-lg border p-4">
                <div className="space-y-0.5">
                  <FormLabel className="text-base">开启Mongo</FormLabel>
                </div>
                <FormControl>
                  <Switch checked={field.value} onCheckedChange={field.onChange} />
                </FormControl>
              </FormItem>
            )}
          />

          <FormField
            control={form.control}
            name="system.use-strict-auth"
            render={({ field }) => (
              <FormItem className="flex flex-row items-center justify-between rounded-lg border p-4">
                <div className="space-y-0.5">
                  <FormLabel className="text-base">严格角色模式</FormLabel>
                </div>
                <FormControl>
                  <Switch checked={field.value} onCheckedChange={field.onChange} />
                </FormControl>
              </FormItem>
            )}
          />
        </div>
      </div>

      <Separator />

      <div className="space-y-4">
        <h3 className="text-lg font-medium">限流配置</h3>
        <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
          <FormField
            control={form.control}
            name="system.iplimit-count"
            render={({ field }) => (
              <FormItem>
                <FormLabel>限流次数</FormLabel>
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

          <FormField
            control={form.control}
            name="system.iplimit-time"
            render={({ field }) => (
              <FormItem>
                <FormLabel>限流时间</FormLabel>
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
      </div>
    </div>
  )
}
