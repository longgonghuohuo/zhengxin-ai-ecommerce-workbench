import type { ReactNode } from 'react'
import {
  Bell,
  Bot,
  BriefcaseBusiness,
  ChevronDown,
  Gauge,
  Library,
  MessageSquareText,
  Sparkles,
  UsersRound,
} from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { BRAND } from '@/config/brand'

interface PrototypeShellProps {
  children: ReactNode
}

const navigation = [
  { label: '仪表盘', icon: Gauge },
  { label: '智能体能力库', icon: Library },
  { label: '招聘工作台', icon: BriefcaseBusiness, active: true },
  { label: '组织架构管理', icon: UsersRound },
  { label: '批注式智能体', icon: MessageSquareText },
  { label: '智能体', icon: Bot },
  { label: 'AI 生成', icon: Sparkles },
]

export const PrototypeShell = ({ children }: PrototypeShellProps) => (
  <div className="grid h-dvh grid-cols-1 overflow-hidden bg-muted/30 lg:grid-cols-[232px_minmax(0,1fr)]">
    <aside className="hidden min-h-0 border-r bg-background lg:grid lg:grid-rows-[auto_1fr_auto]">
      <div className="flex h-16 items-center gap-3 border-b px-5">
        <img className="size-8 rounded-lg" src={BRAND.logo} alt={BRAND.name} />
        <div>
          <p className="text-sm font-semibold">正心AI内部团队</p>
          <p className="text-xs text-muted-foreground">{BRAND.nameEn}</p>
        </div>
      </div>
      <nav className="min-h-0 space-y-1 overflow-y-auto p-3">
        {navigation.map(({ label, icon: Icon, active }) => (
          <button
            key={label}
            type="button"
            className={`flex w-full items-center gap-3 rounded-lg px-3 py-2.5 text-sm transition-colors ${
              active
                ? 'bg-muted font-medium text-foreground'
                : 'text-muted-foreground hover:bg-muted/60 hover:text-foreground'
            }`}
          >
            <Icon className="size-4" />
            {label}
          </button>
        ))}
      </nav>
      <div className="border-t p-3">
        <button
          type="button"
          className="flex w-full items-center gap-3 rounded-lg px-2 py-2 text-left hover:bg-muted/60"
        >
          <span className="flex size-9 items-center justify-center rounded-full bg-muted text-sm font-medium">
            考
          </span>
          <span className="min-w-0 flex-1">
            <span className="block truncate text-sm font-medium">考拉</span>
            <span className="block text-xs text-muted-foreground">超级管理员</span>
          </span>
          <ChevronDown className="size-4 text-muted-foreground" />
        </button>
      </div>
    </aside>

    <section className="grid min-h-0 grid-rows-[64px_minmax(0,1fr)]">
      <header className="flex items-center gap-3 border-b bg-background px-4 md:px-6">
        <BriefcaseBusiness className="size-5" />
        <span className="font-medium">招聘工作台</span>
        <Badge variant="secondary" className="font-normal">
          高保真原型
        </Badge>
        <span className="ml-auto hidden text-xs text-muted-foreground sm:inline">
          交互演示 · 刷新后还原
        </span>
        <Button variant="ghost" size="icon" aria-label="通知">
          <Bell className="size-4" />
        </Button>
      </header>
      <main className="min-h-0 overflow-y-auto p-4 md:p-6">{children}</main>
    </section>
  </div>
)
