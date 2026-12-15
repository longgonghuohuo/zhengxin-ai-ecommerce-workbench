import { describe, expect, it } from 'vitest'
import { firstErrorField, flattenFieldErrors } from './form-errors'

describe('flattenFieldErrors', () => {
  it('取出顶层字段的错误', () => {
    expect(
      flattenFieldErrors({
        name: { message: '名称不能为空', type: 'too_small' },
        llmID: { message: '请选择对话模型', type: 'too_small' },
      })
    ).toEqual([
      { path: 'name', message: '名称不能为空' },
      { path: 'llmID', message: '请选择对话模型' },
    ])
  })

  it('递归取出数组字段里的错误（variables）——旧实现在这里会一条都取不到', () => {
    expect(
      flattenFieldErrors({
        variables: [undefined, { key: { message: '变量名不合法' } }],
      })
    ).toEqual([{ path: 'variables.1.key', message: '变量名不合法' }])
  })

  it('递归取出嵌套对象里的错误（modelConfig）', () => {
    expect(
      flattenFieldErrors({
        modelConfig: { temperature: { message: '温度需在 0-2 之间' } },
      })
    ).toEqual([{ path: 'modelConfig.temperature', message: '温度需在 0-2 之间' }])
  })

  it('跳过 ref（指向 DOM 节点，递归进去无意义且可能循环引用）', () => {
    const ref = { current: { nodeName: 'INPUT' } }
    expect(flattenFieldErrors({ name: { message: '名称不能为空', ref } })).toEqual([
      { path: 'name', message: '名称不能为空' },
    ])
  })

  it('无错误时返回空数组，让调用方走通用兜底文案', () => {
    expect(flattenFieldErrors({})).toEqual([])
    expect(flattenFieldErrors(undefined)).toEqual([])
    expect(flattenFieldErrors({ name: { type: 'custom' } })).toEqual([])
  })
})

describe('firstErrorField', () => {
  it('取第一个顶层字段名，用于决定打开哪个面板', () => {
    expect(
      firstErrorField([
        { path: 'llmID', message: '请选择对话模型' },
        { path: 'name', message: '名称不能为空' },
      ])
    ).toBe('llmID')
    expect(firstErrorField([{ path: 'variables.1.key', message: 'x' }])).toBe('variables')
    expect(firstErrorField([])).toBeUndefined()
  })
})
