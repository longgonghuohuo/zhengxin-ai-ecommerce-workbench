import { ChevronDown } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import type { FissionAnalysis } from '../types'

interface AnalysisPanelProps { analysis: FissionAnalysis }

const FullAnalysis = ({ analysis }: AnalysisPanelProps) => {
  const triItems = [['场景', analysis.scene], ['人群', analysis.people], ['需求', analysis.need]] as const
  return (
    <section className="bg-card rounded-2xl border p-5">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 className="text-lg font-semibold">参考爆款图拆解</h2>
          <p className="text-muted-foreground mt-1 text-sm leading-6">{analysis.overall || '视觉模型已完成结构化拆解。'}</p>
        </div>
        {analysis.category_guess && <Badge variant="secondary">{analysis.category_guess}</Badge>}
      </div>
      <div className="mt-4 grid gap-3 lg:grid-cols-3">
        {triItems.map(([label, item]) => item && (
          <div key={label} className="rounded-xl border p-4">
            <div className="flex items-center justify-between gap-2">
              <span className="font-medium">{label}</span>
              <Badge variant="outline">{item.form_code || '—'}</Badge>
            </div>
            <p className="mt-2 text-sm font-medium">{item.form_name}</p>
            {item.form_detail && <p className="text-muted-foreground mt-1 text-xs leading-5">{item.form_detail}</p>}
            {(item.method_code || item.method_name) && (
              <Badge className="mt-3" variant="secondary">
                {[item.method_code, item.method_name].filter(Boolean).join(' · ')}
              </Badge>
            )}
            {item.method_detail && <p className="mt-2 text-xs leading-5">{item.method_detail}</p>}
            {item.evidence && <p className="text-muted-foreground mt-2 text-xs leading-5">证据：{item.evidence}</p>}
            {item.why_works && <p className="text-muted-foreground mt-1 text-xs leading-5">生效原因：{item.why_works}</p>}
          </div>
        ))}
      </div>
      {(analysis.audience || analysis.pain_point || analysis.weak_point) && (
        <div className="mt-4 grid gap-3 lg:grid-cols-3">
          {analysis.audience && <EvidenceItem label="目标人群" value={analysis.audience} />}
          {analysis.pain_point && <EvidenceItem label="核心痛点" value={analysis.pain_point} />}
          {analysis.weak_point && <EvidenceItem label="5A 断裂点" value={analysis.weak_point} />}
        </div>
      )}
      {(analysis.framework_type || analysis.layout || analysis.selling_point_style) && (
        <div className="bg-muted/40 mt-4 grid gap-2 rounded-xl p-4 text-sm lg:grid-cols-3">
          {analysis.framework_type && <p><span className="text-muted-foreground">框架：</span>{analysis.framework_type}</p>}
          {analysis.layout && <p><span className="text-muted-foreground">布局：</span>{analysis.layout}</p>}
          {analysis.selling_point_style && <p><span className="text-muted-foreground">卖点路数：</span>{analysis.selling_point_style}</p>}
        </div>
      )}
      {(analysis.text_blocks?.length ?? 0) > 0 && (
        <div className="mt-4">
          <h3 className="text-sm font-medium">参考图文字任务</h3>
          <div className="mt-2 grid gap-2 lg:grid-cols-2">
            {analysis.text_blocks?.map((block, index) => (
              <div key={`${block.position}-${index}`} className="rounded-xl border p-3 text-sm">
                <p className="font-medium">{block.position || `文字块 ${index + 1}`} · {block.content}</p>
                <p className="text-muted-foreground mt-1 text-xs leading-5">任务：{block.role || '待确认'}；层级：{block.style || '待确认'}</p>
              </div>
            ))}
          </div>
        </div>
      )}
      {analysis.formula && (
        <div className="bg-muted/40 mt-4 rounded-xl p-4">
          <p className="text-sm font-medium">爆款公式</p>
          <p className="mt-1 text-sm">{analysis.formula}</p>
          {analysis.key_success && <p className="text-muted-foreground mt-2 text-xs leading-5">成功关键：{analysis.key_success}</p>}
        </div>
      )}
      {((analysis.transferable?.length ?? 0) > 0 || (analysis.non_transferable?.length ?? 0) > 0) && (
        <div className="mt-4 grid gap-3 lg:grid-cols-2">
          <BoundaryList title="可迁移" items={analysis.transferable ?? []} />
          <BoundaryList title="不可迁移" items={analysis.non_transferable ?? []} />
        </div>
      )}
    </section>
  )
}

const EvidenceItem = ({ label, value }: { label: string; value: string }) => (
  <div className="rounded-xl border p-4"><p className="text-muted-foreground text-xs">{label}</p><p className="mt-2 text-sm leading-6">{value}</p></div>
)

const BoundaryList = ({ title, items }: { title: string; items: string[] }) => (
  <div className="rounded-xl border p-4"><p className="text-sm font-medium">{title}</p><ul className="text-muted-foreground mt-2 space-y-1 text-xs leading-5">{items.map((item, index) => <li key={`${item}-${index}`}>· {item}</li>)}</ul></div>
)

export const AnalysisPanel = ({ analysis }: AnalysisPanelProps) => (
  <section className="bg-card rounded-2xl border p-5">
    <div className="flex items-center justify-between gap-3">
      <h2 className="font-semibold">拆解结论</h2>
      {analysis.category_guess && <Badge variant="secondary">{analysis.category_guess}</Badge>}
    </div>
    <p className="text-muted-foreground mt-2 line-clamp-2 text-sm leading-6">{analysis.overall || analysis.formula || '参考图已拆解，可以继续生成方案。'}</p>
    <div className="mt-4 grid gap-4 md:grid-cols-3">
      {[
        ['目标人群', analysis.audience || analysis.people?.form_name],
        ['核心痛点', analysis.pain_point || analysis.need?.form_name],
        ['改进机会', analysis.weak_point || analysis.key_success],
      ].map(([label, value]) => <div key={label} className="border-l-2 pl-3"><p className="text-muted-foreground text-xs">{label}</p><p className="mt-1 line-clamp-2 text-sm leading-6">{value || '完整拆解中查看'}</p></div>)}
    </div>
    <details className="group mt-4 border-t pt-3">
      <summary className="text-muted-foreground flex cursor-pointer list-none items-center gap-2 text-sm hover:text-foreground [&::-webkit-details-marker]:hidden"><ChevronDown className="size-4 transition-transform group-open:rotate-180" />查看完整拆解</summary>
      <div className="mt-4"><FullAnalysis analysis={analysis} /></div>
    </details>
  </section>
)
