/**
 * AI 组织沙盘的领域类型。
 *
 * 坐标系严格对齐课件（《企业AI10倍增长改造》直播稿 + 第11期 AI 经营提效班主课件）：
 *   纵轴 = M0–M4 成熟度，横轴 = 场景落地五步法，判据 = 业务指标是否发生可证明的变化。
 *
 * 本插件不落库、不走接口，数据全部是 data/ 下的静态样板数据，所以没有 request / response 类型。
 */

/** M0–M4 企业 AI 成熟度。课件原文：M0 靠人 → M1 人用AI → M2 AI复制能力 → M3 AI串联工作 → M4 组织拥有能力。 */
export type MaturityLevel = 'M0' | 'M1' | 'M2' | 'M3' | 'M4'

/** 部门。沿用课件 M0 页里列出的部门集合。 */
export type StageKey =
  'product' | 'operation' | 'design' | 'media' | 'service' | 'warehouse' | 'finance' | 'people'

/**
 * 人机责任。课件《30天AI首战改造图》四要素之一就是「一组清晰的人机责任」，
 * 所以它是场景的一个属性，不是整张图的主坐标 —— 主坐标是 M 级和指标。
 */
export type SplitTier = 'agent-solo' | 'agent-human' | 'human-agent' | 'human-only'

export interface MaturityMeta {
  key: MaturityLevel
  /** 课件里的短标签：人工完成 / 个人提效 / 复制判断 / 工作串联 / 组织沉淀 */
  stage: string
  /** 课件里的完整说法 */
  label: string
  /** 这一层到底解决了什么、还没解决什么 */
  desc: string
  /** CSS 变量名后缀 */
  token: string
}

export interface StageMeta {
  key: StageKey
  label: string
  /** 这个部门在这家样板公司里主要对什么负责 */
  caption: string
}

export interface TierMeta {
  key: SplitTier
  label: string
  short: string
  desc: string
  token: string
}

/**
 * 一个业务场景 —— 沙盘的最小单位。
 *
 * 课件对「场景」给了严格定义：**岗位 × 业务情境 × 真实输入 × 明确输出 × 业务指标**，
 * 并明确「场景不是一个部门，也不是一个工具，而是可被真实验证的业务动作」。
 * 下面 role/context/input/output/metric 五个字段就是这五个要素，缺一不可。
 *
 * blocker/capability/aiLift/verify 对应课件贯穿所有案例的五列表：
 * 关键指标 | 当前卡点 | 核心能力 | AI提效 | 验证结果。
 */
export interface Scene {
  id: string
  /** 全局序号，页面上显示为场景编号 */
  code: number
  stage: StageKey
  name: string
  /** 现状 M 级 */
  level: MaturityLevel
  /** 值得推到的下一级。等于现状表示这一轮不动它。 */
  target: MaturityLevel
  /** 人机责任 */
  split: SplitTier

  // —— 场景五要素 ——
  role: string
  context: string
  input: string
  output: string
  metric: string

  // —— 五列表 ——
  blocker: string
  capability: string
  aiLift: string
  verify: string

  /** 承接这个场景的智能体 id，纯人工场景为 undefined */
  agentId?: string
}

/** 智能体。课件：「智能体解决节点，Skill 固化方法，工作流负责把结果交付出来」。 */
export interface AgentCard {
  id: string
  name: string
  codename: string
  stage: StageKey
  /** 它固化的是谁的判断 —— 课件 M2 的核心：把高手的判断变成普通人可稳定调用的能力 */
  extracts: string
  /** 技术载体：Prompt / Skill / Agent / 工作流 */
  carrier: string
  /** 不可越界的地方 */
  boundary: string
}

/** 碳基岗位。只描述职责变化，不写人数。 */
export interface HumanRole {
  id: string
  stage: StageKey
  title: string
  /** 改造前这个岗位每天在做什么 */
  before: string
  /** 改造后他真正该做什么 */
  after: string
}

/** 五步法的一步。 */
export interface DeliveryStep {
  key: string
  index: number
  title: string
  /** 抓手 */
  lever: string
  /** 关键动作 */
  actions: string[]
  /** 产出物 */
  artifacts: string[]
}

/** 结果图五步闭环：找 · 拆 · 改 · 测 · 留。 */
export interface LoopStep {
  key: string
  label: string
  desc: string
}

/** 沙盘的五个视图。galaxy 同时是开场与待机屏。 */
export type SandboxView = 'galaxy' | 'flow' | 'contrast' | 'org' | 'tenx'
