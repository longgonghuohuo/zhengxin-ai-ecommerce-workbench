/**
 * Mongo配置组件
 */

import React from 'react'
import { UseFormReturn } from 'react-hook-form'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Database, Plus, Minus } from 'lucide-react'
import type { SystemConfig } from '../types'

interface MongoConfigProps {
  form: UseFormReturn<SystemConfig>
}

export function MongoConfigComponent({ form }: MongoConfigProps) {
  const useMongo = form.watch('system.use-mongo')

  // 添加Mongo节点
  const addMongoNode = () => {
    const currentHosts = form.getValues('mongo.hosts') || []
    form.setValue('mongo.hosts', [...currentHosts, { host: '', port: '' }])
  }

  // 删除Mongo节点
  const removeMongoNode = (index: number) => {
    const currentHosts = form.getValues('mongo.hosts') || []
    const newHosts = currentHosts.filter((_, i) => i !== index)
    form.setValue('mongo.hosts', newHosts)
  }

  if (!useMongo) {
    return (
      <div className="text-center py-12">
        <Database className="h-12 w-12 mx-auto text-muted-foreground mb-4" />
        <h3 className="text-lg font-medium mb-2">MongoDB未启用</h3>
        <p className="text-muted-foreground">请先在系统配置中启用MongoDB</p>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        <FormField
          control={form.control}
          name="mongo.coll"
          render={({ field }) => (
            <FormItem>
              <FormLabel>collection name(表名,一般不写)</FormLabel>
              <FormControl>
                <Input placeholder="请输入collection name" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="mongo.options"
          render={({ field }) => (
            <FormItem>
              <FormLabel>mongodb 选项</FormLabel>
              <FormControl>
                <Input placeholder="请输入mongodb 选项" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="mongo.database"
          render={({ field }) => (
            <FormItem>
              <FormLabel>database name(数据库名)</FormLabel>
              <FormControl>
                <Input placeholder="请输入数据库名" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="mongo.username"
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
          name="mongo.password"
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

        <FormField
          control={form.control}
          name="mongo.min-pool-size"
          render={({ field }) => (
            <FormItem>
              <FormLabel>最小连接池</FormLabel>
              <FormControl>
                <Input
                  type="number"
                  min="0"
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
          name="mongo.max-pool-size"
          render={({ field }) => (
            <FormItem>
              <FormLabel>最大连接池</FormLabel>
              <FormControl>
                <Input
                  type="number"
                  min="100"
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
          name="mongo.socket-timeout-ms"
          render={({ field }) => (
            <FormItem>
              <FormLabel>socket超时时间</FormLabel>
              <FormControl>
                <Input
                  type="number"
                  min="0"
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
          name="mongo.connect-timeout-ms"
          render={({ field }) => (
            <FormItem>
              <FormLabel>连接超时时间</FormLabel>
              <FormControl>
                <Input
                  type="number"
                  min="0"
                  {...field}
                  onChange={(e) => field.onChange(Number(e.target.value))}
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
      </div>

      <FormField
        control={form.control}
        name="mongo.is-zap"
        render={({ field }) => (
          <FormItem className="flex flex-row items-center justify-between rounded-lg border p-4">
            <div className="space-y-0.5">
              <FormLabel className="text-base">是否开启zap日志</FormLabel>
            </div>
            <FormControl>
              <Switch checked={field.value} onCheckedChange={field.onChange} />
            </FormControl>
          </FormItem>
        )}
      />

      {/* Mongo节点配置 */}
      <div className="space-y-4">
        <div className="flex items-center justify-between">
          <h3 className="text-lg font-medium">节点配置</h3>
          <Button type="button" variant="outline" size="sm" onClick={addMongoNode}>
            <Plus className="h-4 w-4 mr-2" />
            添加节点
          </Button>
        </div>

        {form.watch('mongo.hosts')?.map((_, index) => (
          <div key={index} className="border rounded-lg p-4">
            <div className="flex items-center justify-between mb-4">
              <h4 className="font-medium">节点 {index + 1}</h4>
              {index > 0 && (
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={() => removeMongoNode(index)}
                >
                  <Minus className="h-4 w-4" />
                </Button>
              )}
            </div>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <FormField
                control={form.control}
                name={`mongo.hosts.${index}.host` as any}
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>host</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入地址" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name={`mongo.hosts.${index}.port` as any}
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>port</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入端口" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}
