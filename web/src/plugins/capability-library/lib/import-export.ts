import { dump, load } from 'js-yaml'
import type {
  CapabilityAsset,
  CapabilityAssetInput,
  CapabilityImportEnvelope,
  ClientPlan,
} from '../types'
import { CAPABILITY_CUSTOMER_PROFILES } from './capability-taxonomy'

const MARKDOWN_SCHEMA = 'nuwa-capability/v1'
const JSON_SCHEMA = 'nuwa-capability-library/v1'

type MarkdownMetadata = Omit<CapabilityAssetInput, 'assetUUID' | 'masterContent' | 'files'> & {
  schema: typeof MARKDOWN_SCHEMA
}

const asString = (value: unknown) => (typeof value === 'string' ? value.trim() : '')

const asStringList = (value: unknown): string[] => {
  if (!Array.isArray(value)) return []
  return [...new Set(value.map(asString).filter(Boolean))]
}

const normalizeFilePath = (value: unknown): string => {
  const rawPath = asString(value).replace(/\\/g, '/')
  const segments = rawPath.split('/')
  if (!rawPath || rawPath.startsWith('/') || segments.includes('..')) {
    throw new Error(`Skill 文件路径非法：${asString(value) || '空路径'}`)
  }
  const normalizedPath = segments.filter((segment: string) => segment && segment !== '.').join('/')
  if (!normalizedPath) throw new Error(`Skill 文件路径非法：${asString(value) || '空路径'}`)
  return normalizedPath
}

const normalizeAssetInput = (value: unknown, index = 0): CapabilityAssetInput => {
  if (!value || typeof value !== 'object') {
    throw new Error(`第 ${index + 1} 条能力数据格式错误`)
  }
  const raw = value as Record<string, unknown>
  const name = asString(raw.name)
  const assetType = asString(raw.assetType).toLowerCase()
  const masterContent = typeof raw.masterContent === 'string' ? raw.masterContent.trim() : ''
  if (!name) throw new Error(`第 ${index + 1} 条能力名称不能为空`)
  if (assetType !== 'agent' && assetType !== 'skill') {
    throw new Error(`第 ${index + 1} 条能力类型必须是 agent 或 skill`)
  }
  if (!masterContent) throw new Error(`第 ${index + 1} 条能力母版不能为空`)

  const files = Array.isArray(raw.files)
    ? raw.files.map((file, fileIndex) => {
        if (!file || typeof file !== 'object') {
          throw new Error(`第 ${index + 1} 条能力第 ${fileIndex + 1} 个文件格式错误`)
        }
        const fileRecord = file as Record<string, unknown>
        return {
          path: normalizeFilePath(fileRecord.path),
          content: typeof fileRecord.content === 'string' ? fileRecord.content : '',
        }
      })
    : []

  return {
    assetUUID: asString(raw.assetUUID) || undefined,
    name,
    assetType,
    businessModule: asString(raw.businessModule),
    scene: asString(raw.scene),
    primaryCategory: asString(raw.primaryCategory),
    secondaryCategory: asString(raw.secondaryCategory),
    description: asString(raw.description),
    problem: asString(raw.problem),
    input: asString(raw.input),
    output: asString(raw.output),
    platforms: asStringList(raw.platforms),
    tags: asStringList(raw.tags),
    masterContent,
    files,
    internalNote: asString(raw.internalNote),
    sourceAgentUUID: asString(raw.sourceAgentUUID) || null,
    sourceSkillID:
      typeof raw.sourceSkillID === 'number' && Number.isFinite(raw.sourceSkillID)
        ? raw.sourceSkillID
        : null,
    status: raw.status === 0 ? 0 : 1,
  }
}

export const exportCapabilityMarkdown = (asset: CapabilityAssetInput): string => {
  const normalized = normalizeAssetInput(asset)
  const frontMatter: MarkdownMetadata = {
    schema: MARKDOWN_SCHEMA,
    name: normalized.name,
    assetType: normalized.assetType,
    businessModule: normalized.businessModule,
    scene: normalized.scene,
    primaryCategory: normalized.primaryCategory,
    secondaryCategory: normalized.secondaryCategory,
    description: normalized.description,
    problem: normalized.problem,
    input: normalized.input,
    output: normalized.output,
    platforms: normalized.platforms,
    tags: normalized.tags,
    internalNote: normalized.internalNote,
    sourceAgentUUID: normalized.sourceAgentUUID,
    sourceSkillID: normalized.sourceSkillID,
    status: normalized.status,
  }
  return `---\n${dump(frontMatter, { lineWidth: -1, noRefs: true }).trimEnd()}\n---\n\n${normalized.masterContent.trim()}\n`
}

export const parseCapabilityMarkdown = (content: string): CapabilityAssetInput => {
  const match = content.replace(/^\uFEFF/, '').match(/^---\r?\n([\s\S]*?)\r?\n---\r?\n?([\s\S]*)$/)
  if (!match) throw new Error('Markdown 缺少有效的 front matter')
  const metadata = load(match[1])
  if (!metadata || typeof metadata !== 'object') throw new Error('Markdown 元数据格式错误')
  const record = metadata as Record<string, unknown>
  if (record.schema !== MARKDOWN_SCHEMA) {
    throw new Error(`不支持的 Markdown schema：${String(record.schema ?? '')}`)
  }
  return normalizeAssetInput({ ...record, masterContent: match[2], files: [] })
}

export const exportCapabilityJSON = (assets: CapabilityAssetInput[]): string => {
  const envelope: CapabilityImportEnvelope = {
    schema: JSON_SCHEMA,
    exportedAt: new Date().toISOString(),
    assets: assets.map((asset, index) => normalizeAssetInput(asset, index)),
  }
  return `${JSON.stringify(envelope, null, 2)}\n`
}

export const parseCapabilityImport = (
  content: string,
  fileName: string
): CapabilityImportEnvelope => {
  if (fileName.toLowerCase().endsWith('.md') || fileName.toLowerCase().endsWith('.markdown')) {
    return { schema: JSON_SCHEMA, assets: [parseCapabilityMarkdown(content)] }
  }
  let value: unknown
  try {
    value = JSON.parse(content.replace(/^\uFEFF/, ''))
  } catch (error) {
    throw new Error(`JSON 解析失败：${error instanceof Error ? error.message : String(error)}`)
  }
  if (!value || typeof value !== 'object') throw new Error('JSON 导入内容必须是对象')
  const envelope = value as Record<string, unknown>
  if (envelope.schema !== JSON_SCHEMA) {
    throw new Error(`不支持的 JSON schema：${String(envelope.schema ?? '')}`)
  }
  if (!Array.isArray(envelope.assets) || envelope.assets.length === 0) {
    throw new Error('JSON assets 必须是非空数组')
  }
  return {
    schema: JSON_SCHEMA,
    exportedAt: asString(envelope.exportedAt) || undefined,
    assets: envelope.assets.map((asset, index) => normalizeAssetInput(asset, index)),
  }
}

export const exportClientPlanMarkdown = (plan: ClientPlan): string => {
  const context = plan.matchContext
  const profileLabels = (context?.customerProfiles ?? []).map(
    (profileID) =>
      CAPABILITY_CUSTOMER_PROFILES.find((profile) => profile.id === profileID)?.label ?? profileID
  )
  const stageLabels = { diagnosis: '诊断中', pilot: '首战试点', iteration: '迭代扩展' }
  const lines = [
    `# ${plan.customerName} · AI 能力方案`,
    '',
    `- 客户情况：${plan.customerContext || '待补充'}`,
    `- 专家诊断：${plan.diagnosis || '待补充'}`,
    `- 客户类型：${profileLabels.join('、') || '待补充'}`,
    `- 渠道平台：${context?.platforms?.join('、') || '待补充'}`,
    `- 问题模块：${context?.businessModules?.join('、') || '待补充'}`,
    `- S 级首战：${context?.primaryScene || '待确认'}`,
    `- 后续场景：${context?.scenes?.filter((scene) => scene !== context.primaryScene).join('、') || '待补充'}`,
    `- 客户品类：${[...(context?.primaryCategories ?? []), ...(context?.secondaryCategories ?? [])].join(' / ') || '待补充'}`,
    `- 产品对象：${context?.products?.join('、') || '待补充'}`,
    `- 当前阶段：${context?.currentStage ? stageLabels[context.currentStage] : '待补充'}`,
    `- 负责人：${context?.owner || '待补充'}`,
    `- 成功指标：${context?.successMetric || '待补充'}`,
    `- 现有资料：${context?.availableMaterials || '待补充'}`,
    `- 方案状态：${plan.status === 'ready' ? '可交付' : '草稿'}`,
    '',
  ]
  ;(plan.items ?? []).forEach((item, index) => {
    lines.push(
      `## ${index + 1}. ${item.assetName}`,
      '',
      `- 类型：${item.assetType === 'agent' ? 'Agent' : 'Skill'}`,
      `- 模块：${item.businessModule || '未分类'} / ${item.scene || '未分类'}`,
      `- 品类：${[item.primaryCategory, item.secondaryCategory].filter(Boolean).join(' / ') || '通用/待补充'}`,
      `- 优先级：${item.priority || '待确认'}`,
      `- 解决问题：${item.problem || '待补充'}`,
      `- 推荐理由：${item.reason || '待补充'}`,
      `- 需要输入：${item.input || '待补充'}`,
      `- 预期输出：${item.output || '待补充'}`,
      `- 标签：${(item.tags ?? []).join('、') || '无'}`,
      `- 陪跑备注：${item.note || '待补充'}`,
      '',
      '### 客户适配稿',
      '',
      '```text',
      item.adaptedContent,
      '```',
      ''
    )
  })
  return `${lines.join('\n').trim()}\n`
}

const escapeCSV = (value: unknown) => `"${String(value ?? '').replace(/"/g, '""')}"`

export const exportClientPlanCSV = (plan: ClientPlan): string => {
  const profileLabels = (plan.matchContext?.customerProfiles ?? []).map(
    (profileID) =>
      CAPABILITY_CUSTOMER_PROFILES.find((profile) => profile.id === profileID)?.label ?? profileID
  )
  const stageLabels = { diagnosis: '诊断中', pilot: '首战试点', iteration: '迭代扩展' }
  const headers = [
    '客户',
    '客户情况',
    '专家诊断',
    '客户类型',
    '渠道平台',
    'S级首战',
    '产品对象',
    '当前阶段',
    '陪跑负责人',
    '成功指标',
    '现有资料',
    '优先级',
    '模块',
    '场景',
    '一级品类',
    '二级品类',
    '类型',
    '能力名称',
    '推荐理由',
    '输入',
    '输出',
    '标签',
    '客户适配稿',
    '陪跑备注',
  ]
  const rows = (plan.items ?? []).map((item) => [
    plan.customerName,
    plan.customerContext,
    plan.diagnosis,
    profileLabels.join('、'),
    plan.matchContext?.platforms?.join('、'),
    plan.matchContext?.primaryScene,
    plan.matchContext?.products?.join('、'),
    plan.matchContext?.currentStage ? stageLabels[plan.matchContext.currentStage] : '',
    plan.matchContext?.owner,
    plan.matchContext?.successMetric,
    plan.matchContext?.availableMaterials,
    item.priority,
    item.businessModule,
    item.scene,
    item.primaryCategory,
    item.secondaryCategory,
    item.assetType === 'agent' ? 'Agent' : 'Skill',
    item.assetName,
    item.reason,
    item.input,
    item.output,
    (item.tags ?? []).join('、'),
    item.adaptedContent,
    item.note,
  ])
  return `\uFEFF${[headers, ...rows].map((row) => row.map(escapeCSV).join(',')).join('\r\n')}\r\n`
}

export const toCapabilityInput = (asset: CapabilityAsset): CapabilityAssetInput =>
  normalizeAssetInput({
    assetUUID: asset.assetUUID,
    name: asset.name,
    assetType: asset.assetType,
    businessModule: asset.businessModule,
    scene: asset.scene,
    primaryCategory: asset.primaryCategory,
    secondaryCategory: asset.secondaryCategory,
    description: asset.description,
    problem: asset.problem,
    input: asset.input,
    output: asset.output,
    platforms: asset.platforms ?? [],
    tags: asset.tags ?? [],
    masterContent: asset.masterContent,
    files: asset.files ?? [],
    internalNote: asset.internalNote,
    sourceAgentUUID: asset.sourceAgentUUID,
    sourceSkillID: asset.sourceSkillID,
    status: asset.status,
  })

export const downloadTextFile = (
  filename: string,
  content: string,
  type = 'text/plain;charset=utf-8'
): void => {
  const url = URL.createObjectURL(new Blob([content], { type }))
  const anchor = document.createElement('a')
  anchor.href = url
  anchor.download = filename
  document.body.append(anchor)
  anchor.click()
  anchor.remove()
  window.setTimeout(() => URL.revokeObjectURL(url), 0)
}
