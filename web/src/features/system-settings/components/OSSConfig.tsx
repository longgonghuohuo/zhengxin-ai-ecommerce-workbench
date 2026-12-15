/**
 * OSS配置组件
 */

import React from 'react'
import { UseFormReturn } from 'react-hook-form'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Cloud } from 'lucide-react'
import type { SystemConfig } from '../types'

interface OSSConfigProps {
  form: UseFormReturn<SystemConfig>
}

export function OSSConfigComponent({ form }: OSSConfigProps) {
  const ossType = form.watch('system.oss-type')

  const renderOSSConfig = () => {
    switch (ossType) {
      case 'local':
        return (
          <div className="space-y-6">
            <h3 className="text-lg font-medium flex items-center gap-2">
              <Cloud className="h-5 w-5" />
              本地配置
            </h3>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
              <FormField
                control={form.control}
                name="local.path"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>本地文件访问路径</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入本地文件访问路径" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="local.store-path"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>本地文件存储路径</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入本地文件存储路径" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>
          </div>
        )

      case 'qiniu':
        return (
          <div className="space-y-6">
            <h3 className="text-lg font-medium flex items-center gap-2">
              <Cloud className="h-5 w-5" />
              七牛上传配置
            </h3>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
              <FormField
                control={form.control}
                name="qiniu.zone"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>存储区域</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入存储区域" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="qiniu.bucket"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>空间名称</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入空间名称" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="qiniu.img-path"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>CDN加速域名</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入CDN加速域名" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="qiniu.access-key"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>accessKey</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入accessKey" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="qiniu.secret-key"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>secretKey</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入secretKey" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
              <FormField
                control={form.control}
                name="qiniu.use-https"
                render={({ field }) => (
                  <FormItem className="flex flex-row items-center justify-between rounded-lg border p-4">
                    <div className="space-y-0.5">
                      <FormLabel className="text-base">是否使用https</FormLabel>
                    </div>
                    <FormControl>
                      <Switch checked={field.value} onCheckedChange={field.onChange} />
                    </FormControl>
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="qiniu.use-cdn-domains"
                render={({ field }) => (
                  <FormItem className="flex flex-row items-center justify-between rounded-lg border p-4">
                    <div className="space-y-0.5">
                      <FormLabel className="text-base">上传是否使用CDN上传加速</FormLabel>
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

      case 'tencent-cos':
        return (
          <div className="space-y-6">
            <h3 className="text-lg font-medium flex items-center gap-2">
              <Cloud className="h-5 w-5" />
              腾讯云COS上传配置
            </h3>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
              <FormField
                control={form.control}
                name="tencent-cos.bucket"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>存储桶名称</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入存储桶名称" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="tencent-cos.region"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>所属地域</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入所属地域" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="tencent-cos.secret-id"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>secretID</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入secretID" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="tencent-cos.secret-key"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>secretKey</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入secretKey" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="tencent-cos.path-prefix"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>路径前缀</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入路径前缀" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="tencent-cos.base-url"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>访问域名</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入访问域名" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>
          </div>
        )

      case 'aliyun-oss':
        return (
          <div className="space-y-6">
            <h3 className="text-lg font-medium flex items-center gap-2">
              <Cloud className="h-5 w-5" />
              阿里云OSS上传配置
            </h3>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
              <FormField
                control={form.control}
                name="aliyun-oss.endpoint"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>区域</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入区域" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="aliyun-oss.access-key-id"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>accessKeyId</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入accessKeyId" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="aliyun-oss.access-key-secret"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>accessKeySecret</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入accessKeySecret" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="aliyun-oss.bucket-name"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>存储桶名称</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入存储桶名称" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="aliyun-oss.bucket-url"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>访问域名</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入访问域名" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>
          </div>
        )

      case 'huawei-obs':
        return (
          <div className="space-y-6">
            <h3 className="text-lg font-medium flex items-center gap-2">
              <Cloud className="h-5 w-5" />
              华为云OBS上传配置
            </h3>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
              <FormField
                control={form.control}
                name="hua-wei-obs.path"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>路径</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入路径" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="hua-wei-obs.bucket"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>存储桶名称</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入存储桶名称" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="hua-wei-obs.endpoint"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>区域</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入区域" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="hua-wei-obs.access-key"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>accessKey</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入accessKey" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="hua-wei-obs.secret-key"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>secretKey</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入secretKey" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>
          </div>
        )

      case 'cloudflare-r2':
        return (
          <div className="space-y-6">
            <h3 className="text-lg font-medium flex items-center gap-2">
              <Cloud className="h-5 w-5" />
              Cloudflare R2上传配置
            </h3>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
              <FormField
                control={form.control}
                name="cloudflare-r2.path"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>路径</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入路径" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="cloudflare-r2.bucket"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>存储桶名称</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入存储桶名称" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="cloudflare-r2.base-url"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Base URL</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入Base URL" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="cloudflare-r2.account-id"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Account ID</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入Account ID" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="cloudflare-r2.access-key-id"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Access Key ID</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入Access Key ID" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="cloudflare-r2.secret-access-key"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Secret Access Key</FormLabel>
                    <FormControl>
                      <Input placeholder="请输入Secret Access Key" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>
          </div>
        )

      default:
        return (
          <div className="text-center py-12">
            <Cloud className="h-12 w-12 mx-auto text-muted-foreground mb-4" />
            <h3 className="text-lg font-medium mb-2">请选择存储类型</h3>
            <p className="text-muted-foreground">请先在系统配置中选择OSS类型</p>
          </div>
        )
    }
  }

  return <div className="space-y-6">{renderOSSConfig()}</div>
}
