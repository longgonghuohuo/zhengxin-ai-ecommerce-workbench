import { useLayoutEffect, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import ProductAnalysisApp from '../source/product-analysis-app'
import productAnalysisStyles from '../source/styles/product-analysis.css?raw'

interface ProductAnalysisShadowProps {
  knowledgeBaseIDs: number[]
  onBusyChange: (busy: boolean) => void
}

export function ProductAnalysisShadow({
  knowledgeBaseIDs,
  onBusyChange,
}: ProductAnalysisShadowProps) {
  const hostRef = useRef<HTMLDivElement>(null)
  const [container, setContainer] = useState<HTMLDivElement | null>(null)

  useLayoutEffect(() => {
    const host = hostRef.current
    if (!host) return
    const shadow = host.shadowRoot ?? host.attachShadow({ mode: 'open' })
    const style = document.createElement('style')
    style.textContent = productAnalysisStyles
    const root = document.createElement('div')
    root.className = 'product-analysis-root'
    shadow.append(style, root)
    setContainer(root)
    return () => {
      setContainer(null)
      root.remove()
      style.remove()
    }
  }, [])

  return (
    <div ref={hostRef} className="block w-full">
      {container
        ? createPortal(
            <ProductAnalysisApp
              knowledgeBaseIDs={knowledgeBaseIDs}
              onBusyChange={onBusyChange}
            />,
            container
          )
        : null}
    </div>
  )
}
