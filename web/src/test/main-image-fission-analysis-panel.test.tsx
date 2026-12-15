import { screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { renderWithProviders } from '@/test/render'
import { AnalysisPanel } from '@/plugins/main-image-fission/components/analysis-panel'

describe('AnalysisPanel', () => {
  it('完整展示三元拆解中的形态、手法、证据和生效原因', () => {
    renderWithProviders(
      <AnalysisPanel
        analysis={{
          overall: '整体判断',
          scene: {
            form_code: 'S6',
            form_name: '纯色棚拍',
            form_detail: '低干扰的纯色背景',
            method_code: 'M2',
            method_name: '对角构图',
            method_detail: '产品沿对角线排列',
            evidence: '背景无额外道具',
            why_works: '能让视线集中到产品',
          },
        }}
      />
    )

    expect(screen.getByText('低干扰的纯色背景')).not.toBeVisible()
    screen.getByText('查看完整拆解').closest('details')!.open = true
    expect(screen.getByText('低干扰的纯色背景')).toBeVisible()
    expect(screen.getByText('S6')).toBeInTheDocument()
    expect(screen.getByText('纯色棚拍')).toBeInTheDocument()
    expect(screen.getByText('低干扰的纯色背景')).toBeInTheDocument()
    expect(screen.getByText('M2 · 对角构图')).toBeInTheDocument()
    expect(screen.getByText('产品沿对角线排列')).toBeInTheDocument()
    expect(screen.getByText('证据：背景无额外道具')).toBeInTheDocument()
    expect(screen.getByText('生效原因：能让视线集中到产品')).toBeInTheDocument()
  })
})
