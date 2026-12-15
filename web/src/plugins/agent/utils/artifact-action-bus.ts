// 造物 → 对话 的动作通道。
//
// 为什么需要它：造物面板和输入框是两个互不相识的组件（面板在右栏、输入框在 ChatContent 里），
// 而造物上的按钮天然要能「说一句话」——比如候选清单里点「就选这条」，本质就是替用户发一条消息。
// 没有通道时只能让用户自己照着卡片打字（「我选第2条」），既啰嗦又容易把序号说错。
//
// 刻意做成极小的叶子模块（零依赖、不引组件），任何造物渲染器都能 import 而不产生环形依赖——
// 与 artifact-renderer-registry 同一套路数。ChatContent 挂一个订阅者，把文本当作用户消息发出去。
type ArtifactActionHandler = (text: string) => void

let handler: ArtifactActionHandler | null = null

/** 由 ChatContent 在挂载时注册；返回取消函数。后注册的覆盖先注册的（同一时刻只有一个活跃会话）。 */
export const setArtifactActionHandler = (fn: ArtifactActionHandler): (() => void) => {
  handler = fn
  return () => {
    if (handler === fn) handler = null
  }
}

/** 造物里调用：把 text 作为用户消息发进当前会话。没有活跃会话时返回 false，调用方可据此降级。 */
export const sendArtifactAction = (text: string): boolean => {
  const t = text.trim()
  if (!t || !handler) return false
  handler(t)
  return true
}
