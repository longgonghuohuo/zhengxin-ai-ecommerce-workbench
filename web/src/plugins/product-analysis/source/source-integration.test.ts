import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'

const sourceFile = (relativePath: string) =>
  readFileSync(new URL(relativePath, import.meta.url), 'utf8')

describe('native product analysis source integration', () => {
  it('keeps the browser behind Nuwa APIs and removes direct fetch calls', () => {
    expect(sourceFile('./product-analysis-app.tsx')).not.toContain('fetch(')
    expect(sourceFile('./lib/neigong/client.ts')).not.toContain('fetch(')
    expect(sourceFile('./product-analysis-app.tsx')).toContain('analyzeProduct')
    expect(sourceFile('./lib/neigong/client.ts')).toContain('analyzeNeigongTask')
  })

  it('isolates the original stylesheet inside the shadow host', () => {
    const stylesheet = sourceFile('./styles/product-analysis.css')
    expect(stylesheet).not.toContain('@import "tailwindcss"')
    expect(stylesheet).toContain(':host {')
    expect(stylesheet).toContain('.product-analysis-root {')
    expect(stylesheet).not.toMatch(/^body\s*\{/mu)
  })

  it('retains the fixed inner-diagnosis completeness and export implementation', () => {
    const rules = sourceFile('./lib/neigong/rules.ts')
    const exports = sourceFile('./lib/neigong/excel-export.ts')
    expect(rules).toContain('validateEvidenceGraph')
    expect(rules).toMatch(/90/)
    expect(exports).toContain('buildNeigongWorkbook')
  })

  it('remounts the workspace on organization switch and preserves retryable transport failures', () => {
    const page = sourceFile('../pages/product-analysis-page.tsx')
    const adapter = sourceFile('../api/product-analysis.ts')
    expect(page).toContain("key={orgId ?? 'no-org'}")
    expect(page).toContain('enabled: orgId !== null')
    expect(adapter).toMatch(/if \(data\?\.ok === false\) return data\s+throw error/)
  })

  it('keeps unavailable service details out of the user workspace', () => {
    const page = sourceFile('../pages/product-analysis-page.tsx')
    expect(page).not.toContain('<Alert')
    expect(page).not.toContain('产品分析引擎连接未启用')
    expect(page).not.toContain('网站默认模型未就绪')
    expect(page).not.toContain('配置服务端引擎地址和代理 Token')
  })
})
