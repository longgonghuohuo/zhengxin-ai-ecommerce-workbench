const AGENT_CATEGORY_MANAGER_AUTHORITY_IDS: ReadonlySet<number> = new Set([888, 1112, 8886, 9999])

export const canManageAgentCategories = (authorityID?: number): boolean =>
  authorityID != null && AGENT_CATEGORY_MANAGER_AUTHORITY_IDS.has(authorityID)
