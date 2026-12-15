import { LoginForm } from '../components/LoginForm'
import { LoginRedirect } from '../components/LoginRedirect'
import { BRAND } from '@/config/brand'
import { IcpNotice } from '@/components/common'

export function LoginPage() {
  return (
    <LoginRedirect>
      <div className="relative flex min-h-svh w-full flex-col items-center justify-center overflow-hidden px-6 py-12">
        {/* 柔和的暖色环境光，克制、不抢内容 */}
        <div aria-hidden className="pointer-events-none absolute inset-0 -z-10">
          <div className="absolute left-1/2 top-[-12%] h-[460px] w-[680px] -translate-x-1/2 rounded-full bg-primary/[0.06] blur-3xl" />
        </div>

        <div className="w-full max-w-sm">
          {/* 品牌区：衬线欢迎语，不放 logo，保持克制 */}
          <div className="mb-10 flex flex-col items-center text-center">
            <h1 className="font-serif text-3xl tracking-tight text-foreground">欢迎回来</h1>
            <p className="mt-2.5 text-sm text-muted-foreground">登录{BRAND.name}后台管理系统</p>
          </div>

          <LoginForm />

        </div>

        <IcpNotice className="absolute bottom-6 left-1/2 -translate-x-1/2 text-xs text-muted-foreground/70 transition-colors hover:text-muted-foreground" />
      </div>
    </LoginRedirect>
  )
}
