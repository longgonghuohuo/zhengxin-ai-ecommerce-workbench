/**
 * 邮件配置组件
 */

import React from 'react'
import { UseFormReturn } from 'react-hook-form'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Mail, TestTube } from 'lucide-react'
import type { SystemConfig } from '../types'

interface EmailConfigProps {
  form: UseFormReturn<SystemConfig>
  onTestEmail: () => void
  isTesting: boolean
}

export function EmailConfigComponent({ form, onTestEmail, isTesting }: EmailConfigProps) {
  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h3 className="text-lg font-medium flex items-center gap-2">
          <Mail className="h-5 w-5" />
          邮件配置
        </h3>
        <Button variant="outline" onClick={onTestEmail} disabled={isTesting}>
          <TestTube className="h-4 w-4 mr-2" />
          {isTesting ? '测试中...' : '测试邮件'}
        </Button>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        <FormField
          control={form.control}
          name="email.to"
          render={({ field }) => (
            <FormItem>
              <FormLabel>接收者邮箱</FormLabel>
              <FormControl>
                <Input placeholder="可多个，以逗号分隔" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="email.port"
          render={({ field }) => (
            <FormItem>
              <FormLabel>端口</FormLabel>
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
          name="email.from"
          render={({ field }) => (
            <FormItem>
              <FormLabel>发送者邮箱</FormLabel>
              <FormControl>
                <Input placeholder="请输入发送者邮箱" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="email.host"
          render={({ field }) => (
            <FormItem>
              <FormLabel>host</FormLabel>
              <FormControl>
                <Input placeholder="请输入host" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="email.secret"
          render={({ field }) => (
            <FormItem>
              <FormLabel>secret</FormLabel>
              <FormControl>
                <Input placeholder="请输入secret" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
      </div>

      <FormField
        control={form.control}
        name="email.is-ssl"
        render={({ field }) => (
          <FormItem className="flex flex-row items-center justify-between rounded-lg border p-4">
            <div className="space-y-0.5">
              <FormLabel className="text-base">是否为ssl</FormLabel>
            </div>
            <FormControl>
              <Switch checked={field.value} onCheckedChange={field.onChange} />
            </FormControl>
          </FormItem>
        )}
      />
    </div>
  )
}
