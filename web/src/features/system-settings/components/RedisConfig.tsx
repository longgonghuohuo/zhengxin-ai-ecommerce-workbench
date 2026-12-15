/**
 * Redis配置组件
 */

import React from 'react'
import { UseFormReturn } from 'react-hook-form'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Database, Plus, Minus } from 'lucide-react'
import type { SystemConfig } from '../types'

interface RedisConfigProps {
  form: UseFormReturn<SystemConfig>
}

export function RedisConfigComponent({ form }: RedisConfigProps) {
  const useRedis = form.watch('system.use-redis')

  if (!useRedis) {
    return (
      <div className="text-center py-12">
        <Database className="h-12 w-12 mx-auto text-muted-foreground mb-4" />
        <h3 className="text-lg font-medium mb-2">Redis未启用</h3>
        <p className="text-muted-foreground">请先在系统配置中启用Redis</p>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        <FormField
          control={form.control}
          name="redis.name"
          render={({ field }) => (
            <FormItem>
              <FormLabel>名称</FormLabel>
              <FormControl>
                <Input placeholder="请输入名称" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="redis.db"
          render={({ field }) => (
            <FormItem>
              <FormLabel>库</FormLabel>
              <FormControl>
                <Input
                  type="number"
                  min="0"
                  max="16"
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
          name="redis.addr"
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
          name="redis.password"
          render={({ field }) => (
            <FormItem>
              <FormLabel>密码</FormLabel>
              <FormControl>
                <Input placeholder="请输入密码" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
      </div>

      <FormField
        control={form.control}
        name="redis.useCluster"
        render={({ field }) => (
          <FormItem className="flex flex-row items-center justify-between rounded-lg border p-4">
            <div className="space-y-0.5">
              <FormLabel className="text-base">使用集群模式</FormLabel>
            </div>
            <FormControl>
              <Switch checked={field.value} onCheckedChange={field.onChange} />
            </FormControl>
          </FormItem>
        )}
      />

      {form.watch('redis.useCluster') && (
        <div className="space-y-4">
          <FormLabel className="text-base">集群地址列表</FormLabel>
          {form.watch('redis.clusterAddrs')?.map((_, index) => (
            <div key={index} className="flex items-center gap-2">
              <FormField
                control={form.control}
                name={`redis.clusterAddrs.${index}` as any}
                render={({ field }) => (
                  <FormItem className="flex-1">
                    <FormControl>
                      <Input placeholder="请输入集群地址" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={() => {
                  const currentAddrs = form.getValues('redis.clusterAddrs') || []
                  const newAddrs = currentAddrs.filter((_, i) => i !== index)
                  form.setValue('redis.clusterAddrs', newAddrs)
                }}
              >
                <Minus className="h-4 w-4" />
              </Button>
            </div>
          ))}
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() => {
              const currentAddrs = form.getValues('redis.clusterAddrs') || []
              form.setValue('redis.clusterAddrs', [...currentAddrs, ''])
            }}
          >
            <Plus className="h-4 w-4 mr-2" />
            添加集群地址
          </Button>
        </div>
      )}
    </div>
  )
}
