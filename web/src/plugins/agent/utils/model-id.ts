/**
 * 表单里的模型 ID 是字符串（未选为空串），后端 UpdateAgent 的 LLMID 是 *uint、
 * 缺席表示「不更新」。直接 Number('') 会得到 0，把「未指定模型」写进库——
 * 那会让对话每轮走进「绑定模型已被删除」的兜底分支并打误导性告警。
 * 因此空值一律返回 undefined，让该字段整个不出现在请求体里。
 */
export function toOptionalModelID(value: string | number | undefined | null): number | undefined {
  if (value === undefined || value === null || value === '') return undefined
  const parsed = Number(value)
  // 必须是正整数：小数('7.5')、科学计数('1e3')、十六进制('0x10')、超大数都能通过 Number，
  // 但发出去会让 Go 解 *uint 失败、整个保存 400，用户只看到看不懂的 json 报错
  return Number.isInteger(parsed) && parsed > 0 && parsed <= Number.MAX_SAFE_INTEGER
    ? parsed
    : undefined
}
