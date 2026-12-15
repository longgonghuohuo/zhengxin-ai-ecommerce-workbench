import { useState } from 'react'
import { RefreshCw } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import type { FissionAnalysisModel } from '../types'

interface Props {
  currentModelName: string
  models: FissionAnalysisModel[]
  disabled: boolean
  onRetry: (analysisModelId?: number) => void
}

export const RetryTaskControls = ({ currentModelName, models, disabled, onRetry }: Props) => {
  const [selected, setSelected] = useState('keep')
  return (
    <div className="mt-3 space-y-2">
      <p className="text-muted-foreground text-xs">分析超时可换一个分析模型重试，已上传素材会保留。</p>
      <div className="flex flex-wrap items-center gap-2">
        <Select value={selected} onValueChange={setSelected} disabled={disabled}>
          <SelectTrigger aria-label="重试使用的分析模型" className="w-64"><SelectValue /></SelectTrigger>
          <SelectContent>
            <SelectItem value="keep">沿用 {currentModelName || '原分析模型'}</SelectItem>
            {models.map((model) => <SelectItem key={model.id} value={String(model.id)}>{model.displayName || model.name}</SelectItem>)}
          </SelectContent>
        </Select>
        <Button disabled={disabled} onClick={() => onRetry(selected === 'keep' ? undefined : Number(selected))}>
          <RefreshCw className="mr-2 h-4 w-4" />重试当前阶段
        </Button>
      </div>
    </div>
  )
}
