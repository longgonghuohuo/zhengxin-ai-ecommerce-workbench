/**
 * 系统设置页面
 */

import React, { useState } from 'react'
import { PageHeader } from '@/components/ui/page-header'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Badge } from '@/components/ui/badge'
import {
  Settings,
  Database,
  Mail,
  Shield,
  FileText,
  Cloud,
  Zap,
  RefreshCw,
  CheckCircle,
} from 'lucide-react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import * as z from 'zod'
import { Form } from '@/components/ui/form'
import { useSystemConfig } from '../hooks/useSystemSettings'
import type { SystemConfig } from '../types'
import {
  SystemConfigComponent,
  JWTConfigComponent,
  LogsConfigComponent,
  RedisConfigComponent,
  EmailConfigComponent,
  CaptchaConfigComponent,
  DatabaseConfigComponent,
  OSSConfigComponent,
  ExcelConfigComponent,
  AutocodeConfigComponent,
  MongoConfigComponent,
} from '../components'

// 数据库配置验证模式
const databaseConfigSchema = z
  .object({
    username: z.string().min(1, '用户名不能为空'),
    password: z.string().min(1, '密码不能为空'),
    path: z.string().min(1, '地址不能为空'),
    port: z.string().min(1, '端口不能为空'),
    'db-name': z.string().min(1, '数据库名称不能为空'),
    prefix: z.string(),
    config: z.string(),
    singular: z.boolean(),
    engine: z.string(),
    'max-idle-conns': z.number().min(1, '最大空闲连接数必须大于0'),
    'max-open-conns': z.number().min(1, '最大打开连接数必须大于0'),
    'log-zap': z.boolean(),
    'log-mode': z.enum(['off', 'fatal', 'error', 'warn', 'info', 'debug', 'trace']),
  })
  .partial()

// 表单验证模式
const systemConfigSchema = z
  .object({
    system: z
      .object({
        addr: z.number().min(1, '端口号必须大于0'),
        'db-type': z.enum(['mysql', 'pgsql', 'mssql', 'sqlite', 'oracle']),
        'oss-type': z.enum([
          'local',
          'qiniu',
          'tencent-cos',
          'aliyun-oss',
          'huawei-obs',
          'cloudflare-r2',
        ]),
        'use-multipoint': z.boolean(),
        'use-redis': z.boolean(),
        'use-mongo': z.boolean(),
        'use-strict-auth': z.boolean(),
        'iplimit-count': z.number().min(0),
        'iplimit-time': z.number().min(0),
        'router-prefix': z.string(),
      })
      .partial(),
    jwt: z
      .object({
        'signing-key': z.string().min(1, 'JWT签名密钥不能为空'),
        'expires-time': z.string().min(1, 'JWT有效期不能为空'),
        'buffer-time': z.string().min(1, 'JWT缓冲期不能为空'),
        issuer: z.string().min(1, 'JWT签发者不能为空'),
      })
      .partial(),
    // 数据库配置验证
    mysql: databaseConfigSchema,
    pgsql: databaseConfigSchema,
    mssql: databaseConfigSchema,
    sqlite: databaseConfigSchema,
    oracle: databaseConfigSchema,
  })
  .partial()

export function SystemSettingsPage() {
  const [activeTab, setActiveTab] = useState('system')

  const {
    config,
    isLoading,
    updateConfig,
    reloadSystem,
    testEmail,
    isUpdating,
    isReloading,
    isTesting,
    generateUUID,
  } = useSystemConfig()

  const form = useForm<SystemConfig>({
    resolver: zodResolver(systemConfigSchema),
    defaultValues: config || {},
  })

  // 当配置加载完成时更新表单
  React.useEffect(() => {
    if (config) {
      form.reset(config)
    }
  }, [config, form])

  const handleSubmit = (data: SystemConfig) => {
    updateConfig(data)
  }

  const handleGenerateJWTKey = () => {
    const newKey = generateUUID()
    form.setValue('jwt.signing-key', newKey)
  }

  const handleTestEmail = () => {
    testEmail()
  }

  const handleReloadSystem = () => {
    reloadSystem()
  }

  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="text-center">
          <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary mx-auto mb-2"></div>
          <p className="text-muted-foreground">加载中...</p>
        </div>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <PageHeader title="系统设置" description="管理系统配置参数">
        <Button variant="outline" onClick={handleReloadSystem} disabled={isReloading}>
          <RefreshCw className="h-4 w-4 mr-2" />
          {isReloading ? '重载中...' : '重载系统'}
        </Button>
      </PageHeader>

      <div className="space-y-6">
        {/* 系统状态 */}
        <div className="flex items-center gap-4">
          <Badge variant="outline" className="flex items-center gap-2">
            <CheckCircle className="h-3 w-3 text-green-500" />
            系统运行正常
          </Badge>
          <Badge variant="secondary">版本 v2.7.4</Badge>
        </div>

        <Form {...form}>
          <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-6">
            <Card className="@container/settings">
              <CardContent className="p-6">
                <Tabs value={activeTab} onValueChange={setActiveTab} className="w-full">
                  <TabsList className="grid w-full grid-cols-3 @sm/settings:grid-cols-4 @md/settings:grid-cols-6 @lg/settings:grid-cols-8 @xl/settings:grid-cols-11 h-fit">
                    <TabsTrigger value="system" className="flex items-center gap-2">
                      <Settings className="h-4 w-4" />
                      <span className="hidden sm:inline">系统配置</span>
                      <span className="sm:hidden">系统</span>
                    </TabsTrigger>
                    <TabsTrigger value="jwt" className="flex items-center gap-2">
                      <Shield className="h-4 w-4" />
                      <span className="hidden sm:inline">JWT签名</span>
                      <span className="sm:hidden">JWT</span>
                    </TabsTrigger>
                    <TabsTrigger value="logs" className="flex items-center gap-2">
                      <FileText className="h-4 w-4" />
                      <span className="hidden sm:inline">日志配置</span>
                      <span className="sm:hidden">日志</span>
                    </TabsTrigger>
                    <TabsTrigger value="redis" className="flex items-center gap-2">
                      <Database className="h-4 w-4" />
                      <span className="hidden sm:inline">Redis</span>
                      <span className="sm:hidden">Redis</span>
                    </TabsTrigger>
                    <TabsTrigger value="email" className="flex items-center gap-2">
                      <Mail className="h-4 w-4" />
                      <span className="hidden sm:inline">邮件配置</span>
                      <span className="sm:hidden">邮件</span>
                    </TabsTrigger>
                    <TabsTrigger value="mongo" className="flex items-center gap-2">
                      <Database className="h-4 w-4" />
                      <span className="hidden sm:inline">Mongo</span>
                      <span className="sm:hidden">Mongo</span>
                    </TabsTrigger>
                    <TabsTrigger value="captcha" className="flex items-center gap-2">
                      <Shield className="h-4 w-4" />
                      <span className="hidden lg:inline">验证码</span>
                      <span className="lg:hidden hidden sm:inline">验证</span>
                      <span className="sm:hidden">码</span>
                    </TabsTrigger>
                    <TabsTrigger value="database" className="flex items-center gap-2">
                      <Database className="h-4 w-4" />
                      <span className="hidden lg:inline">数据库</span>
                      <span className="lg:hidden hidden sm:inline">数据</span>
                      <span className="sm:hidden">DB</span>
                    </TabsTrigger>
                    <TabsTrigger value="oss" className="flex items-center gap-2">
                      <Cloud className="h-4 w-4" />
                      <span className="hidden lg:inline">OSS配置</span>
                      <span className="lg:hidden">OSS</span>
                    </TabsTrigger>
                    <TabsTrigger value="excel" className="flex items-center gap-2">
                      <FileText className="h-4 w-4" />
                      <span className="hidden lg:inline">Excel配置</span>
                      <span className="lg:hidden">Excel</span>
                    </TabsTrigger>
                    <TabsTrigger value="autocode" className="flex items-center gap-2">
                      <Zap className="h-4 w-4" />
                      <span className="hidden lg:inline">自动化代码</span>
                      <span className="lg:hidden hidden sm:inline">自动化</span>
                      <span className="sm:hidden">代码</span>
                    </TabsTrigger>
                  </TabsList>

                  {/* 系统配置 */}
                  <TabsContent value="system" className="mt-6 space-y-6">
                    <SystemConfigComponent form={form} />
                  </TabsContent>

                  {/* JWT配置 */}
                  <TabsContent value="jwt" className="mt-6 space-y-6">
                    <JWTConfigComponent form={form} onGenerateJWTKey={handleGenerateJWTKey} />
                  </TabsContent>

                  {/* 日志配置 */}
                  <TabsContent value="logs" className="mt-6 space-y-6">
                    <LogsConfigComponent form={form} />
                  </TabsContent>

                  {/* Redis配置 */}
                  <TabsContent value="redis" className="mt-6 space-y-6">
                    <RedisConfigComponent form={form} />
                  </TabsContent>

                  {/* 邮件配置 */}
                  <TabsContent value="email" className="mt-6 space-y-6">
                    <EmailConfigComponent
                      form={form}
                      onTestEmail={handleTestEmail}
                      isTesting={isTesting}
                    />
                  </TabsContent>

                  {/* Mongo配置 */}
                  <TabsContent value="mongo" className="mt-6 space-y-6">
                    <MongoConfigComponent form={form} />
                  </TabsContent>

                  {/* 验证码配置 */}
                  <TabsContent value="captcha" className="mt-6 space-y-6">
                    <CaptchaConfigComponent form={form} />
                  </TabsContent>

                  {/* 数据库配置 */}
                  <TabsContent value="database" className="mt-6 space-y-6">
                    <DatabaseConfigComponent form={form} />
                  </TabsContent>

                  {/* OSS配置 */}
                  <TabsContent value="oss" className="mt-6 space-y-6">
                    <OSSConfigComponent form={form} />
                  </TabsContent>

                  {/* Excel配置 */}
                  <TabsContent value="excel" className="mt-6 space-y-6">
                    <ExcelConfigComponent form={form} />
                  </TabsContent>

                  {/* 自动化代码配置 */}
                  <TabsContent value="autocode" className="mt-6 space-y-6">
                    <AutocodeConfigComponent form={form} />
                  </TabsContent>
                </Tabs>
              </CardContent>
            </Card>

            {/* 底部操作按钮 */}
            <div className="flex justify-end gap-4">
              <Button type="submit" disabled={isUpdating}>
                {isUpdating ? '保存中...' : '立即更新'}
              </Button>
            </div>
          </form>
        </Form>
      </div>
    </div>
  )
}
