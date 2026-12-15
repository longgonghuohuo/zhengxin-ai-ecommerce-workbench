const compactIdentity = (value: string, fallback: string) => {
  const normalized = value.replace(/\s+/g, ' ').trim() || fallback
  return normalized.length > 36 ? `${normalized.slice(0, 36)}…` : normalized
}

export const inferJobIdentity = (jdText: string) => {
  const titleMatch = jdText.match(/(?:岗位名称|职位名称|应聘岗位)\s*[:：]\s*([^\n]+)/i)
  const departmentMatch = jdText.match(/(?:所属部门|部门)\s*[:：]\s*([^\n]+)/i)
  const firstLine = jdText
    .split('\n')
    .map((line) => line.trim())
    .find((line) => line && line.length <= 36 && !/[：:]/.test(line))

  return {
    title: compactIdentity(titleMatch?.[1] ?? firstLine ?? '', '待定岗位'),
    department: compactIdentity(departmentMatch?.[1] ?? '', '待定部门'),
  }
}
