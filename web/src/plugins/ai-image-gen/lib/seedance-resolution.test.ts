import { describe, expect, it } from 'vitest'
import {
  getResolutionOptions,
  isMiniMaxH3Model,
  MINIMAX_H3_DURATION_OPTIONS,
  RESOLUTION_POINT_FACTOR,
} from './seedance-resolution'

describe('getResolutionOptions', () => {
  it('2.0 标准档开放全四档', () => {
    expect(getResolutionOptions('doubao-seedance-2-0-260128')).toEqual(['480p', '720p', '1080p', '4K'])
  })

  it('mini / fast / 2.5 仅 480p 与 720p', () => {
    for (const model of [
      'doubao-seedance-2-0-mini-260615',
      'doubao-seedance-2-0-fast-260128',
      'doubao-seedance-2-5-260628',
    ]) {
      expect(getResolutionOptions(model)).toEqual(['480p', '720p'])
    }
  })

  it('网关登记的 seedance 同名模型不显示选择器（后端不消费 resolution）', () => {
    expect(getResolutionOptions('seedance2.0pro-480')).toEqual([])
    expect(getResolutionOptions('seedance2.0pro-1080')).toEqual([])
  })

  it('非 Seedance 模型与 1.x 不显示选择器', () => {
    expect(getResolutionOptions('veo3')).toEqual([])
    expect(getResolutionOptions('sora-2')).toEqual([])
    expect(getResolutionOptions('doubao-seedance-1-0-pro-250528')).toEqual([])
  })

  it('MiniMax H3 的 2K 算力倍率是 768P 的两倍', () => {
    expect(getResolutionOptions('MiniMax-H3')).toEqual(['768P', '2K'])
    expect(RESOLUTION_POINT_FACTOR['768P']).toBe(1)
    expect(RESOLUTION_POINT_FACTOR['2K']).toBe(2)
  })

  it('MiniMax H3 支持 4 到 15 秒的逐秒时长', () => {
	 expect(isMiniMaxH3Model(' MiniMax-H3 ')).toBe(true)
	 expect(MINIMAX_H3_DURATION_OPTIONS).toEqual([4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15])
  })
})

describe('RESOLUTION_POINT_FACTOR', () => {
  it('倍率与后端 videoResolutionMultiplier 一致（720p 为基准）', () => {
    expect(RESOLUTION_POINT_FACTOR['480p']).toBe(0.45)
    expect(RESOLUTION_POINT_FACTOR['720p']).toBe(1)
    expect(RESOLUTION_POINT_FACTOR['1080p']).toBe(2.25)
    expect(RESOLUTION_POINT_FACTOR['4K']).toBe(9)
  })
})
