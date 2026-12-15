import { createElement, type ComponentType } from 'react'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import type {
  FissionPlan,
  UpdateFissionPlanBriefRequest,
} from '../types'

const plan: FissionPlan = {
  ID: 7,
  CreatedAt: '',
  UpdatedAt: '',
  orgId: 1,
  taskId: 1,
  position: 1,
  newFormula: 'S1×P1×N1',
  title: '清爽洁面',
  inherited: '',
  changed: '',
  targetsWeakness: '',
  sceneDesc: '深绿色石材台面',
  subjectDesc: '两支商品前后错落',
  atmosphere: '柔和侧光',
  composition: '视线从标题落到包装',
  textOverlay: '标题：清爽洁面',
  textBlocks: [{ role: 'title', content: '清爽洁面', zone: '顶部' }],
  imagePrompt: '【素材说明】第1张是用户产品。',
  validation: [],
  promptEditVersion: 1,
  promptDirty: false,
  status: 'draft',
  modelName: '',
  errorMessage: '',
}

describe('PlanBriefEditor', () => {
  it('保存后端约定的结构化简报，提示词保持只读', async () => {
    const components = await import('./index')
    const PlanBriefEditor = Reflect.get(components, 'PlanBriefEditor') as
      | ComponentType<{
          plan: FissionPlan
          disabled?: boolean
          onSaveBrief: (input: UpdateFissionPlanBriefRequest) => Promise<unknown>
        }>
      | undefined
    const onSaveBrief = vi.fn().mockResolvedValue(undefined)

    expect(PlanBriefEditor).toBeTypeOf('function')
    if (!PlanBriefEditor) return
    render(createElement(PlanBriefEditor, { plan, onSaveBrief }))

    expect(screen.getByRole('textbox', { name: '拼装后的生图提示词' })).toHaveAttribute(
      'readonly'
    )
    fireEvent.click(screen.getByRole('button', { name: '保存方案简报' }))

    await waitFor(() =>
      expect(onSaveBrief).toHaveBeenCalledWith({
        planId: 7,
        textBlocks: [{ role: 'title', content: '清爽洁面', zone: '顶部' }],
        sceneDesc: '深绿色石材台面',
        subjectDesc: '两支商品前后错落',
        composition: '视线从标题落到包装',
        atmosphere: '柔和侧光',
      })
    )
  })

  it('删除文字块后仅提交保留的文字块', async () => {
    const { PlanBriefEditor } = await import('./plan-brief-editor')
    const onSaveBrief = vi.fn().mockResolvedValue(undefined)
    render(
      <PlanBriefEditor
        plan={{
          ...plan,
          textBlocks: [
            ...plan.textBlocks,
            { role: 'benefit', content: '清爽不紧绷', zone: '底部左' },
          ],
        }}
        onSaveBrief={onSaveBrief}
      />
    )

    fireEvent.click(screen.getByRole('button', { name: '删除文字块 2' }))
    expect(screen.queryByDisplayValue('清爽不紧绷')).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: '保存方案简报' }))

    await waitFor(() =>
      expect(onSaveBrief).toHaveBeenCalledWith(
        expect.objectContaining({
          textBlocks: [{ role: 'title', content: '清爽洁面', zone: '顶部' }],
        })
      )
    )
  })
})
