/**
 * react-hook-form 的错误树展平。
 * 顶层字段的错误是 { message }，但数组字段（variables）和嵌套对象（modelConfig）
 * 的错误藏在更深的层级——只遍历顶层会一条都取不到，提示退化成没有定位信息的空话。
 */
export interface FlatFieldError {
  /** 字段路径，如 'name'、'variables.0.key'、'modelConfig.temperature' */
  path: string
  message: string
}

export function flattenFieldErrors(node: unknown, path: string[] = []): FlatFieldError[] {
  if (!node || typeof node !== 'object') return []

  const maybeMessage = (node as { message?: unknown }).message
  if (typeof maybeMessage === 'string' && maybeMessage.length > 0) {
    return [{ path: path.join('.'), message: maybeMessage }]
  }

  return Object.entries(node).flatMap(([key, value]) =>
    // ref 指向 DOM 节点，递归进去既无意义又可能触发循环引用
    key === 'ref' ? [] : flattenFieldErrors(value, [...path, key])
  )
}

/** 取错误里第一个顶层字段名，用于决定把哪个面板打开到用户眼前 */
export function firstErrorField(errors: FlatFieldError[]): string | undefined {
  return errors[0]?.path.split('.')[0]
}
