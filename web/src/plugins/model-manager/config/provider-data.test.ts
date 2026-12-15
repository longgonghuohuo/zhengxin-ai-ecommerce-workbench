import { describe, expect, it } from 'vitest'
import { getProvider, getRecommendedModels } from './provider-data'

describe('秘塔 MiniMax H3 服务商目录', () => {
  it('使用独立服务商配置，避免覆盖 MiniMax 大模型与语音密钥', () => {
    const provider = getProvider('metaso_h3')

    expect(provider).toMatchObject({
      id: 'metaso_h3',
      name: '秘塔 MiniMax H3',
      apiHost: 'https://metaso.cn/api/minimax',
      isSystem: true,
    })
    expect(getRecommendedModels('metaso_h3', 'video')).toEqual([
      { id: 'MiniMax-H3', name: 'MiniMax H3', type: 'video' },
    ])
  })
})
