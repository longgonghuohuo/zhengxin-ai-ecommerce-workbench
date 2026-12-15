export interface SkillTool {
  key: string
  label: string
}

export interface SkillMeta {
  name: string
  description: string
  allowedTools: string
  context: string
  agent: string
}

export interface SkillDetail {
  tool: string
  skill: string
  meta: SkillMeta
  markdown: string
  scripts: string[]
  resources: string[]
  references: string[]
  templates: string[]
}

export interface SkillSaveRequest {
  tool: string
  skill: string
  meta: SkillMeta
  markdown: string
  syncTools?: string[]
}

export interface SkillFilePayload {
  tool: string
  skill: string
  fileName: string
}

export interface SkillFileSavePayload extends SkillFilePayload {
  content: string
}

export interface SkillScriptCreatePayload {
  tool: string
  skill: string
  fileName: string
  scriptType: string
}

export interface SkillMarkdownCreatePayload {
  tool: string
  skill: string
  fileName: string
}

export interface SkillFileCreateResponse {
  fileName: string
  content: string
}

export interface SkillGlobalConstraintResponse {
  content: string
  exists: boolean
}

export interface SkillGlobalConstraintSavePayload {
  tool: string
  content: string
  syncTools?: string[]
}

export type SkillFileKind = 'script' | 'resource' | 'reference' | 'template'
