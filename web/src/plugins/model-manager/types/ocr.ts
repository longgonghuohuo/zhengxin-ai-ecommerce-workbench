// 图片识别(OCR)类型

/** 识别模式：markdown=版面转 Markdown / text=纯文本 / grounding=带版面坐标 */
export type OcrMode = 'markdown' | 'text' | 'grounding'

/** 一个版面块（仅 grounding 模式返回） */
export interface OcrBlock {
  /** 块类型：title / text / table / figure ... */
  label: string
  /** 该块文字内容 */
  text: string
  /** 归一化坐标 [x1,y1,x2,y2]，取值 0-1000（× 图片实际宽高 / 1000 得像素坐标） */
  box: number[]
}

/** 识别结果 */
export interface OcrOutcome {
  /** 清洗后的正文（已剥离 grounding 标记） */
  text: string
  /** 版面块，仅 grounding 模式非空 */
  blocks: OcrBlock[]
  /** 模型原始输出（grounding 模式含 <|ref|>/<|det|> 标记） */
  raw: string
  providerName: string
  providerType: string
  modelName: string
  promptTokens: number
  completionTokens: number
  /** 上游结束原因(stop/length…) */
  finishReason: string
  /** 是否判定为「退化复读」——图里没文字时 OCR 模型会复读同一片段直到烧光 token */
  degenerate: boolean
  /** 上游耗时(毫秒) */
  elapsedMs: number
}

/** 识别请求：imageUrl / imageBase64 二选一 */
export interface RecognizeImageRequest {
  imageUrl?: string
  imageBase64?: string
  mimeType?: string
  mode?: OcrMode
  /** 自定义提示词，非空则覆盖 mode 的内置提示词 */
  prompt?: string
  /** 指定模型；0/不传=用「默认图片识别模型」 */
  modelId?: number
}

export const OCR_MODE_OPTIONS: { value: OcrMode; label: string; description: string }[] = [
  { value: 'markdown', label: '版面转 Markdown', description: '保留标题 / 表格 / 段落结构，适合单据、长图文案' },
  { value: 'text', label: '纯文本转写', description: '只要文字，不带 Markdown 语法' },
  { value: 'grounding', label: '带版面坐标', description: '额外返回每个文本块的类型与位置框，可在图上标注' },
]
