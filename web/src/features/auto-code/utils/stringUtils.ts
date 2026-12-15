// 字符串处理工具函数

// 转换为大写
export const toUpperCase = (str: string): string => {
  if (str.length === 0) return str
  return str.slice(0, 1).toUpperCase() + str.slice(1)
}

// 转换为小写
export const toLowerCase = (str: string): string => {
  if (str.length === 0) return str
  return str.slice(0, 1).toLowerCase() + str.slice(1)
}

// 转换为驼峰命名
export const toHump = (name: string): string => {
  return name
    .replace(/_(\w)/g, (_, letter) => letter.toUpperCase())
    .replace(/^(\w)/, (_, letter) => letter.toLowerCase())
}

// 转换为下划线命名（SQL字段名）
export const toSQLLine = (name: string): string => {
  if (typeof name !== 'string') return ''
  return name.replace(/([A-Z])/g, '_$1').toLowerCase()
}
