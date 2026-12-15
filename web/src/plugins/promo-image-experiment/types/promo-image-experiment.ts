import type { PageInfo } from '@/types'

/** 判定五态。只追加不删除：loser 与 no_conclusion 同样是证据资产。 */
export type PromoVerdict = 'pending' | 'winner' | 'loser' | 'no_conclusion' | 'invalid_test'

/** 守门指标（加购率 / 成交转化率 / GMV）检查结果。 */
export type PromoGuardrail = 'pass' | 'fail' | 'missing'

export type PromoExperimentStatus = 'draft' | 'running' | 'settled' | 'invalid'

/** 本插件不生成图片，所以没有 generating 这类中间态。 */
export type PromoVariantStatus = 'draft' | 'in_test' | 'settled'

export type PromoVariantRole = 'control' | 'challenger'

/** 单变量枚举：一张候选图只承担一个主假设。 */
export type PromoChangedElement =
  | 'audience'
  | 'scene_painpoint'
  | 'selling_point'
  | 'proof'
  | 'visual_hierarchy'
  | 'copy'
  | 'promo_position'

export type PromoIntakeKind = 'excel' | 'images' | 'text' | 'metrics'

export type PromoIntakeStatus =
  | 'parsing'
  | 'awaiting_confirm'
  | 'confirmed'
  | 'rejected'
  | 'failed'

export type PromoIssueKind =
  | 'uctr_mismatch'
  | 'duplicate_snapshot'
  | 'small_sample'
  | 'missing_field'
  | 'unmapped_image'

export type PromoPowerVerdict = 'ok' | 'underpowered'

export type PromoEvidenceLevel = 'single' | 'compound'

export interface PromoProductFacts {
  colors: string
  material: string
  spec: string
  quantity: string
  accessories: string
  packaging: string
  verifiedSellingPoints: string[]
  forbiddenClaims: string[]
}

export interface PromoProduct {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  orgId: number | null
  ownerId: number
  platform: string
  sku: string
  name: string
  category: string
  facts: PromoProductFacts
  baselineUctr: number
}

export interface PromoExperimentConditions {
  keywords: string
  trafficFrom: string
  placement: string
  audience: string
  price: string
  promotion: string
  stock: string
  competition: string
}

export interface PromoExperimentJudgement {
  targetAudience: string
  buyer: string
  user: string
  coreScene: string
  painPoint: string
  sellingPoint: string
}

export interface PromoPowerCheck {
  baselineUctr: number
  mdePt: number
  requiredUvPerArm: number
  projectedUvPerArm: number
  detectableLiftPt: number
  armCount: number
  verdict: PromoPowerVerdict
  note: string
}

export interface PromoExperiment {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  orgId: number | null
  ownerId: number
  productId: number | null
  name: string
  hypothesis: string
  windowStart?: string
  windowEnd?: string
  minDays: number
  trafficSplit: Record<string, number>
  conditions: PromoExperimentConditions
  judgement: PromoExperimentJudgement
  powerCheck: PromoPowerCheck
  comparisonCount: number
  status: PromoExperimentStatus
  settledAt?: string
}

export interface PromoVariant {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  orgId: number | null
  ownerId: number
  experimentId: number
  position: number
  label: string
  role: PromoVariantRole
  assetId: number
  sourcePlanId?: number
  sourceTaskId?: number
  inheritedFromRef: string
  changedFromRef: string
  sourceImagePrompt: string
  changedElement: PromoChangedElement | ''
  changedDetail: string
  fixedElements: string[]
  evidenceLevel: PromoEvidenceLevel
  impressionPv: number
  impressionUv: number
  clickPv: number
  clickUv: number
  addToCartRate: number
  conversionRate: number
  gmv: number
  metricSource: string
  metricFilledAt?: string
  uctr: number
  liftPt: number
  zScore: number
  pValue: number
  guardrailResult: PromoGuardrail
  verdict: PromoVerdict
  verdictReason: string
  status: PromoVariantStatus
  errorMessage: string
  startedAt?: string
  finishedAt?: string
}

export interface PromoIntakeIssue {
  kind: PromoIssueKind
  row: number
  detail: string
}

export interface PromoParsedVariant {
  row: number
  label: string
  role: PromoVariantRole
  imageRef: string
  assetId: number
  trafficSplit: number
  impressionPv: number
  impressionUv: number
  clickPv: number
  clickUv: number
  sheetUctr: number
  feedback: string
}

export interface PromoParsedExperiment {
  name: string
  sku: string
  windowRaw: string
  windowStart?: string
  windowEnd?: string
  analysis: string
  nextStep: string
  variants: PromoParsedVariant[]
}

export interface PromoIntakeParsedResult {
  sourceRows: number
  duplicateRows: number
  analysisRows: number
  experimentCount: number
  uniqueImages: number
  experiments: PromoParsedExperiment[]
}

export interface PromoIntake {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  orgId: number | null
  ownerId: number
  productId: number | null
  kind: PromoIntakeKind
  rawFileName: string
  rawText: string
  parsedResult: PromoIntakeParsedResult
  issues: PromoIntakeIssue[]
  status: PromoIntakeStatus
  errorMessage: string
  confirmedBy: number
  confirmedAt?: string
}

export interface CreatePromoProductRequest {
  platform: string
  sku: string
  name: string
  category: string
  facts: PromoProductFacts
}

export interface UpdatePromoProductRequest extends CreatePromoProductRequest {
  id: number
}

export interface PromoProductSearch extends PageInfo {
  keyword?: string
}

export interface CreatePromoIntakeInput {
  kind: PromoIntakeKind
  productId?: number
  rawText?: string
  file?: File
}

export interface PromoIntakeSearch extends PageInfo {
  status?: PromoIntakeStatus
}

export interface ConfirmPromoIntakeRequest {
  id: number
  productId: number
}

export interface CreatePromoExperimentRequest {
  productId: number
  name: string
  hypothesis: string
  windowStart?: string
  windowEnd?: string
  minDays?: number
  conditions: PromoExperimentConditions
  judgement: PromoExperimentJudgement
}

export interface UpdatePromoExperimentRequest extends CreatePromoExperimentRequest {
  id: number
}

export interface PromoExperimentSearch extends PageInfo {
  productId?: number
  status?: PromoExperimentStatus
  verdict?: PromoVerdict
}

export interface CheckPromoPowerRequest {
  baselineUctr: number
  mdePt: number
  armCount: number
  projectedTotalUv: number
}

export interface CreatePromoVariantRequest {
  experimentId: number
  assetId: number
  label: string
  role: PromoVariantRole
  changedElement?: PromoChangedElement
  changedDetail?: string
  fixedElements?: string[]
  singleVariable?: boolean
}

export interface FissionTaskOption {
  taskId: number
  direction: string
  rulePack: string
  status: string
  readyPlanCount: number
  createdAt: string
}

export interface FissionPlanOption {
  planId: number
  position: number
  title: string
  newFormula: string
  /** 该方案从参考爆款图继承的内容 —— 共有项，不能当成取胜原因 */
  inherited: string
  /** 该方案相对参考图变化的内容 */
  changed: string
  targetsWeakness: string
  generatedAssetId: number
}

export interface ImportFissionPlanItem {
  planId: number
  label: string
  role: PromoVariantRole
  changedElement?: PromoChangedElement
  changedDetail?: string
  fixedElements?: string[]
  /** 使用者确认「这一版相对对照组只改了这一项」，不勾则记为复合变化 */
  singleVariable: boolean
}

export interface ImportFissionPlansRequest {
  experimentId: number
  plans: ImportFissionPlanItem[]
}

export interface FillPromoMetricsRequest {
  id: number
  impressionPv?: number
  impressionUv: number
  clickPv?: number
  clickUv?: number
  addToCartRate?: number
  conversionRate?: number
  gmv?: number
}
