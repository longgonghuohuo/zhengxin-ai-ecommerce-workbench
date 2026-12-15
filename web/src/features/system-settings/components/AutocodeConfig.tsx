/**
 * 自动化代码配置组件
 */

import React from 'react'
import { UseFormReturn } from 'react-hook-form'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Code } from 'lucide-react'
import type { SystemConfig } from '../types'

interface AutocodeConfigProps {
  form: UseFormReturn<SystemConfig>
}

export function AutocodeConfigComponent({ form }: AutocodeConfigProps) {
  return (
    <div className="space-y-6">
      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        <FormField
          control={form.control}
          name="autocode.root"
          render={({ field }) => (
            <FormItem>
              <FormLabel>root(项目根路径)</FormLabel>
              <FormControl>
                <Input disabled {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="autocode.server"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Server(后端代码地址)</FormLabel>
              <FormControl>
                <Input placeholder="请输入后端代码地址" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="autocode.server-api"
          render={({ field }) => (
            <FormItem>
              <FormLabel>SApi(后端api文件夹地址)</FormLabel>
              <FormControl>
                <Input placeholder="请输入后端api文件夹地址" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="autocode.server-initialize"
          render={({ field }) => (
            <FormItem>
              <FormLabel>SInitialize(后端Initialize文件夹)</FormLabel>
              <FormControl>
                <Input placeholder="请输入后端Initialize文件夹" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="autocode.server-model"
          render={({ field }) => (
            <FormItem>
              <FormLabel>SModel(后端Model文件地址)</FormLabel>
              <FormControl>
                <Input placeholder="请输入后端Model文件地址" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="autocode.server-request"
          render={({ field }) => (
            <FormItem>
              <FormLabel>SRequest(后端Request文件夹地址)</FormLabel>
              <FormControl>
                <Input placeholder="请输入后端Request文件夹地址" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="autocode.server-router"
          render={({ field }) => (
            <FormItem>
              <FormLabel>SRouter(后端Router文件夹地址)</FormLabel>
              <FormControl>
                <Input placeholder="请输入后端Router文件夹地址" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="autocode.web"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Web(前端文件夹地址)</FormLabel>
              <FormControl>
                <Input placeholder="请输入前端文件夹地址" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="autocode.server-service"
          render={({ field }) => (
            <FormItem>
              <FormLabel>SService(后端Service文件夹地址)</FormLabel>
              <FormControl>
                <Input placeholder="请输入后端Service文件夹地址" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="autocode.web-api"
          render={({ field }) => (
            <FormItem>
              <FormLabel>WApi(前端API文件夹地址)</FormLabel>
              <FormControl>
                <Input placeholder="请输入前端API文件夹地址" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="autocode.web-form"
          render={({ field }) => (
            <FormItem>
              <FormLabel>WForm(前端Form文件夹地址)</FormLabel>
              <FormControl>
                <Input placeholder="请输入前端Form文件夹地址" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="autocode.web-table"
          render={({ field }) => (
            <FormItem>
              <FormLabel>WTable(前端Table文件夹地址)</FormLabel>
              <FormControl>
                <Input placeholder="请输入前端Table文件夹地址" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
      </div>

      <FormField
        control={form.control}
        name="autocode.transfer-restart"
        render={({ field }) => (
          <FormItem className="flex flex-row items-center justify-between rounded-lg border p-4">
            <div className="space-y-0.5">
              <FormLabel className="text-base">是否自动重启(linux)</FormLabel>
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
