/** 分 → 元字符串（不带符号），如 12345 → "123.45" */
export function fenToYuan(cents?: number | null): string {
  return ((cents ?? 0) / 100).toFixed(2)
}

/** 分 → 带 ¥ 的金额，如 12345 → "¥123.45" */
export function formatMoney(cents?: number | null): string {
  return `¥${fenToYuan(cents)}`
}

/** 分 → 带正负号与 ¥ 的变动金额，如 12345 → "+¥123.45"，-500 → "-¥5.00" */
export function formatMoneyDelta(cents?: number | null): string {
  const n = cents ?? 0
  return `${n >= 0 ? '+' : '-'}¥${fenToYuan(Math.abs(n))}`
}
