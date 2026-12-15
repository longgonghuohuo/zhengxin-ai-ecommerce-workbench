import React, { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import * as z from 'zod'
import { toast } from 'sonner'
import { initApi } from '../api'
import type { InitDBRequest, DatabaseType, InitPageState } from '../types'
import { Button } from '@/components/ui/button'
import { BRAND } from '@/config/brand'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Separator } from '@/components/ui/separator'
import { Badge } from '@/components/ui/badge'
import {
  ExternalLink,
  Database,
  Shield,
  BookOpen,
  Video,
  ArrowRight,
  Loader2,
  Home,
  Eye,
  EyeOff,
} from 'lucide-react'

const formSchema = z
  .object({
    adminPassword: z.string().min(6, '密码长度不能小于6位'),
    dbType: z.enum(['mysql', 'pgsql', 'oracle', 'mssql', 'sqlite']),
    host: z.string().optional(),
    port: z.string().optional(),
    userName: z.string().optional(),
    password: z.string().optional(),
    dbName: z.string().min(1, '数据库名称不能为空'),
    dbPath: z.string().optional(),
    template: z.string().optional(),
  })
  .refine(
    (data) => {
      if (data.dbType === 'sqlite') {
        return data.dbPath && data.dbPath.length > 0
      }
      return data.host && data.port && data.userName
    },
    {
      message: '请填写完整的数据库连接信息',
      path: ['host'],
    }
  )

type FormData = z.infer<typeof formSchema>

const getDefaultValues = (dbType: DatabaseType): Partial<FormData> => {
  const base = {
    adminPassword: '',
    dbType,
    dbName: 'gva',
  }

  switch (dbType) {
    case 'mysql':
      return {
        ...base,
        host: '127.0.0.1',
        port: '3306',
        userName: 'root',
        password: '',
        dbPath: '',
      }
    case 'pgsql':
      return {
        ...base,
        host: '127.0.0.1',
        port: '5432',
        userName: 'postgres',
        password: '',
        dbPath: '',
        template: 'template0',
      }
    case 'oracle':
      return {
        ...base,
        host: '127.0.0.1',
        port: '1521',
        userName: 'oracle',
        password: '',
        dbPath: '',
      }
    case 'mssql':
      return {
        ...base,
        host: '127.0.0.1',
        port: '1433',
        userName: 'mssql',
        password: '',
        dbPath: '',
      }
    case 'sqlite':
      return {
        ...base,
        host: '',
        port: '',
        userName: '',
        password: '',
        dbPath: '',
      }
    default:
      return base
  }
}

export const InitPage: React.FC = () => {
  const navigate = useNavigate()
  const [loading, setLoading] = useState(false)
  const [showAdminPassword, setShowAdminPassword] = useState(false)
  const [page, setPage] = useState<InitPageState>({
    showReadme: false,
    showForm: false,
  })

  const form = useForm<FormData>({
    resolver: zodResolver(formSchema),
    defaultValues: getDefaultValues('mysql'),
  })

  const watchedDbType = form.watch('dbType')

  const showNext = () => {
    setPage({ showReadme: false, showForm: false })
    setTimeout(() => {
      setPage({ showReadme: false, showForm: true })
    }, 20)
  }

  const goDoc = () => {
    window.open('https://github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench#readme')
  }

  const changeDB = (dbType: DatabaseType) => {
    const newValues = getDefaultValues(dbType)
    Object.entries(newValues).forEach(([key, value]) => {
      form.setValue(key as keyof FormData, value as any)
    })
  }

  const onSubmit = async (data: FormData) => {
    setLoading(true)
    try {
      const requestData: InitDBRequest = {
        adminPassword: data.adminPassword,
        dbType: data.dbType,
        dbName: data.dbName,
      }

      if (data.dbType !== 'sqlite') {
        requestData.host = data.host
        requestData.port = data.port
        requestData.userName = data.userName
        requestData.password = data.password
      } else {
        requestData.dbPath = data.dbPath
      }

      if (data.dbType === 'pgsql' && data.template) {
        requestData.template = data.template
      }

      await initApi.initDB(requestData)

      toast.success('初始化成功')
      navigate('/login')
    } catch (error: any) {
      console.error('初始化失败:', error)
      toast.error(error?.message || '初始化失败，请稍后重试')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="min-h-screen bg-background flex items-center justify-center p-4">
      <div className="w-full max-w-4xl mx-auto">
        <div className="text-center mb-8">
          <h1 className="text-4xl font-bold text-foreground dark:text-white mb-2">{BRAND.name}</h1>
          <p className="text-lg text-muted-foreground">后台管理系统初始化</p>
        </div>

        {!page.showForm && (
          <Card className="w-full max-w-2xl mx-auto">
            <CardHeader className="text-center">
              <div className="flex items-center justify-center mb-4">
                <div className="p-3 bg-primary/10 dark:bg-primary rounded-full">
                  <BookOpen className="h-8 w-8 text-primary dark:text-primary/80" />
                </div>
              </div>
              <CardTitle className="text-2xl">初始化须知</CardTitle>
              <CardDescription>请仔细阅读以下内容，确保您已做好充分准备</CardDescription>
            </CardHeader>
            <CardContent className="space-y-6">
              <div className="space-y-4">
                <div className="flex items-start space-x-3">
                  <Badge variant="outline" className="mt-0.5">
                    1
                  </Badge>
                  <p className="text-sm text-muted-foreground">您需有一定的 React 和 GOLANG 基础</p>
                </div>

                <div className="flex items-start space-x-3">
                  <Badge variant="outline" className="mt-0.5">
                    2
                  </Badge>
                  <div className="flex-1">
                    <p className="text-sm text-muted-foreground mb-2">
                      请您确认是否已经阅读过相关文档
                    </p>
                  </div>
                </div>

                <div className="flex items-start space-x-3">
                  <Badge variant="outline" className="mt-0.5">
                    3
                  </Badge>
                  <p className="text-sm text-muted-foreground">请您确认是否了解后续的配置流程</p>
                </div>

                <div className="flex items-start space-x-3">
                  <Badge variant="outline" className="mt-0.5">
                    4
                  </Badge>
                  <div className="flex-1">
                    <p className="text-sm text-muted-foreground flex items-center">
                      如果您使用 MySQL 数据库，请确认数据库引擎为
                      <Badge variant="destructive" className="ml-2">
                        InnoDB
                      </Badge>
                    </p>
                  </div>
                </div>
              </div>

              <Separator />

              <div className="bg-amber-50 dark:bg-amber-900/20 border border-amber-200 dark:border-amber-800 rounded-lg p-4">
                <p className="text-sm text-amber-800 dark:text-amber-200">
                  <strong>注意：</strong>开发组不为文档中书写过的内容提供无偿服务
                </p>
              </div>

              <div className="flex justify-between pt-4">
                <div className="flex gap-2">
                  <Button variant="outline" onClick={goDoc}>
                    <BookOpen className="h-4 w-4 mr-2" />
                    阅读文档
                  </Button>
                  <Button
                    variant="outline"
                    onClick={() => {
                      navigate('/')
                    }}
                  >
                    <Home className="h-4 w-4 mr-2" />
                    返回首页
                  </Button>
                </div>
                <Button onClick={showNext}>
                  我已确认
                  <ArrowRight className="h-4 w-4 ml-2" />
                </Button>
              </div>
            </CardContent>
          </Card>
        )}

        {page.showForm && (
          <Card className="w-full max-w-2xl mx-auto">
            <CardHeader className="text-center">
              <div className="flex items-center justify-center mb-4">
                <div className="p-3 bg-green-100 dark:bg-green-900 rounded-full">
                  <Database className="h-8 w-8 text-green-600 dark:text-green-400" />
                </div>
              </div>
              <CardTitle className="text-2xl">数据库配置</CardTitle>
              <CardDescription>请填写数据库连接信息和管理员密码</CardDescription>
            </CardHeader>
            <CardContent>
              <Form {...form}>
                <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-6">
                  <FormField
                    control={form.control}
                    name="adminPassword"
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel className="flex items-center">
                          <Shield className="h-4 w-4 mr-2" />
                          管理员密码
                        </FormLabel>
                        <FormControl>
                          <div className="relative">
                            <Input
                              type={showAdminPassword ? 'text' : 'password'}
                              placeholder="admin账号的默认密码"
                              {...field}
                              className="pr-10"
                            />
                            <Button
                              type="button"
                              variant="ghost"
                              size="sm"
                              className="absolute right-0 top-0 h-full px-3 py-2 hover:bg-transparent"
                              onClick={() => setShowAdminPassword(!showAdminPassword)}
                            >
                              {showAdminPassword ? (
                                <EyeOff className="h-4 w-4" />
                              ) : (
                                <Eye className="h-4 w-4" />
                              )}
                            </Button>
                          </div>
                        </FormControl>
                        <FormDescription>密码长度不能小于6位</FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />

                  <FormField
                    control={form.control}
                    name="dbType"
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>数据库类型</FormLabel>
                        <Select
                          onValueChange={(value: DatabaseType) => {
                            field.onChange(value)
                            changeDB(value)
                          }}
                          defaultValue={field.value}
                        >
                          <FormControl>
                            <SelectTrigger>
                              <SelectValue placeholder="选择数据库类型" />
                            </SelectTrigger>
                          </FormControl>
                          <SelectContent>
                            <SelectItem value="mysql">MySQL</SelectItem>
                            <SelectItem value="pgsql">PostgreSQL</SelectItem>
                            <SelectItem value="oracle">Oracle</SelectItem>
                            <SelectItem value="mssql">SQL Server</SelectItem>
                            <SelectItem value="sqlite">SQLite</SelectItem>
                          </SelectContent>
                        </Select>
                        <FormMessage />
                      </FormItem>
                    )}
                  />

                  {watchedDbType !== 'sqlite' && (
                    <>
                      <div className="grid grid-cols-2 gap-4">
                        <FormField
                          control={form.control}
                          name="host"
                          render={({ field }) => (
                            <FormItem>
                              <FormLabel>主机地址</FormLabel>
                              <FormControl>
                                <Input placeholder="数据库主机地址" {...field} />
                              </FormControl>
                              <FormMessage />
                            </FormItem>
                          )}
                        />
                        <FormField
                          control={form.control}
                          name="port"
                          render={({ field }) => (
                            <FormItem>
                              <FormLabel>端口</FormLabel>
                              <FormControl>
                                <Input placeholder="数据库端口" {...field} />
                              </FormControl>
                              <FormMessage />
                            </FormItem>
                          )}
                        />
                      </div>

                      <div className="grid grid-cols-2 gap-4">
                        <FormField
                          control={form.control}
                          name="userName"
                          render={({ field }) => (
                            <FormItem>
                              <FormLabel>用户名</FormLabel>
                              <FormControl>
                                <Input placeholder="数据库用户名" {...field} />
                              </FormControl>
                              <FormMessage />
                            </FormItem>
                          )}
                        />
                        <FormField
                          control={form.control}
                          name="password"
                          render={({ field }) => (
                            <FormItem>
                              <FormLabel>密码</FormLabel>
                              <FormControl>
                                <Input
                                  type="password"
                                  placeholder="数据库密码（可为空）"
                                  {...field}
                                />
                              </FormControl>
                              <FormMessage />
                            </FormItem>
                          )}
                        />
                      </div>
                    </>
                  )}

                  <FormField
                    control={form.control}
                    name="dbName"
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>数据库名称</FormLabel>
                        <FormControl>
                          <Input placeholder="数据库名称" {...field} />
                        </FormControl>
                        <FormMessage />
                      </FormItem>
                    )}
                  />

                  {watchedDbType === 'sqlite' && (
                    <FormField
                      control={form.control}
                      name="dbPath"
                      render={({ field }) => (
                        <FormItem>
                          <FormLabel>数据库文件路径</FormLabel>
                          <FormControl>
                            <Input placeholder="SQLite 数据库文件存放路径" {...field} />
                          </FormControl>
                          <FormDescription>请输入 SQLite 数据库文件的完整路径</FormDescription>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                  )}

                  {watchedDbType === 'pgsql' && (
                    <FormField
                      control={form.control}
                      name="template"
                      render={({ field }) => (
                        <FormItem>
                          <FormLabel>模板</FormLabel>
                          <FormControl>
                            <Input placeholder="PostgreSQL 指定 template" {...field} />
                          </FormControl>
                          <FormDescription>可选，用于指定 PostgreSQL 数据库模板</FormDescription>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                  )}

                  <Separator />

                  <div className="flex justify-end">
                    <Button type="submit" disabled={loading} size="lg">
                      {loading ? (
                        <>
                          <Loader2 className="h-4 w-4 mr-2 animate-spin" />
                          正在初始化...
                        </>
                      ) : (
                        <>
                          <Database className="h-4 w-4 mr-2" />
                          立即初始化
                        </>
                      )}
                    </Button>
                  </div>
                </form>
              </Form>
            </CardContent>
          </Card>
        )}
      </div>

      {loading && (
        <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
          <Card className="w-80">
            <CardContent className="pt-6">
              <div className="text-center space-y-4">
                <div className="flex justify-center">
                  <Loader2 className="h-12 w-12 animate-spin text-primary" />
                </div>
                <div>
                  <h3 className="font-semibold">正在初始化数据库</h3>
                  <p className="text-sm text-muted-foreground">请稍候，这可能需要几分钟...</p>
                </div>
              </div>
            </CardContent>
          </Card>
        </div>
      )}
    </div>
  )
}
