import { describe, expect, it, vi } from 'vitest'
import { sendArtifactAction, setArtifactActionHandler } from './artifact-action-bus'

// 造物 → 对话的动作通道：候选卡片上的「就选这条」靠它把一句话发进当前会话。
// 关键约定是【发不出去时要返回 false】——调用方据此降级成「复制 ID」，
// 而不是按钮点了没反应（用户会以为系统坏了）。

describe('artifact-action-bus', () => {
  it('没有活跃会话时返回 false', () => {
    expect(sendArtifactAction('就选第 1 条')).toBe(false)
  })

  it('注册后把文本交给处理器', () => {
    const fn = vi.fn()
    const off = setArtifactActionHandler(fn)

    expect(sendArtifactAction('就选第 1 条')).toBe(true)
    expect(fn).toHaveBeenCalledWith('就选第 1 条')

    off()
  })

  it('空白文本不发送', () => {
    const fn = vi.fn()
    const off = setArtifactActionHandler(fn)

    expect(sendArtifactAction('   ')).toBe(false)
    expect(fn).not.toHaveBeenCalled()

    off()
  })

  it('发送前去掉首尾空白', () => {
    const fn = vi.fn()
    const off = setArtifactActionHandler(fn)

    sendArtifactAction('  就选第 2 条  ')
    expect(fn).toHaveBeenCalledWith('就选第 2 条')

    off()
  })

  it('后注册的处理器覆盖先注册的（同一时刻只有一个活跃会话）', () => {
    const first = vi.fn()
    const second = vi.fn()
    const offFirst = setArtifactActionHandler(first)
    const offSecond = setArtifactActionHandler(second)

    sendArtifactAction('文本')
    expect(first).not.toHaveBeenCalled()
    expect(second).toHaveBeenCalledTimes(1)

    offFirst()
    offSecond()
  })

  it('取消订阅后回到不可发送状态', () => {
    const fn = vi.fn()
    const off = setArtifactActionHandler(fn)
    off()

    expect(sendArtifactAction('文本')).toBe(false)
    expect(fn).not.toHaveBeenCalled()
  })

  it('旧处理器的取消函数不会误删新处理器', () => {
    // 会话切换时两个 ChatContent 短暂共存：旧的卸载不能把新的通道一起关掉
    const oldFn = vi.fn()
    const newFn = vi.fn()
    const offOld = setArtifactActionHandler(oldFn)
    const offNew = setArtifactActionHandler(newFn)

    offOld() // 旧的卸载
    expect(sendArtifactAction('文本')).toBe(true)
    expect(newFn).toHaveBeenCalledTimes(1)

    offNew()
  })
})
