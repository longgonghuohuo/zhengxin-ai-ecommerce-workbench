import type { AiImageResponse } from '../types'

const BILLING_ERROR_NOT_CHARGEABLE = 'not_chargeable'

export const canDeleteAiImage = (image: AiImageResponse): boolean => {
  if (image.status === 'pending' || image.status === 'processing') return false
  if (image.billingStatus === 'processing' || image.billingStatus === 'unknown') return false
  return image.canDelete && image.deleteBlockedReason === ''
}

export const canRetryAiImage = (image: AiImageResponse): boolean =>
  image.status === 'failed' &&
  image.billingStatus === 'failed' &&
  image.billingErrorCode === BILLING_ERROR_NOT_CHARGEABLE &&
  canDeleteAiImage(image)

export const getAiImageBillingSummary = (image: AiImageResponse): string => {
  switch (image.billingStatus) {
    case 'succeeded':
      return image.chargedPoints > 0
        ? `已确认扣除 ${image.chargedPoints} 积分`
        : '已确认无需扣除积分'
    case 'failed':
      return image.billingErrorCode === BILLING_ERROR_NOT_CHARGEABLE
        ? '已确认本次未扣除积分'
        : '计费未完成，请联系管理员核对'
    case 'pending':
      return '等待计费确认'
    case 'processing':
      return '正在确认账务结果，请勿重复操作'
    case 'unknown':
    default:
      return '账务状态待确认，请联系管理员核对'
  }
}

export const getAiImageDeleteBlockedMessage = (image: AiImageResponse): string => {
  switch (image.deleteBlockedReason) {
    case 'generation_in_progress':
      return '生成任务仍在等待或处理中，不能删除'
    case 'billing_in_progress':
      return '任务账务正在处理，不能删除'
    case 'billing_outcome_unknown':
      return '任务账务结果尚未确认，不能删除；请联系管理员核对'
    case 'billing_pending_after_provider':
      return '任务已请求供应商但账务尚未收口，不能删除'
    default:
      return canDeleteAiImage(image) ? '' : '当前记录暂不能删除，请联系管理员核对账务状态'
  }
}
