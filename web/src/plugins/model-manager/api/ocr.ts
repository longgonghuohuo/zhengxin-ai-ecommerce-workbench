import service from '@/lib/axios'
import type { OcrOutcome, RecognizeImageRequest } from '../types'

/**
 * 图片识别(OCR)：把图片里的文字/版面转成文本或 Markdown。
 * imageUrl / imageBase64 二选一。
 */
export const recognizeImage = async (data: RecognizeImageRequest): Promise<OcrOutcome> => {
  return service({
    url: '/MM/ocr/recognizeImage',
    method: 'post',
    data,
  })
}
