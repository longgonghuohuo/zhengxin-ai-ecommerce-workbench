import { describe, expect, it } from 'vitest'
import { toOptionalModelID } from './model-id'

describe('toOptionalModelID', () => {
  it('正常 ID 原样转成数字', () => {
    expect(toOptionalModelID('7')).toBe(7)
    expect(toOptionalModelID(7)).toBe(7)
  })

  it('空值返回 undefined —— 关键规则：绝不把 llmID=0 写进库', () => {
    expect(toOptionalModelID('')).toBeUndefined()
    expect(toOptionalModelID(undefined)).toBeUndefined()
    expect(toOptionalModelID(null)).toBeUndefined()
  })

  it('0 和负数同样返回 undefined，而不是当成合法模型', () => {
    expect(toOptionalModelID('0')).toBeUndefined()
    expect(toOptionalModelID(0)).toBeUndefined()
    expect(toOptionalModelID(-1)).toBeUndefined()
  })

  it('非数字返回 undefined，不产生 NaN', () => {
    expect(toOptionalModelID('abc')).toBeUndefined()
  })

  it('非整数与溢出值返回 undefined，避免后端解 *uint 失败导致整个保存 400', () => {
    expect(toOptionalModelID('7.5')).toBeUndefined()
    expect(toOptionalModelID('1e3')).toBe(1000) // 1e3 是整数 1000，合法
    expect(toOptionalModelID('999999999999999999999')).toBeUndefined()
    expect(toOptionalModelID(Number.MAX_SAFE_INTEGER + 2)).toBeUndefined()
  })

  it('两端空白照常解析（Number 自带 trim）', () => {
    expect(toOptionalModelID(' 7 ')).toBe(7)
  })
})
