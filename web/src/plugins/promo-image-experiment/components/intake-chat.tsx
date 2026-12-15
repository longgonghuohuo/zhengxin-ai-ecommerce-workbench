import { useRef, useState } from 'react'
import { Loader2, Paperclip, Send } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Textarea } from '@/components/ui/textarea'
import { useCreatePromoIntake } from '../hooks'
import type { PromoIntake } from '../types'

interface IntakeChatProps {
  productId?: number
  onSubmitted: (intake: PromoIntake) => void
}

/**
 * 对话式进料：一个入口同时收表格、图片和文本。
 *
 * 这里刻意只负责「收」。收到之后系统会把内容整理成一张表，
 * 由人过一眼数字再入库——数字不能「大概对」，读错一个曝光量，后面所有判定都是错的。
 */
export function IntakeChat({ productId, onSubmitted }: IntakeChatProps) {
  const [text, setText] = useState('')
  const [file, setFile] = useState<File | null>(null)
  const fileInputRef = useRef<HTMLInputElement>(null)

  const createIntake = useCreatePromoIntake()

  const handleSubmit = () => {
    const trimmed = text.trim()
    if (!file && !trimmed) return

    createIntake.mutate(
      {
        kind: file ? 'excel' : 'text',
        productId,
        rawText: trimmed,
        file: file ?? undefined,
      },
      {
        onSuccess: (intake) => {
          setText('')
          setFile(null)
          if (fileInputRef.current) fileInputRef.current.value = ''
          onSubmitted(intake)
        },
      }
    )
  }

  return (
    <Card className="w-full">
      <CardHeader>
        <CardTitle className="text-base">把历史数据交给系统</CardTitle>
        <CardDescription>
          平台导出的 A/B 表格、主图、或者直接打字说明都可以。系统整理好之后会让你确认一遍数字。
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-3">
        <Textarea
          value={text}
          onChange={(event) => setText(event.target.value)}
          placeholder="例：这是 6 月京东自营的 A/B 数据，主图在表里的「实验图片」列"
          className="min-h-24"
        />

        <div className="flex flex-wrap items-center gap-2">
          <input
            ref={fileInputRef}
            type="file"
            accept=".xlsx"
            className="hidden"
            onChange={(event) => setFile(event.target.files?.[0] ?? null)}
          />
          <Button variant="outline" onClick={() => fileInputRef.current?.click()}>
            <Paperclip className="size-4" />
            选择表格
          </Button>
          {file ? (
            <span className="text-muted-foreground truncate text-sm" title={file.name}>
              {file.name}
            </span>
          ) : null}

          <Button
            className="ml-auto"
            onClick={handleSubmit}
            disabled={createIntake.isPending || (!file && !text.trim())}
          >
            {createIntake.isPending ? (
              <Loader2 className="size-4 animate-spin" />
            ) : (
              <Send className="size-4" />
            )}
            提交
          </Button>
        </div>
      </CardContent>
    </Card>
  )
}
