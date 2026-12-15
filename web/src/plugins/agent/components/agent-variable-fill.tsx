/**
 * 开场变量填写表单
 * Agent 配置了开场变量时，新对话开始前展示；填写值随首条消息提交，
 * 后端持久化到会话并渲染进提示词 {{key}}。
 */
import { FileText } from 'lucide-react'
import { cn } from '@/lib/utils'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import type { AgentVariable } from '../types'

/** 校验必填项：返回第一个未填写的必填变量显示名，全部通过返回 null */
export function validateRequiredVariables(
  defs: AgentVariable[] | null | undefined,
  values: Record<string, string>
): string | null {
  for (const def of defs || []) {
    if (!def.required) continue
    const value = (values[def.key] ?? '').trim() || (def.default ?? '').trim()
    if (!value) return def.label || def.key
  }
  return null
}

interface AgentVariableFillProps {
  variables: AgentVariable[]
  values: Record<string, string>
  onChange: (values: Record<string, string>) => void
  className?: string
}

export function AgentVariableFill({
  variables,
  values,
  onChange,
  className,
}: AgentVariableFillProps) {
  if (variables.length === 0) return null

  const setValue = (key: string, value: string) => {
    onChange({ ...values, [key]: value })
  }

  return (
    <div className={cn('rounded-xl border bg-muted/30 p-4 text-left', className)}>
      <div className="mb-3 flex items-center gap-2">
        <FileText className="h-4 w-4 text-primary" />
        <span className="text-sm font-medium">开场信息</span>
        <span className="text-xs text-muted-foreground">对话开始前填写，AI 将据此定制回复</span>
      </div>
      <div className="space-y-3">
        {variables.map((def) => (
          <div key={def.key} className="space-y-1.5">
            <Label className="text-xs text-muted-foreground">
              {def.label || def.key}
              {def.required && <span className="ml-0.5 text-destructive">*</span>}
            </Label>
            {def.type === 'paragraph' ? (
              <Textarea
                value={values[def.key] ?? ''}
                onChange={(e) => setValue(def.key, e.target.value)}
                placeholder={def.default ? `默认：${def.default}` : '请输入'}
                maxLength={def.maxLength || undefined}
                className="min-h-[64px] bg-background text-sm"
                rows={3}
              />
            ) : def.type === 'select' ? (
              <Select
                value={values[def.key] || undefined}
                onValueChange={(v) => setValue(def.key, v)}
              >
                <SelectTrigger className="h-9 bg-background">
                  <SelectValue placeholder={def.default ? `默认：${def.default}` : '请选择'} />
                </SelectTrigger>
                <SelectContent>
                  {(def.options || []).map((opt) => (
                    <SelectItem key={opt} value={opt}>
                      {opt}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            ) : (
              <Input
                value={values[def.key] ?? ''}
                onChange={(e) => setValue(def.key, e.target.value)}
                type={def.type === 'number' ? 'number' : 'text'}
                placeholder={def.default ? `默认：${def.default}` : '请输入'}
                maxLength={def.maxLength || undefined}
                className="h-9 bg-background text-sm"
              />
            )}
          </div>
        ))}
      </div>
    </div>
  )
}
