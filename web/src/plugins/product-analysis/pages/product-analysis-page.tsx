import { useEffect, useMemo, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { BrainCircuit, DatabaseZap, ShieldCheck } from 'lucide-react'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { useAuthStore } from '@/store/auth.store'
import { getProductAnalysisConfig, getProductAnalysisKnowledgeBases } from '../api'
import { KnowledgeBaseSelector } from '../components/knowledge-base-selector'
import { ProductAnalysisShadow } from '../components/product-analysis-shadow'

export default function ProductAnalysisPage() {
  const orgId = useAuthStore((state) => state.user?.org_id ?? null)
  const [selectedKnowledgeBaseIDs, setSelectedKnowledgeBaseIDs] = useState<number[]>([])
  const [busy, setBusy] = useState(false)
  const configQuery = useQuery({
    queryKey: ['product-analysis', orgId, 'config'],
    queryFn: getProductAnalysisConfig,
    staleTime: 60_000,
  })
  const knowledgeQuery = useQuery({
    queryKey: ['product-analysis', orgId, 'knowledge-base-options'],
    queryFn: getProductAnalysisKnowledgeBases,
    enabled: orgId !== null,
    staleTime: 30_000,
  })
  const config = configQuery.data
  const options = useMemo(() => knowledgeQuery.data ?? [], [knowledgeQuery.data])
  const maxSelected = config?.maxKnowledgeBaseIDs ?? 5

  useEffect(() => {
    const available = new Set(options.map((option) => option.id))
    setSelectedKnowledgeBaseIDs((current) => current.filter((id) => available.has(id)))
  }, [options])

  useEffect(() => {
    setSelectedKnowledgeBaseIDs([])
  }, [orgId])

  return (
    <div className="w-full space-y-4 pb-8">
      <Card className="mx-0 border-border/70 shadow-sm">
        <CardHeader className="pb-3">
          <div className="flex flex-col gap-3 lg:flex-row lg:items-start lg:justify-between">
            <div>
              <CardTitle className="flex items-center gap-2 text-lg">
                <BrainCircuit className="size-5 text-primary" />
                授权知识库（可选）
              </CardTitle>
              <CardDescription className="mt-1 max-w-3xl leading-6">
                只会检索你当前有权访问的知识库，并用于市场、竞品、详情页、买家和完整分析。内功问诊继续使用原有固定证据链，不注入动态知识。零选择时完整保留原产品分析路径。
              </CardDescription>
            </div>
            <div className="flex flex-wrap gap-2 text-xs text-muted-foreground">
              <span className="inline-flex items-center gap-1 rounded-full bg-muted px-3 py-1.5">
                <ShieldCheck className="size-3.5" /> 用户权限校验
              </span>
              <span className="inline-flex items-center gap-1 rounded-full bg-muted px-3 py-1.5">
                <DatabaseZap className="size-3.5" /> 服务端检索与裁剪
              </span>
            </div>
          </div>
        </CardHeader>
        <CardContent>
          <KnowledgeBaseSelector
            options={options}
            value={selectedKnowledgeBaseIDs}
            maxSelected={maxSelected}
            disabled={busy}
            loading={knowledgeQuery.isLoading}
            onChange={setSelectedKnowledgeBaseIDs}
          />
          {knowledgeQuery.isError ? (
            <p className="mt-3 text-sm text-destructive">无法读取知识库列表，请检查角色权限后重试。</p>
          ) : null}
        </CardContent>
      </Card>

      <ProductAnalysisShadow
        key={orgId ?? 'no-org'}
        knowledgeBaseIDs={selectedKnowledgeBaseIDs}
        onBusyChange={setBusy}
      />
    </div>
  )
}
