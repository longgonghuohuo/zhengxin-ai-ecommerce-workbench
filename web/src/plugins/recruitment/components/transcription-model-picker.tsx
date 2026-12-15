import { useEffect, useState } from 'react'
import { LoaderCircle } from 'lucide-react'
import { Checkbox } from '@/components/ui/checkbox'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { getRecruitmentTranscriptionModels } from '../api'
import type { TranscriptionModelOption } from '../types'

interface TranscriptionModelPickerProps {
  selectedModelId: string
  recordingAuthorized: boolean
  billingConfirmed: boolean
  onModelChange: (modelId: string) => void
  onRecordingAuthorizedChange: (checked: boolean) => void
  onBillingConfirmedChange: (checked: boolean) => void
}

export const TranscriptionModelPicker = ({
  selectedModelId,
  recordingAuthorized,
  billingConfirmed,
  onModelChange,
  onRecordingAuthorizedChange,
  onBillingConfirmedChange,
}: TranscriptionModelPickerProps) => {
  const [models, setModels] = useState<TranscriptionModelOption[]>([])
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState('')

  useEffect(() => {
    let active = true
    setLoading(true)
    setLoadError('')
    void getRecruitmentTranscriptionModels()
      .then((items) => {
        if (!active) return
        setModels(items)
      })
      .catch(() => {
        if (!active) return
        setModels([])
        setLoadError('转写模型未配置，请联系管理员在模型管理中启用模型并填写价格。')
      })
      .finally(() => {
        if (active) setLoading(false)
      })
    return () => {
      active = false
    }
  }, [])

  return (
    <div className="space-y-3 rounded-lg border bg-muted/20 p-3">
      <div>
        <p className="text-sm font-medium">选择转写模型</p>
        {loading && (
          <p className="mt-2 flex items-center gap-2 text-xs text-muted-foreground">
            <LoaderCircle className="size-3.5 animate-spin" /> 正在读取正式环境模型
          </p>
        )}
        {!loading && loadError && <p className="mt-2 text-xs text-destructive">{loadError}</p>}
        {!loading && !loadError && models.length === 0 && (
          <p className="mt-2 text-xs text-destructive">
            暂无语音转写模型，请管理员先完成模型配置。
          </p>
        )}
      </div>
      {!loading && models.length > 0 && (
        <RadioGroup value={selectedModelId} onValueChange={onModelChange} className="gap-2">
          {models.map((item) => {
            const id = `recruitment-asr-${item.modelId}`
            return (
              <Label
                key={item.modelId}
                htmlFor={id}
                className={`flex items-start gap-3 rounded-lg border bg-background p-3 font-normal ${item.available ? 'cursor-pointer' : 'cursor-not-allowed opacity-60'}`}
              >
                <RadioGroupItem
                  id={id}
                  value={String(item.modelId)}
                  disabled={!item.available}
                  className="mt-0.5"
                />
                <span className="min-w-0 flex-1">
                  <span className="block text-sm font-medium">{item.displayName}</span>
                  <span className="mt-0.5 block text-xs text-muted-foreground">
                    {item.providerName} ·{' '}
                    {item.available ? `${item.pointsPerHour} 积分 / 小时` : item.unavailableReason}
                  </span>
                </span>
              </Label>
            )
          })}
        </RadioGroup>
      )}
      <Label className="flex items-start gap-2 font-normal">
        <Checkbox
          checked={recordingAuthorized}
          onCheckedChange={(value) => onRecordingAuthorizedChange(Boolean(value))}
          className="mt-0.5"
        />
        <span className="text-sm">已获得录音用于招聘评估和模型转写的授权</span>
      </Label>
      <Label className="flex items-start gap-2 font-normal">
        <Checkbox
          checked={billingConfirmed}
          onCheckedChange={(value) => onBillingConfirmedChange(Boolean(value))}
          className="mt-0.5"
        />
        <span className="text-sm">我确认本次会按所选模型和实际录音时长扣除组织积分</span>
      </Label>
    </div>
  )
}
