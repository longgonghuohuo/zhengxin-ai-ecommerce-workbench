import {
  ContrastView,
  FlowView,
  GalaxyView,
  OrgView,
  SandboxNav,
  SceneDetailDrawer,
  TenxView,
} from '../components'
import { useSandboxView } from '../hooks'
import '../styles/sandbox.css'

/**
 * AI 组织沙盘 —— 课程展示页，主题「未来 AI 时代的电商企业长什么样」。
 *
 * 两条核心理念对应两个主视图：
 *   流程重构  → 前后对比（同一批动作，部门制 ⇄ 业务流两种摆法互相飞过去）
 *   全流程改造 → 业务流（60 棒接力，可播放，看硅碳怎么换手）
 * 硅碳分工是全页主坐标；课件里的 M0–M4 与五步法压成收口视图里的注脚。
 *
 * 数据全部为虚构样板，且刻意不含任何金额、人数、百分比 —— 见 data/scenes.ts 顶部说明。
 *
 * 菜单里配了 meta.layoutMode = 'blank'，所以这页脱离 MainLayout 整屏渲染、点菜单新标签页打开。
 * 根容器用 h-dvh 而不是 h-full：blank 路由没有父级高度链，h-full 会直接塌成 0。
 */
export function AiOrgSandboxPage() {
  const { view, goTo, selected, setSelected, closeDetail, isolatedTier, setIsolatedTier } =
    useSandboxView()

  return (
    <div className="sbx-root sbx-grid-bg relative grid h-dvh w-full grid-rows-[auto_1fr] overflow-hidden">
      {view !== 'galaxy' && <SandboxNav view={view} onChange={goTo} />}

      {/*
        min-w-0 / min-h-0 缺一不可：grid item 默认 min-width:auto，
        前后对比视图里那块 1120px 的固定尺寸画布会反过来把这一列撑宽，
        于是「按容器宽度算缩放」的逻辑量到的是被自己撑大的容器 —— 比例自锁，永远缩不下来。
      */}
      <main className="relative row-start-2 min-h-0 min-w-0 overflow-hidden">
        {view === 'galaxy' && <GalaxyView onEnter={() => goTo('flow')} />}

        {view === 'flow' && (
          <FlowView
            selected={selected}
            isolatedTier={isolatedTier}
            onSelect={setSelected}
            onIsolateTier={setIsolatedTier}
          />
        )}

        {view === 'contrast' && <ContrastView selected={selected} onSelect={setSelected} />}

        {view === 'org' && <OrgView selected={selected} onSelect={setSelected} />}

        {view === 'tenx' && <TenxView />}

        <SceneDetailDrawer scene={selected} onClose={closeDetail} />
      </main>
    </div>
  )
}

export default AiOrgSandboxPage
