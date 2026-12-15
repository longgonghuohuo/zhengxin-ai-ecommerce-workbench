import { LoaderCircle, Sparkles } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import type { DetailPageLanguage, DetailPagePlatform } from '../types'

interface GenerationSettingsProps {
  platforms: DetailPagePlatform[]
  languages: DetailPageLanguage[]
  platform: string
  language: string
  sellingPoints: string
  /** 无产品图时不能帮写——模型要看图才知道这是什么商品。 */
  canDraft: boolean
  drafting: boolean
  readOnly?: boolean
  apparel?: boolean
  onPlatformChange: (value: string) => void
  onLanguageChange: (value: string) => void
  onSellingPointsChange: (value: string) => void
  onDraft: () => void
}

export const GenerationSettings = ({
  platforms,
  languages,
  platform,
  language,
  sellingPoints,
  canDraft,
  drafting,
  readOnly,
  apparel = false,
  onPlatformChange,
  onLanguageChange,
  onSellingPointsChange,
  onDraft,
}: GenerationSettingsProps) => (
  <div className="space-y-4">
    <div className="grid gap-3 sm:grid-cols-2">
      <div className="space-y-2">
        <Label htmlFor="dpg-platform">目标平台</Label>
        <Select value={platform} onValueChange={onPlatformChange} disabled={readOnly}>
          <SelectTrigger id="dpg-platform" className="w-full">
            <SelectValue placeholder="选择平台" />
          </SelectTrigger>
          <SelectContent>
            {platforms.map((item) => (
              <SelectItem key={item.code} value={item.code}>
                {item.name}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>
      <div className="space-y-2">
        <Label htmlFor="dpg-language">画面文字语言</Label>
        <Select value={language} onValueChange={onLanguageChange} disabled={readOnly}>
          <SelectTrigger id="dpg-language" className="w-full">
            <SelectValue placeholder="选择语言" />
          </SelectTrigger>
          <SelectContent>
            {languages.map((item) => (
              <SelectItem key={item.code} value={item.code}>
                {item.name}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>
    </div>

    <div className="space-y-2">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <Label htmlFor="dpg-selling-points">商品卖点 & 要求</Label>
        {!readOnly && (
          <Button
            type="button"
            size="sm"
            variant="outline"
            disabled={!canDraft || drafting}
            onClick={onDraft}
          >
            {drafting ? (
              <LoaderCircle className="mr-2 h-4 w-4 animate-spin" />
            ) : (
              <Sparkles className="mr-2 h-4 w-4" />
            )}
            AI 帮写
          </Button>
        )}
      </div>
      <Textarea
        id="dpg-selling-points"
        rows={6}
        maxLength={2000}
        readOnly={readOnly}
        value={sellingPoints}
        onChange={(event) => onSellingPointsChange(event.target.value)}
        placeholder={
          apparel
            ? '请填写真实商品信息：\n1. 服饰名称、款式和颜色\n2. 面料成分与工艺\n3. 尺码与尺寸（未确认请留空）\n4. 目标人群与使用场景\n5. 核心卖点与期望风格'
            : '建议包含以下信息生成更精准：\n1. 产品名称\n2. 核心卖点\n3. 适用人群\n4. 期望风格\n5. 具体参数'
        }
      />
      {!readOnly && !canDraft && (
        <p className="text-xs text-muted-foreground">先上传产品图，AI 才能看图帮你写卖点。</p>
      )}
    </div>
  </div>
)
