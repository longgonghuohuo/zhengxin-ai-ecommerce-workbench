import React from 'react'
import { createRoot } from 'react-dom/client'
import '../src/index.css'
import { FeatureExamplePanel } from '../src/plugins/visual-showcase/components/feature-example-panel'
import { styleCloneExample } from '../src/plugins/style-clone/constants/style-clone-example'
createRoot(document.getElementById('root')!).render(
  <main className="min-h-dvh bg-background p-4 text-foreground md:p-6">
    <header className="mb-4">
      <h1 className="text-lg font-semibold">风格复制 · 批量出图</h1>
      <p className="text-sm text-muted-foreground">
        从风格库选择，或上传 3–8 张参考图反推，再用你的商品生成同风格图片
      </p>
    </header>
    <FeatureExamplePanel example={styleCloneExample} />
    <p className="text-sm text-muted-foreground">
      组件预览 · 正式页面下方保留原有上传、分析与出图区域。
    </p>
  </main>
)
