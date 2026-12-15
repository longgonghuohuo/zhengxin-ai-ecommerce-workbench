import { useEffect, useState } from 'react'
import { LoaderCircle, Sparkles } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Textarea } from '@/components/ui/textarea'
import { useCreateMainImageCTRGeneration } from '../hooks'
import type { MainImageCTRTaskImage } from '../types'

interface GenerationSheetProps {
  image: MainImageCTRTaskImage | null
  points: number
  onOpenChange: (open: boolean) => void
}

export const GenerationSheet = ({ image, points, onOpenChange }: GenerationSheetProps) => {
  const [prompt, setPrompt] = useState('')
  const createGeneration = useCreateMainImageCTRGeneration()

  useEffect(() => {
    setPrompt(image?.generationPrompt ?? '')
  }, [image])

  const submit = async () => {
    if (!image || !prompt.trim()) return
    try {
      await createGeneration.mutateAsync({ taskImageId: image.ID, prompt: prompt.trim() })
      onOpenChange(false)
    } catch (error) {
      console.warn('[main-image-ctr] generation sheet rejected:', error)
    }
  }

  return (
    <Sheet open={image !== null} onOpenChange={onOpenChange}>
      <SheetContent className="flex w-full flex-col gap-0 p-0 sm:max-w-[580px]">
        <SheetHeader className="border-b px-5 py-5">
          <SheetTitle className="flex items-center gap-2">
            <Sparkles className="h-5 w-5 text-amber-500" />
            采纳建议并生成
          </SheetTitle>
          <SheetDescription>
            基于图 {image?.position} 的原商品图编辑，生成后自动保存到素材库。
          </SheetDescription>
        </SheetHeader>
        <div className="flex-1 space-y-3 overflow-y-auto px-5 py-5">
          <Label htmlFor="ctr-generation-prompt">生图 Prompt</Label>
          <Textarea
            id="ctr-generation-prompt"
            value={prompt}
            onChange={(event) => setPrompt(event.target.value)}
            className="min-h-72 resize-none leading-7"
            maxLength={6000}
          />
          <p className="text-muted-foreground text-xs">
            请保留商品主体、颜色和结构真实性。确认后消耗 {points} 积分。
          </p>
        </div>
        <SheetFooter className="border-t px-5 py-4 sm:flex-row">
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button onClick={submit} disabled={!prompt.trim() || createGeneration.isPending}>
            {createGeneration.isPending ? (
              <LoaderCircle className="mr-2 h-4 w-4 animate-spin" />
            ) : (
              <Sparkles className="mr-2 h-4 w-4" />
            )}
            确认生成（{points} 积分）
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  )
}
