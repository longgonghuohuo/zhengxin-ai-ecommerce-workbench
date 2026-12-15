/**
 * 项目名展示工具：历史项目名带了 emoji 前缀（如「🛒 天猫电商运营」）当作 logo。
 * 对齐 Claude 的「无 logo」项目卡，展示时去掉开头的 emoji（含 ZWJ 序列、肤色、变体选择符）+ 空白。
 * 仅做展示层处理，不改后端数据。
 */
const LEADING_EMOJI =
  /^(?:[\u{1F000}-\u{1FAFF}\u{2600}-\u{27BF}\u{2B00}-\u{2BFF}\u{FE00}-\u{FE0F}\u{1F3FB}-\u{1F3FF}‍]|\u{1F1E6}-\u{1F1FF})+\s*/u

export const stripProjectIcon = (name?: string | null): string => {
  const raw = (name || '').trim()
  const stripped = raw.replace(LEADING_EMOJI, '').trim()
  // 名称全是 emoji 时不至于变空
  return stripped || raw
}
