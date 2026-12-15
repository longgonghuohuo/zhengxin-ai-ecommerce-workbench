import type { AgentCard, HumanRole, MaturityLevel, Scene, SplitTier, StageKey } from '../types'
import { SCENES } from './scenes'
import { AGENTS, HUMAN_ROLES } from './staff'
import { LEGACY_DEPTS, LEVELS, STAGES, TIERS, resolveLegacyDept } from './framework'

export {
  BOTTLENECK_WARNING,
  CARRIER_LADDER,
  COMPANY,
  DELIVERY_STEPS,
  FIRST_BATTLE_MAP,
  LEGACY_DEPTS,
  LEVELS,
  LOOP_STEPS,
  STAGES,
  STRUCTURAL_SHIFTS,
  TENX_MULTIPLIERS,
  TIERS,
  resolveLegacyDept,
} from './framework'
export { SCENES } from './scenes'
export { AGENTS, HUMAN_ROLES } from './staff'

/** 按业务流段落分组的场景。顺序即业务流顺序，上一段的产出是下一段的输入。 */
export const SCENES_BY_STAGE: { stage: StageKey; scenes: Scene[] }[] = STAGES.map((stage) => ({
  stage: stage.key,
  scenes: SCENES.filter((scene) => scene.stage === stage.key),
}))

/** 按改造前的部门分组 —— 只给「前后对比」视图用。 */
export const SCENES_BY_LEGACY_DEPT: { id: string; name: string; note: string; scenes: Scene[] }[] =
  LEGACY_DEPTS.map((legacy) => ({
    ...legacy,
    scenes: SCENES.filter((scene) => resolveLegacyDept(scene) === legacy.id),
  }))

/** 硅碳四档的场景计数。图例直接用它，不手写数字。 */
export const TIER_COUNTS: Record<SplitTier, number> = TIERS.reduce(
  (acc, tier) => {
    acc[tier.key] = SCENES.filter((s) => s.split === tier.key).length
    return acc
  },
  {} as Record<SplitTier, number>
)

/** 各 M 级的场景计数，供路径条使用。 */
export const LEVEL_COUNTS: Record<MaturityLevel, number> = LEVELS.reduce(
  (acc, level) => {
    acc[level.key] = SCENES.filter((s) => s.level === level.key).length
    return acc
  },
  {} as Record<MaturityLevel, number>
)

/** 硅基接手的场景数（前两档）。 */
export const SILICON_SCENE_COUNT = TIER_COUNTS['agent-solo'] + TIER_COUNTS['agent-human']

/** 只能人做的场景 —— 这张图上最该被讲的一组。 */
export const HUMAN_ONLY_SCENES = SCENES.filter((s) => s.split === 'human-only')

/** 智能体承接的场景，从 agentId 反推，不手写编号清单。 */
export const AGENT_SCENES: (AgentCard & { sceneCodes: number[] })[] = AGENTS.map((agent) => ({
  ...agent,
  sceneCodes: SCENES.filter((s) => s.agentId === agent.id).map((s) => s.code),
}))

/** 碳基岗位覆盖的场景：同段落且人主责的两档。 */
export const HUMAN_SCENES: (HumanRole & { sceneCodes: number[] })[] = HUMAN_ROLES.map((role) => ({
  ...role,
  sceneCodes: SCENES.filter(
    (s) => s.stage === role.stage && (s.split === 'human-only' || s.split === 'human-agent')
  ).map((s) => s.code),
}))

export const TOTAL_SCENE_COUNT = SCENES.length

export const STAGE_BY_KEY = new Map(STAGES.map((s) => [s.key, s]))
export const TIER_BY_KEY = new Map(TIERS.map((t) => [t.key, t]))
export const LEVEL_BY_KEY = new Map(LEVELS.map((l) => [l.key, l]))
export const AGENT_BY_ID = new Map(AGENTS.map((a) => [a.id, a]))

/** 业务流的全局顺序（按 code），接力播放按它走。 */
export const FLOW_ORDER = [...SCENES].sort((a, b) => a.code - b.code)

/**
 * 走完整条业务流，接力棒在硅碳之间换手的次数。
 * 从 split 序列算出来，不手写 —— 改任何一棒的责任归属，这个数字会自己跟着变。
 */
export const HANDOFF_COUNT = FLOW_ORDER.reduce((count, scene, index) => {
  if (index === 0) return count
  const prevIsSilicon =
    FLOW_ORDER[index - 1].split === 'agent-solo' || FLOW_ORDER[index - 1].split === 'agent-human'
  const currIsSilicon = scene.split === 'agent-solo' || scene.split === 'agent-human'
  return prevIsSilicon === currIsSilicon ? count : count + 1
}, 0)
