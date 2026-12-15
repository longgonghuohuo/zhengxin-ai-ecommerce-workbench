import type { DeliveryStep, LoopStep, MaturityMeta, Scene, StageMeta, TierMeta } from '../types'

/**
 * 框架层：业务流八段、硅碳四档、M0–M4、结构性效率对照、十倍的定义。
 *
 * 这页要回答的是「未来的 AI 电商公司长什么样」，所以主坐标是**硅基 / 碳基分工**，
 * 分组是**业务流的段落**而不是部门 —— 「不再以部门和岗位逻辑分工」是这页的第一句话。
 * M0–M4 与五步法留着，但压成「从哪来、到哪去」的注脚，不占主视觉。
 */

export const COMPANY = {
  name: '样板电商',
  /** 全局标注，页面各处复用 */
  disclaimer: '样板数据 · 虚构公司 · 不含业绩数字',
  /** 整套逻辑的脊椎 */
  spine: ['经营结果', '关键指标', '关键工作', 'AI 改造', '数据验证'],
}

/**
 * 硅碳四档 —— 全页主坐标。
 * 冷色归硅基，暖色归碳基：不看文字也能一眼分出这块归机器还是归人。
 */
export const TIERS: TierMeta[] = [
  {
    key: 'agent-solo',
    label: '硅基独立',
    short: '硅基独立',
    desc: '智能体自己跑完整段，没有人参与过程。人只在结果异常时被叫醒。',
    token: 'solo',
  },
  {
    key: 'agent-human',
    label: '硅基主导 · 碳基把关',
    short: '硅基主导',
    desc: '智能体出活，人过一眼再放行。人的动作从「做」变成「否决」。',
    token: 'lead',
  },
  {
    key: 'human-agent',
    label: '碳基主导 · 硅基外脑',
    short: '碳基主导',
    desc: '人拿主意，智能体铺数据、列选项、算后果。判断权仍在人手里。',
    token: 'assist',
  },
  {
    key: 'human-only',
    label: '只能碳基',
    short: '只能人做',
    desc: '要担责、要面谈、要到现场、要下注。这部分不会被让出去，也不该被让出去。',
    token: 'human',
  },
]

/**
 * 业务流的八段。**这不是部门**：它是一件商品从「该不该做」走到「谁来接着做」的完整路径。
 * 顺序就是货真价实的先后顺序，上一段的产出是下一段的输入。
 */
export const STAGES: StageMeta[] = [
  { key: 'product', label: '选品开品', caption: '做什么，凭什么相信它能卖' },
  { key: 'operation', label: '策划与定位', caption: '卖给谁，用哪句话打动他，卖多少钱' },
  { key: 'design', label: '视觉与设计', caption: '做出能被测的图，而不是完美的图' },
  { key: 'media', label: '内容与投放', caption: '把一条成功素材变成一条生产线' },
  { key: 'service', label: '客服履约', caption: '接住每一个找上门的人' },
  { key: 'warehouse', label: '仓储物流', caption: '货在哪、还剩多少、什么时候补' },
  { key: 'finance', label: '财务结算', caption: '钱从哪来、去哪了、哪款真赚钱' },
  { key: 'people', label: '组织与人才', caption: '还需要谁，怎么让他第一天就跑起来' },
]

/** M0–M4：这页只把它当注脚，用来说明「未来态是从哪一步走到的」。 */
export const LEVELS: MaturityMeta[] = [
  {
    key: 'M0',
    stage: '人工完成',
    label: '业务靠人跑，经验跟着人走',
    desc: '一件事从头到尾靠人重新理解一遍。',
    token: 'm0',
  },
  {
    key: 'M1',
    stage: '个人提效',
    label: '个人变快了，公司没有变强',
    desc: '有人在用 AI，但方法和标准还留在个人电脑里。',
    token: 'm1',
  },
  {
    key: 'M2',
    stage: '复制判断',
    label: '把一个高手的判断复制给更多人',
    desc: '高手的判断被做成能力模块，普通人可以稳定调用。',
    token: 'm2',
  },
  {
    key: 'M3',
    stage: '工作串联',
    label: '一项工作的完成方式变了',
    desc: '上一步的结果，能够成为下一步的标准输入。',
    token: 'm3',
  },
  {
    key: 'M4',
    stage: '组织沉淀',
    label: '能力属于组织，不属于个人',
    desc: '员工进入一个入口，调用的是组织已经沉淀的标准、案例与反馈。',
    token: 'm4',
  },
]

/** 改造前的部门编制 —— 只在「前后对比」视图里出现，用来让人看见旧的分工方式。 */
export const LEGACY_DEPTS: { id: string; name: string; note: string }[] = [
  { id: 'boss', name: '老板', note: '什么都得亲自过一遍' },
  { id: 'product', name: '产品部', note: '找款、报款、跟样' },
  { id: 'supply', name: '供应链 / 仓储', note: '寻源、打样、备货、发货' },
  { id: 'ops', name: '运营部', note: '上架、改价、报活动、写评价' },
  { id: 'design', name: '设计部', note: '主图、详情页、活动页' },
  { id: 'content', name: '内容组', note: '选题、编导、拍摄、剪辑' },
  { id: 'traffic', name: '投放 / BD', note: '建计划、盯盘、谈达人' },
  { id: 'service', name: '客服组', note: '三班倒，重复回答同样的问题' },
  { id: 'backoffice', name: '财务 / 人事', note: '对账、报税、招聘、带教' },
]

/**
 * 每个场景在「改造前」归哪个部门。
 *
 * 用规则推导而不是在 60 条数据上各写一个字段：规则本身就是要讲的内容 ——
 * 老板那一格里的五件事来自四个不同的业务段落，这正是「部门制看不见流程」的样子。
 */
export function resolveLegacyDept(scene: Scene): string {
  if ([3, 8, 56, 59, 60].includes(scene.code)) return 'boss'
  if (scene.code === 6) return 'supply'
  if ([32, 33, 34].includes(scene.code)) return 'traffic'

  switch (scene.stage) {
    case 'product':
      return 'product'
    case 'operation':
      return 'ops'
    case 'design':
      return 'design'
    case 'media':
      return 'content'
    case 'service':
      return 'service'
    case 'warehouse':
      return 'supply'
    case 'finance':
    case 'people':
    default:
      return 'backoffice'
  }
}

/**
 * 效率为什么会变 —— 用结构性对照说，不用编造的数字说。
 *
 * 这四条才是「效率大大提升」的真实机制：省下来的不是某一步的秒数，
 * 是等待、返工、重复解释和一次性消耗这四样东西整体消失了。
 */
export const STRUCTURAL_SHIFTS = [
  {
    key: 'serial',
    before: '串行等待',
    after: '并行铺开',
    body: '过去一件事要排上一个人的档期；现在同一时间可以铺开很多个方向，一起进测试。',
  },
  {
    key: 'perfect',
    before: '先做完美',
    after: '先做可测',
    body: '过去把一张图打磨到老板点头；现在先出一批方向，让真实数据去挑，再回来打磨赢的那个。',
  },
  {
    key: 'explain',
    before: '反复解释',
    after: '一次固化',
    body: '过去高手的判断每次都要口头重讲一遍；现在写成标准，第二个人当天就能用同一把尺子。',
  },
  {
    key: 'oneoff',
    before: '一次性消耗',
    after: '持续沉淀',
    body: '过去复盘做完就归档；现在每一次结果都回写成下一轮的约束，跑得越久越准。',
  },
]

/**
 * 「十倍」的定义。它是四个乘数的乘法效应，**不是一个统一的营收承诺**。
 * 这也是这页从头到尾不写金额、人数和百分比的原因。
 */
export const TENX_MULTIPLIERS = [
  { label: '产能', desc: '同样的人，一轮能产出更多可用的东西' },
  { label: '测试次数', desc: '试错成本降下来，才谈得上多测几版' },
  { label: '反馈速度', desc: '结果多久能回到下一轮生产' },
  { label: '能力复制效率', desc: '一个高手的判断，多久能让第二个人用上' },
]

/** 结果图五步闭环：找 · 拆 · 改 · 测 · 留。这是每一个场景内部的运转方式。 */
export const LOOP_STEPS: LoopStep[] = [
  { key: 'find', label: '找', desc: '找到已经被结果验证的样本' },
  { key: 'split', label: '拆', desc: '拆出真正起作用的成功结构' },
  { key: 'change', label: '改', desc: '改成值得验证的新假设' },
  { key: 'test', label: '测', desc: '交给真实数据完成检验' },
  { key: 'keep', label: '留', desc: '把有效结果沉淀为新标准' },
]

/** 技术选型阶梯。智能体解决节点，Skill 固化方法，工作流负责把结果交付出来。 */
export const CARRIER_LADDER = ['Prompt', 'Skills / Agent', '工作流', '定制开发', '私有化平台']

/** 怎么走到这一步：场景落地五步法。口诀：进组织 → 定首战 → 做 V0.1 → 跑指标 → 变资产。 */
export const DELIVERY_STEPS: DeliveryStep[] = [
  {
    key: 'enter',
    index: 1,
    title: '组织进入',
    lever: '授权 + 主责人 + 节奏',
    actions: [],
    artifacts: [],
  },
  { key: 'scene', index: 2, title: '定场景', lever: '找 · 筛 · 锁', actions: [], artifacts: [] },
  {
    key: 'plan',
    index: 3,
    title: '定方案',
    lever: '标准 + 载体 + 边界 + 验证',
    actions: [],
    artifacts: [],
  },
  { key: 'loop', index: 4, title: '跑闭环', lever: '真实使用反推版本', actions: [], artifacts: [] },
  {
    key: 'asset',
    index: 5,
    title: '沉淀复制',
    lever: '局部成功变组织能力',
    actions: [],
    artifacts: [],
  },
]

/** 一条必须说出口的反面提醒：改造一个场景，会把压力推到它的下一个场景。 */
export const BOTTLENECK_WARNING = {
  title: '上游变快，下游会堵',
  body:
    '把某一段的产能提上来，公司未必整体变快 —— 下一段接不住，快出来的东西就堆在中间。' +
    '所以这张图要横着看一整条流，而不是竖着挑一个部门。',
}

/** 这页的终点：带走一张可以动手的首战图。 */
export const FIRST_BATTLE_MAP = {
  title: '《30 天 AI 首战改造图》',
  items: [
    '一个值得改变的关键指标',
    '一条影响指标的业务流片段',
    '一组清晰的硅碳责任',
    '一套可核验的验收方式',
  ],
}
