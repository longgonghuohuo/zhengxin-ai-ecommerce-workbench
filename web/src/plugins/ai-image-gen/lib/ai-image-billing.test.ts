import { describe, expect, it } from 'vitest'
import type { AiImageResponse } from '../types'
import {
  canDeleteAiImage,
  canRetryAiImage,
  getAiImageBillingSummary,
  getAiImageDeleteBlockedMessage,
} from './ai-image-billing'

const task = (patch: Partial<AiImageResponse> = {}): AiImageResponse => ({
  ID: 1,
  CreatedAt: '2026-08-28T00:00:00Z',
  UpdatedAt: '2026-08-28T00:00:00Z',
  DeletedAt: '',
  model: 'image-model',
  taskId: 'task-1',
  action: 'generate',
  prompt: 'test',
  aspectRatio: '1:1',
  sourceImages: '[]',
  resultImages: '[]',
  sourceImageList: [],
  resultImageList: [],
  status: 'unknown',
  errorMessage: '',
  billingStatus: 'unknown',
  billingQuantity: 1,
  billingIntendedPoints: 12,
  chargedPoints: 0,
  billingErrorCode: 'outcome_unknown',
  canDelete: false,
  deleteBlockedReason: 'billing_outcome_unknown',
  ...patch,
})

describe('ai image billing presentation', () => {
  it('blocks delete and retry while generation or billing is nonterminal', () => {
    expect(canDeleteAiImage(task())).toBe(false)
    expect(canRetryAiImage(task())).toBe(false)
    expect(canDeleteAiImage(task({ status: 'processing', billingStatus: 'pending', deleteBlockedReason: 'generation_in_progress' }))).toBe(false)
    expect(canDeleteAiImage(task({ status: 'processing', billingStatus: 'succeeded', canDelete: true, deleteBlockedReason: '' }))).toBe(false)
    expect(getAiImageDeleteBlockedMessage(task())).toContain('账务')
  })

  it('states confirmed charged points without exposing raw error codes', () => {
    const charged = task({ billingStatus: 'succeeded', chargedPoints: 12, billingErrorCode: '', canDelete: true, deleteBlockedReason: '' })
    expect(getAiImageBillingSummary(charged)).toBe('已确认扣除 12 积分')
  })

  it('uses a safe operator message for unknown billing codes', () => {
    const unknownCode = task({ billingErrorCode: 'raw_database_secret=do-not-render' })
    const summary = getAiImageBillingSummary(unknownCode)
    expect(summary).not.toContain('raw_database_secret')
    expect(summary).toContain('管理员')
  })

  it('allows retry only for a definite uncharged failure', () => {
    const definiteFailure = task({
      status: 'failed',
      billingStatus: 'failed',
      billingErrorCode: 'not_chargeable',
      canDelete: true,
      deleteBlockedReason: '',
    })
    expect(canDeleteAiImage(definiteFailure)).toBe(true)
    expect(canRetryAiImage(definiteFailure)).toBe(true)
    expect(canRetryAiImage(task({
      status: 'failed',
      billingStatus: 'failed',
      billingErrorCode: 'deduction_failed',
      canDelete: true,
      deleteBlockedReason: '',
    }))).toBe(false)
  })
})
