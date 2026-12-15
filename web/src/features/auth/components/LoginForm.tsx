import { useState, useEffect, useCallback } from 'react'
import { useLocation } from 'react-router-dom'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import * as z from 'zod'
import { toast } from 'sonner'
import { Loader2, RefreshCw } from 'lucide-react'

import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'

import { useAuthStore } from '@/store/auth.store'
import { useRouterStore, useMenus, getDefaultHomePath } from '@/store/router.store'
import { authApi } from '../api'
import { CaptchaResponse } from '../types'
import { initApi } from '@/features/init/api'
import type { MenuResponse } from '@/features/menu/types'
import { sanitizeInternalRedirect } from '../utils/redirect'

// 表单验证schema
const loginSchema = z.object({
  username: z.string().min(5, '请输入用户名'),
  password: z.string().min(6, '请输入密码'),
  captcha: z.string().optional(),
})

type LoginFormData = z.infer<typeof loginSchema>

type RedirectLocationState = {
  from?: {
    pathname?: string
  }
}

interface RequestLikeError {
  response?: { status?: number }
  code?: string
  message?: string
}

export function LoginForm({ className, ...props }: React.ComponentPropsWithoutRef<'div'>) {
  const location = useLocation()
  const login = useAuthStore((state) => state.login)
  const user = useAuthStore((state) => state.user)
  const { isLoaded } = useRouterStore()
  const menus = useMenus()

  const [loading, setLoading] = useState(false)
  const [captchaInfo, setCaptchaInfo] = useState<CaptchaResponse | null>(null)
  const [captchaLoading, setCaptchaLoading] = useState(false)
  const [loginSuccess, setLoginSuccess] = useState(false)

  // 通过菜单名找到对应的路径 - 构建完整的父子路径
  const findMenuPathByName = useCallback(
    (menuName: string): string | null => {
      const findInMenus = (menuList: MenuResponse[], parentPath: string = ''): string | null => {
        for (const menu of menuList) {
          // 构建当前菜单的完整路径
          const currentPath = parentPath ? `${parentPath}/${menu.path}` : menu.path

          if (menu.name === menuName) {
            // 如果找到的菜单有子菜单，返回第一个可见子菜单的完整路径
            if (menu.children && menu.children.length > 0) {
              const firstVisibleChild = menu.children.find((child) => !child.hidden)
              if (firstVisibleChild) {
                return `${currentPath}/${firstVisibleChild.path}`
              }
            }
            // 如果是叶子节点，直接返回完整路径
            return currentPath || null
          }

          // 递归搜索子菜单
          if (menu.children && menu.children.length > 0) {
            const found = findInMenus(menu.children, currentPath)
            if (found) return found
          }
        }
        return null
      }
      return findInMenus(menus || [])
    },
    [menus]
  )

  const form = useForm<LoginFormData>({
    resolver: zodResolver(loginSchema),
    defaultValues: {
      username: '',
      password: '',
      captcha: '',
    },
  })

  const getRequestError = (error: unknown): RequestLikeError =>
    typeof error === 'object' && error !== null ? (error as RequestLikeError) : {}

  const getRedirectPath = useCallback(() => {
    const urlParams = new URLSearchParams(window.location.search)
    const redirectPath = urlParams.get('redirect')
    const userDefaultRouter = user?.authority?.defaultRouter
    const systemDefaultPath = getDefaultHomePath(menus) || '/dashboard'

    let defaultPath = systemDefaultPath
    // 'dashboard' 是 sys_authorities.default_router 的 seed/模型默认值（见 server/source/system/authority.go），
    // 所有角色生来都带，等同「未配置」——不视为角色的显式选择，否则系统默认首页(defaultMenu)永远被它压住。
    if (userDefaultRouter && userDefaultRouter !== 'dashboard') {
      // findMenuPathByName 拼的是无前导斜杠的相对路径，补成绝对路径再交给跳转，
      // 否则 window.location.href 会按当前 URL 目录相对解析。
      const menuPath = findMenuPathByName(userDefaultRouter)
      defaultPath = menuPath ? `/${menuPath.replace(/^\/+/, '')}` : systemDefaultPath
    }

    const locationState = location.state as RedirectLocationState | null
    return (
      sanitizeInternalRedirect(redirectPath) ||
      sanitizeInternalRedirect(locationState?.from?.pathname) ||
      defaultPath
    )
  }, [findMenuPathByName, location.state, menus, user?.authority?.defaultRouter])

  // 获取验证码
  const fetchCaptcha = useCallback(async () => {
    setCaptchaLoading(true)
    try {
      const res = await authApi.getCaptcha()
      setCaptchaInfo(res)
    } catch (error: unknown) {
      const requestError = getRequestError(error)
      const status = requestError.response?.status
      if ((status !== undefined && status >= 500) || requestError.code === 'NETWORK_ERROR' || !requestError.response) {
        toast.error('无法连接到后端服务，请检查服务器是否正常运行')
      } else {
        toast.error('获取验证码失败')
      }
    } finally {
      setCaptchaLoading(false)
    }
  }, [])

  // 初始化时获取验证码
  useEffect(() => {
    fetchCaptcha()
  }, [fetchCaptcha])

  // 监听路由加载状态，登录成功后进行跳转
  useEffect(() => {
    const handleLoginSuccessRedirect = async () => {
      if (!loginSuccess) return

      try {
        // 检查系统是否需要初始化
        const response = await initApi.checkDB()

        if (response.needInit) {
          // 需要初始化，直接跳转到初始化页面
          window.location.href = '/init'
          return
        }

        // 不需要初始化，等待路由加载完成后跳转
        if (isLoaded) {
          window.location.href = getRedirectPath()
        }
      } catch (error) {
        console.error('检查初始化状态失败:', error)
        // 如果检查失败，仍然等待路由加载完成后跳转
        if (isLoaded) {
          const from = getRedirectPath()
          console.log('初始化检查失败，但仍然跳转到:', from)
          window.location.href = from
        }
      }
    }

    handleLoginSuccessRedirect()
  }, [findMenuPathByName, getRedirectPath, isLoaded, location.state, loginSuccess, menus, user])

  // 处理前往初始化按钮点击
  // const handleGoToInit = async () => {
  //   try {
  //     const response = await initApi.checkDB()
  //     if (!response.needInit) {
  //       // 数据库已经初始化，显示提示信息并提供强制初始化选项
  //       toast.info('系统已经完成初始化', {
  //         description: '如需重新初始化系统，请点击下方按钮',
  //         action: {
  //           label: '强制初始化',
  //           onClick: () => navigate('/init'),
  //         },
  //       })
  //       return
  //     }
  //     // 需要初始化，跳转到初始化页面
  //     navigate('/init')
  //   } catch (error: any) {
  //     // 检查数据库状态失败，可能是服务器连接问题
  //     if (error?.response?.status >= 500 || error?.code === 'NETWORK_ERROR' || !error?.response) {
  //       toast.error('无法连接到后端服务，请检查服务器是否正常运行')
  //     } else {
  //       // 其他错误，仍然允许跳转到初始化页面
  //       navigate('/init')
  //     }
  //   }
  // }

  // 提交表单
  const onSubmit = async (data: LoginFormData) => {
    setLoading(true)
    try {
      const loginData = {
        username: data.username,
        password: data.password,
        captcha: data.captcha || '',
        captchaId: captchaInfo?.captchaId || '',
      }

      const success = await login(loginData)

      if (success) {
        // 设置登录成功标志，让 useEffect 处理跳转逻辑
        setLoginSuccess(true)
      } else {
        // 登录失败，刷新验证码
        fetchCaptcha()
      }
    } catch (error: unknown) {
      const requestError = getRequestError(error)
      toast.error(requestError.message || '登录失败')
      // 登录失败，刷新验证码
      fetchCaptcha()
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className={cn('flex flex-col', className)} {...props}>
      <form onSubmit={form.handleSubmit(onSubmit)}>
        <div className="flex flex-col gap-5">
          <div className="flex flex-col gap-2">
            <Label htmlFor="username" className="text-sm font-medium text-foreground">
              用户名
            </Label>
            <Input
              id="username"
              type="text"
              placeholder="请输入用户名"
              autoComplete="username"
              autoCapitalize="none"
              autoCorrect="off"
              spellCheck={false}
              required
              disabled={loading}
              className="h-11 bg-card"
              {...form.register('username')}
            />
            {form.formState.errors.username && (
              <p className="text-sm text-destructive">{form.formState.errors.username.message}</p>
            )}
          </div>
          <div className="flex flex-col gap-2">
            <div className="flex items-center justify-between">
              <Label htmlFor="password" className="text-sm font-medium text-foreground">
                密码
              </Label>
              <a
                href="#"
                className="text-xs text-muted-foreground underline-offset-4 transition-colors hover:text-foreground"
              >
                忘记密码？
              </a>
            </div>
            <Input
              id="password"
              type="password"
              placeholder="请输入密码"
              autoComplete="current-password"
              required
              disabled={loading}
              className="h-11 bg-card"
              {...form.register('password')}
            />
            {form.formState.errors.password && (
              <p className="text-sm text-destructive">{form.formState.errors.password.message}</p>
            )}
          </div>

          {captchaInfo?.openCaptcha && (
            <div className="flex flex-col gap-2">
              <Label htmlFor="captcha" className="text-sm font-medium text-foreground">
                验证码
              </Label>
              <div className="flex gap-2">
                <Input
                  id="captcha"
                  placeholder="请输入验证码"
                  autoComplete="one-time-code"
                  inputMode="text"
                  disabled={loading}
                  className="h-11 flex-1 bg-card uppercase"
                  {...form.register('captcha')}
                />
                <div className="relative h-11 w-32 overflow-hidden rounded-md border bg-muted dark:bg-white">
                  {captchaLoading ? (
                    <div className="flex h-full w-full items-center justify-center">
                      <Loader2 className="h-4 w-4 animate-spin" />
                    </div>
                  ) : captchaInfo?.picPath ? (
                    <img
                      src={captchaInfo.picPath}
                      alt="验证码"
                      title="点击刷新验证码"
                      className="h-full w-full cursor-pointer object-cover dark:brightness-200 dark:contrast-125 dark:filter"
                      onClick={fetchCaptcha}
                    />
                  ) : (
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      className="h-full w-full"
                      onClick={fetchCaptcha}
                    >
                      <RefreshCw className="h-4 w-4" />
                    </Button>
                  )}
                </div>
              </div>
              {form.formState.errors.captcha && (
                <p className="text-sm text-destructive">{form.formState.errors.captcha.message}</p>
              )}
            </div>
          )}

          <Button
            type="submit"
            className="mt-1 h-11 w-full text-[15px]"
            disabled={loading || loginSuccess}
          >
            {loading ? (
              <>
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                登录中...
              </>
            ) : loginSuccess ? (
              <>
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                正在加载菜单...
              </>
            ) : (
              '登录'
            )}
          </Button>
        </div>
      </form>
    </div>
  )
}
