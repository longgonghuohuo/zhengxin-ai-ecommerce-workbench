// jsdom 补丁 + 断言扩展。
//
// 为什么需要这一层：本项目的交互组件几乎全是 Radix（DropdownMenu / Popover / Checkbox），
// Radix 依赖一批 jsdom 至今没实现的浏览器 API。缺了它们不是「样式不对」，
// 而是**渲染直接抛异常**，会让人误判成组件有 bug。这些补丁只补空实现，不改行为。
import '@testing-library/jest-dom/vitest'
import { afterEach, vi } from 'vitest'
import { cleanup } from '@testing-library/react'

// Radix 的指针捕获：jsdom 没有 PointerEvent 的 capture 三件套
if (!Element.prototype.hasPointerCapture) {
  Element.prototype.hasPointerCapture = () => false
  Element.prototype.setPointerCapture = () => {}
  Element.prototype.releasePointerCapture = () => {}
}
// Radix 打开菜单后会把选中项滚进视野
if (!Element.prototype.scrollIntoView) {
  Element.prototype.scrollIntoView = () => {}
}
// floating-ui（Popover/DropdownMenu 定位）在挂载时就会 new 一个
if (!globalThis.ResizeObserver) {
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  } as unknown as typeof ResizeObserver
}
if (!globalThis.DOMRect) {
  globalThis.DOMRect = class {
    constructor(
      public x = 0,
      public y = 0,
      public width = 0,
      public height = 0,
    ) {}
    top = 0
    left = 0
    right = 0
    bottom = 0
    static fromRect() {
      // 断言成可构造签名：as never 不能 new，会让 `tsc -b` 整个前端构建失败
      return new (globalThis.DOMRect as unknown as new () => DOMRect)()
    }
    toJSON() {
      return {}
    }
  } as unknown as typeof DOMRect
}
if (!globalThis.matchMedia) {
  globalThis.matchMedia = ((q: string) => ({
    matches: false,
    media: q,
    onchange: null,
    addListener: () => {},
    removeListener: () => {},
    addEventListener: () => {},
    removeEventListener: () => {},
    dispatchEvent: () => false,
  })) as unknown as typeof matchMedia
}

// 每个用例之间卸载组件：不清的话 screen.getBy* 会同时看到上一个用例的 DOM，
// 报「found multiple elements」，很容易被当成组件重复渲染的 bug。
afterEach(() => {
  cleanup()
  vi.clearAllMocks()
})
