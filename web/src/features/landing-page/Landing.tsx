import { Link } from 'react-router-dom'
import { BRAND } from '@/config/brand'
import { IcpNotice } from '@/components/common'

/**
 * 站点落地页（/landing）
 *
 * 这是底座自带的一张「说明页」，介绍这套脚手架本身。
 * 接入自己的业务后，通常会把这里整页替换成你的产品介绍——它不属于任何插件，
 * 改动不会影响后台功能。所有品牌字样一律从 @/config/brand 读，不要写死。
 */

const CAPABILITIES = [
  {
    title: '插件化分层',
    desc: 'Model → Service → API → Router 单向依赖，一个业务模块 = 一个可插拔插件，加一行注册即可上线。',
  },
  {
    title: '组织与权限',
    desc: '组织 / 部门 / 角色 / 成员与数据权限开箱即用，按公司、部门、本人三档收口资源可见性。',
  },
  {
    title: '菜单即路由',
    desc: '后端菜单驱动前端路由，页面组件按约定动态加载，前端无需为每个页面手写路由表。',
  },
  {
    title: '异步任务与调度',
    desc: '基于 Asynq 的任务队列与定时任务，配套监控页可看队列积压、失败重试与执行明细。',
  },
  {
    title: '统一通知出口',
    desc: '飞书 / 企微 / 钉钉 / 邮件收敛到「通知中心」，业务侧只管发，走哪个渠道由管理员配置。',
  },
  {
    title: '服务端推送',
    desc: 'SSE 长连接通道，配合 Redis 发布订阅，进度条、实时消息、后台任务回执都走同一条链路。',
  },
]

const AI_WORKFLOW = [
  {
    step: '01',
    title: '选择服务商',
    desc: '在模型管理中打开大语言模型。新安装默认选中 MuskLove AI，也可以切换其他服务商。',
  },
  {
    step: '02',
    title: '填写密钥',
    desc: '核对接口地址，填写该服务商的 API 密钥并保存。',
  },
  {
    step: '03',
    title: '添加模型',
    desc: '填写账号可用的模型 ID，保存后打开服务商开关。',
  },
  {
    step: '04',
    title: '开始对话',
    desc: '在默认配置中核对对话模型，打开智能体工作台发送第一条消息。',
  },
]

function Header() {
  return (
    <header className="sticky top-0 z-50 border-b border-border bg-background/80 backdrop-blur-sm">
      <div className="mx-auto flex h-14 w-full max-w-6xl items-center justify-between px-6">
        <div className="flex items-center gap-2">
          <img src={BRAND.logo} alt={BRAND.name} className="h-6 w-6 rounded" />
          <span className="text-lg font-semibold">{BRAND.name}</span>
        </div>
        <nav className="flex items-center gap-6 text-sm">
          <a
            href="#capabilities"
            className="hidden text-muted-foreground transition-colors hover:text-foreground sm:inline"
          >
            平台能力
          </a>
          <a
            href="#workflow"
            className="hidden text-muted-foreground transition-colors hover:text-foreground sm:inline"
          >
            模型配置
          </a>
          <Link
            to="/login"
            className="rounded-md border border-border px-3 py-1.5 transition-colors hover:bg-accent"
          >
            进入后台
          </Link>
        </nav>
      </div>
    </header>
  )
}

function Hero() {
  return (
    <section className="border-b border-border">
      <div className="mx-auto w-full max-w-6xl px-6 py-24 text-center">
        <p className="mb-4 text-sm font-medium tracking-widest text-muted-foreground uppercase">
          {BRAND.nameEn}
        </p>
        <h1 className="mx-auto mb-6 max-w-3xl text-4xl leading-tight font-bold md:text-6xl">
          女娲
          <span className="block text-primary">企业 AI 工作台</span>
        </h1>
        <p className="mx-auto mb-10 max-w-2xl leading-relaxed text-muted-foreground md:text-lg">
          连接模型和知识库，创建团队智能体，制作商品图片与视频。
        </p>
        <div className="flex flex-wrap items-center justify-center gap-3">
          <Link
            to="/login"
            className="rounded-md bg-primary px-6 py-3 font-medium text-primary-foreground transition-opacity hover:opacity-90"
          >
            进入后台
          </Link>
          <a
            href="#workflow"
            className="rounded-md border border-border px-6 py-3 font-medium transition-colors hover:bg-accent"
          >
            了解 模型配置
          </a>
        </div>
      </div>
    </section>
  )
}

function Capabilities() {
  return (
    <section id="capabilities" className="border-b border-border">
      <div className="mx-auto w-full max-w-6xl px-6 py-20">
        <h2 className="mb-3 text-3xl font-bold">平台基础能力</h2>
        <p className="mb-12 max-w-2xl text-muted-foreground">
          系统插件为智能体、知识库和电商创作工具提供组织管理、任务调度与通知服务。
        </p>
        <div className="grid gap-px overflow-hidden rounded-lg border border-border bg-border sm:grid-cols-2 lg:grid-cols-3">
          {CAPABILITIES.map((c) => (
            <div key={c.title} className="bg-background p-6 transition-colors hover:bg-accent/40">
              <h3 className="mb-2 font-semibold">{c.title}</h3>
              <p className="text-sm leading-relaxed text-muted-foreground">{c.desc}</p>
            </div>
          ))}
        </div>
      </div>
    </section>
  )
}

function Workflow() {
  return (
    <section id="workflow" className="border-b border-border">
      <div className="mx-auto w-full max-w-6xl px-6 py-20">
        <h2 className="mb-3 text-3xl font-bold">如何配置对话模型</h2>
        <p className="mb-12 max-w-2xl text-muted-foreground">
          模型设置由管理员维护。请使用自己账号的密钥。
        </p>
        <div className="grid gap-6 md:grid-cols-2 lg:grid-cols-4">
          {AI_WORKFLOW.map((s) => (
            <div key={s.step} className="rounded-lg border border-border p-6">
              <div className="mb-3 text-2xl font-bold text-primary/40">{s.step}</div>
              <h3 className="mb-2 font-semibold">{s.title}</h3>
              <p className="text-sm leading-relaxed text-muted-foreground">{s.desc}</p>
            </div>
          ))}
        </div>
      </div>
    </section>
  )
}

function Footer() {
  return (
    <footer className="mx-auto w-full max-w-6xl px-6 py-10 text-sm text-muted-foreground">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <span>
          {BRAND.fullName} · {BRAND.description}
        </span>
        <Link to="/login" className="transition-colors hover:text-foreground">
          进入后台 →
        </Link>
      </div>
      <IcpNotice className="mt-4 block text-center text-xs transition-colors hover:text-foreground" />
    </footer>
  )
}

function LandingPage() {
  return (
    <div className="min-h-dvh bg-background text-foreground">
      <Header />
      <Hero />
      <Capabilities />
      <Workflow />
      <Footer />
    </div>
  )
}

export default LandingPage
