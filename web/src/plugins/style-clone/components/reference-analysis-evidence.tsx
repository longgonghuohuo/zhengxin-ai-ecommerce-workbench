import { Badge } from '@/components/ui/badge'
import type { ConsensusGene, ReferenceImageAnalysis } from '../types'

const DIMENSION_LABELS: Record<string, string> = {
  imageUse: '画面用途',
  subjectPresentation: '主体呈现',
  composition: '构图',
  visualFocus: '视觉焦点',
  backgroundEnvironment: '背景环境',
  colorSystem: '色彩系统',
  lighting: '光线',
  materialTexture: '材质纹理',
  emotionalTone: '情绪调性',
  whitespace: '留白',
  textStyle: '文字样式',
  sceneSemantics: '场景语义',
}

interface ReferenceAnalysisEvidenceProps {
  perImage: ReferenceImageAnalysis[]
  consensusGenes: ConsensusGene[]
}

export const ReferenceAnalysisEvidence = ({
  perImage,
  consensusGenes,
}: ReferenceAnalysisEvidenceProps) => {
  if (perImage.length === 0 && consensusGenes.length === 0) return null

  return (
    <section className="space-y-4" aria-label="多图风格分析证据">
      <div className="space-y-2">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div>
            <h2 className="text-sm font-medium">跨图共识基因</h2>
            <p className="text-xs text-muted-foreground">
              仅保留至少 2 张样本共同支持的 B 类稳定视觉规律
            </p>
          </div>
          <Badge variant="secondary">{consensusGenes.length} 条共识</Badge>
        </div>
        <div className="divide-y rounded-lg border">
          {consensusGenes.map((gene) => (
            <div key={gene.key} className="grid gap-1 p-3 sm:grid-cols-[140px_1fr_auto] sm:items-center">
              <span className="text-xs font-medium">{gene.name}</span>
              <span className="text-sm">{gene.rule}</span>
              <span className="text-[11px] text-muted-foreground">
                样本 {gene.sourceIndexes.map((index) => `#${index}`).join('、')} ·{' '}
                {Math.round(gene.confidence * 100)}%
              </span>
            </div>
          ))}
        </div>
      </div>

      <div className="space-y-2">
        <div>
          <h2 className="text-sm font-medium">逐图拆解证据</h2>
          <p className="text-xs text-muted-foreground">
            单图特有对象只留在本区，不进入固定风格基因
          </p>
        </div>
        <div className="grid gap-3 xl:grid-cols-2">
          {perImage.map((item) => (
            <article key={item.index} className="overflow-hidden rounded-lg border">
              <header className="flex gap-3 border-b p-3">
                <img
                  src={item.imageUrl}
                  alt={`对标样本 ${item.index}`}
                  className="h-16 w-16 shrink-0 rounded object-cover"
                />
                <div className="min-w-0">
                  <p className="text-xs font-medium">对标样本 #{item.index}</p>
                  <p className="mt-1 text-xs text-muted-foreground">{item.summary}</p>
                </div>
              </header>
              <dl className="grid gap-x-3 gap-y-2 p-3 sm:grid-cols-2">
                {Object.entries(item.dimensions ?? {}).map(([key, value]) => (
                  <div key={key} className="min-w-0">
                    <dt className="text-[11px] text-muted-foreground">
                      {DIMENSION_LABELS[key] ?? key}
                    </dt>
                    <dd className="text-xs">{value}</dd>
                  </div>
                ))}
              </dl>
              {(item.uniqueElements?.length > 0 || item.forbiddenReuse?.length > 0) && (
                <footer className="grid gap-3 border-t bg-muted/20 p-3 sm:grid-cols-2">
                  <div>
                    <p className="text-[11px] font-medium">单图特有</p>
                    <p className="mt-1 text-xs text-muted-foreground">
                      {item.uniqueElements?.join('；') || '无'}
                    </p>
                  </div>
                  <div>
                    <p className="text-[11px] font-medium">禁止迁移</p>
                    <p className="mt-1 text-xs text-muted-foreground">
                      {item.forbiddenReuse?.join('；') || '无'}
                    </p>
                  </div>
                </footer>
              )}
            </article>
          ))}
        </div>
      </div>
    </section>
  )
}
