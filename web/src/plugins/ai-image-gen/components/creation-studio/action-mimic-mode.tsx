import { PersonStanding } from 'lucide-react'
import { StudioComingSoon } from './studio-layout'

// 动作模仿：后端暂无 motion/act-two 能力，占位「待接入」。
export const ActionMimicMode = () => (
  <StudioComingSoon
    title="动作模仿"
    description="让图片/数字人按参考视频的动作表演。该能力正在接入中，敬请期待。"
    icon={<PersonStanding className="h-8 w-8" />}
  />
)
