import { Badge } from '@/components/ui/badge'
import type { StylePreset } from '../types'
import { StyleLibraryImage } from './style-library-image'

/** 同一份详情用于库内预览与工作台已选状态。 */
export const StylePresetDetail = ({ preset }: { preset: StylePreset }) => (
  <div className="space-y-5">
    <div>
      <div className="mb-2 flex flex-wrap items-center gap-2">
        <h3 className="text-lg font-medium">{preset.name}</h3>
        <Badge variant="secondary">官方预设</Badge>
        <Badge variant="outline">AI 示例</Badge>
      </div>
      <p className="text-sm text-muted-foreground">{preset.description}</p>
    </div>
    <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
      {preset.samples.map((sample, index) => (
        <figure key={sample.imageUrl}>
          <StyleLibraryImage
            src={sample.imageUrl}
            alt={`${preset.name}示例 ${index + 1}`}
            className="aspect-[2/3] rounded-lg"
          />
          <figcaption className="mt-2 text-xs leading-relaxed text-muted-foreground">
            {sample.observation}
          </figcaption>
        </figure>
      ))}
    </div>
    <div className="grid gap-5 sm:grid-cols-2">
      <div>
        <h4 className="mb-2 text-sm font-medium">这套风格会带来什么</h4>
        <dl className="space-y-2 text-sm">
          {preset.rules.map((rule) => (
            <div key={rule.dimension}>
              <dt className="font-medium">{rule.dimension}</dt>
              <dd className="text-muted-foreground">{rule.rule}</dd>
            </div>
          ))}
        </dl>
      </div>
      <div className="space-y-4 text-sm">
        <div>
          <h4 className="mb-1 font-medium">适用场景</h4>
          <p className="text-muted-foreground">{preset.suitableFor.join('、')}</p>
        </div>
        <div>
          <h4 className="mb-1 font-medium">使用边界</h4>
          <ul className="list-inside list-disc space-y-1 text-muted-foreground">
            {preset.avoid.map((item) => (
              <li key={item}>{item}</li>
            ))}
          </ul>
        </div>
        <p className="text-xs leading-relaxed text-muted-foreground">
          {preset.provenance} · {preset.version}
          。示例用于选择摄影方向，具体效果以所选模型和商品出图为准。
        </p>
      </div>
    </div>
  </div>
)
