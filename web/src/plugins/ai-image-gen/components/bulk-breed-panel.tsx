import { useState } from 'react'
import { Loader2, Sparkles, Wand2, X, Plus, Eraser } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Field, FieldLabel } from '@/components/ui/field'
import { cn } from '@/lib/utils'
import { toast } from 'sonner'
import { expandPrompts } from '../api/prompt-dict'

interface Props {
  forVideo?: boolean
  submitting?: boolean
  // 批量生成：把编辑好的提示词逐条丢回页面既有生成管线
  onGenerate: (prompts: string[]) => void
}

// 母提示词批量繁殖：一段母提示词 → AI 扩写 N 条 → 逐条可编辑 → 批量生成(进历史画廊下载)
export const BulkBreedPanel = ({ forVideo, submitting, onGenerate }: Props) => {
  const [master, setMaster] = useState('')
  const [instruction, setInstruction] = useState('')
  const [count, setCount] = useState(6)
  const [prompts, setPrompts] = useState<string[]>([])
  const [expanding, setExpanding] = useState(false)

  const mediaWord = forVideo ? '视频' : '图片'

  const handleExpand = async () => {
    if (!master.trim()) {
      toast.error('请先填写母提示词')
      return
    }
    setExpanding(true)
    try {
      const res = await expandPrompts({
        masterPrompt: master.trim(),
        instruction: instruction.trim() || undefined,
        count,
        forVideo,
      })
      const list = res?.prompts ?? []
      if (list.length === 0) {
        toast.error('扩写结果为空，请调整母提示词后重试')
        return
      }
      setPrompts(list)
      toast.success(`已扩写 ${list.length} 条提示词，可逐条微调后批量生成`)
    } catch (e) {
      console.warn('[ai-image-gen] 扩写提示词失败:', e)
      const msg = (e as { msg?: string; message?: string })?.msg
      toast.error(msg || (e instanceof Error ? e.message : '扩写失败'))
    } finally {
      setExpanding(false)
    }
  }

  const setPromptAt = (i: number, v: string) =>
    setPrompts((prev) => prev.map((p, idx) => (idx === i ? v : p)))
  const removeAt = (i: number) => setPrompts((prev) => prev.filter((_, idx) => idx !== i))
  const addOne = () => setPrompts((prev) => [...prev, ''])

  const validPrompts = prompts.map((p) => p.trim()).filter(Boolean)
  const hasList = prompts.length > 0

  return (
    <div className="space-y-4">
      {/* 母提示词 */}
      <Field>
        <FieldLabel className="text-xs">母提示词</FieldLabel>
        <textarea
          value={master}
          onChange={(e) => setMaster(e.target.value)}
          placeholder={`粘贴一段母提示词，AI 会保持风格、只换细节，繁殖出多条${mediaWord}提示词…`}
          rows={6}
          className="w-full resize-y rounded-md border border-input bg-transparent p-2.5 text-sm leading-relaxed outline-none focus-visible:ring-1 focus-visible:ring-ring"
        />
      </Field>

      {/* 扩写控制区 */}
      <div className="space-y-2.5 rounded-lg border bg-muted/30 p-3">
        <Input
          value={instruction}
          onChange={(e) => setInstruction(e.target.value)}
          placeholder="变化说明（可选），如：只换产品名和口播"
          className="h-8 border-dashed bg-background text-xs"
        />
        <div className="flex items-center gap-2">
          <div className="flex items-center gap-1.5 text-xs text-muted-foreground">
            <span>数量</span>
            <Input
              type="number"
              min={1}
              max={20}
              value={count}
              onChange={(e) => setCount(Math.max(1, Math.min(20, Number(e.target.value) || 6)))}
              className="h-8 w-14 px-2 text-center text-xs"
            />
          </div>
          <Button className="h-8 flex-1" onClick={handleExpand} disabled={expanding || !master.trim()}>
            {expanding ? <Loader2 className="mr-1.5 h-3.5 w-3.5 animate-spin" /> : <Sparkles className="mr-1.5 h-3.5 w-3.5" />}
            AI 扩写 {count} 条
          </Button>
        </div>
      </div>

      {/* 扩写中骨架 */}
      {expanding && !hasList && (
        <div className="space-y-1.5">
          {Array.from({ length: Math.min(count, 4) }).map((_, i) => (
            <div key={i} className="h-12 animate-pulse rounded-md bg-muted/60" />
          ))}
        </div>
      )}

      {/* 变体提示词列表 */}
      {hasList && (
        <div className="space-y-2">
          <div className="flex items-center justify-between">
            <span className="text-xs font-medium text-muted-foreground">
              变体提示词 · {prompts.length}
            </span>
            <div className="flex items-center gap-0.5">
              <Button variant="ghost" size="sm" className="h-6 gap-1 px-1.5 text-xs" onClick={addOne}>
                <Plus className="h-3 w-3" />加一条
              </Button>
              <Button
                variant="ghost"
                size="sm"
                className="h-6 gap-1 px-1.5 text-xs text-muted-foreground hover:text-destructive"
                onClick={() => setPrompts([])}
              >
                <Eraser className="h-3 w-3" />清空
              </Button>
            </div>
          </div>
          <div className="max-h-[46vh] space-y-1.5 overflow-y-auto pr-0.5">
            {prompts.map((p, i) => (
              <div
                key={i}
                className="group relative rounded-md border bg-card p-2 pl-7 transition-colors focus-within:border-primary/60"
              >
                <span className="absolute left-2 top-2 font-mono text-[11px] text-muted-foreground">
                  {i + 1}
                </span>
                <textarea
                  value={p}
                  onChange={(e) => setPromptAt(i, e.target.value)}
                  rows={2}
                  placeholder="提示词内容"
                  className="w-full resize-y bg-transparent text-xs leading-relaxed outline-none"
                />
                <Button
                  variant="ghost"
                  size="icon"
                  className="absolute right-1 top-1 h-5 w-5 text-muted-foreground opacity-0 transition-opacity hover:text-destructive group-hover:opacity-100"
                  onClick={() => removeAt(i)}
                >
                  <X className="h-3.5 w-3.5" />
                </Button>
              </div>
            ))}
          </div>
        </div>
      )}

      {/* 空态提示 */}
      {!expanding && !hasList && (
        <p className="px-1 text-center text-[11px] leading-relaxed text-muted-foreground">
          填好母提示词，点「AI 扩写」自动繁殖出多条变体；
          <br />
          可逐条微调后一次性批量{forVideo ? '出片' : '出图'}，结果进下方生成历史。
        </p>
      )}

      {/* 批量生成 */}
      {hasList && (
        <Button
          className={cn('h-10 w-full')}
          onClick={() => onGenerate(validPrompts)}
          disabled={submitting || validPrompts.length === 0}
        >
          {submitting ? (
            <><Loader2 className="mr-2 h-4 w-4 animate-spin" />提交中...</>
          ) : (
            <><Wand2 className="mr-2 h-4 w-4" />批量{forVideo ? '生成视频' : '生成图片'}（{validPrompts.length}）</>
          )}
        </Button>
      )}
    </div>
  )
}

export default BulkBreedPanel
