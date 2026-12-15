export function ProductAnalysisEntry() {
  return (
    <section
      aria-labelledby="product-analysis-entry-title"
      className="flex flex-wrap items-center justify-between gap-4 rounded-xl border bg-card p-5"
    >
      <div className="min-w-0">
        <h2 id="product-analysis-entry-title" className="text-lg font-semibold">
          产品分析助手
        </h2>
        <p className="mt-2 text-sm leading-6 text-muted-foreground">
          进入产品分析工具，开展产品分析。
        </p>
      </div>
      <a
        href="/ai-gen/product-analysis"
        className="inline-flex items-center gap-2 rounded-md border bg-background px-4 py-2 text-sm font-medium transition-colors hover:bg-muted"
      >
        进入助手 <span aria-hidden="true">→</span>
      </a>
    </section>
  )
}
