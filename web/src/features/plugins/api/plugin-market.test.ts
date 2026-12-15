import { beforeEach, describe, expect, it, vi } from 'vitest'

const { postMock } = vi.hoisted(() => ({
  postMock: vi.fn(),
}))

vi.mock('@/lib/axios', () => ({
  default: {
    get: vi.fn(),
    post: postMock,
  },
}))

import { installPlugin } from './plugin-market'
import { PluginConflictStrategy, PluginInstallMode } from '../types'

describe('installPlugin', () => {
  beforeEach(() => {
    postMock.mockReset()
    postMock.mockResolvedValue({
      success: true,
      message: '安装成功',
      logs: [],
    })
  })

  it('uploads the previously packaged skill ZIP to the backend multipart endpoint', async () => {
    const file = new File(['zip-content'], 'ecom-details-image.zip', {
      type: 'application/zip',
    })

    await installPlugin({
      file,
      installMode: PluginInstallMode.Overwrite,
      conflictStrategy: PluginConflictStrategy.Backup,
      autoActivate: false,
      createBackup: true,
      skipDependencyCheck: false,
      force: true,
    })

    expect(postMock).toHaveBeenCalledTimes(1)
    const [path, body] = postMock.mock.calls[0]
    expect(path).toBe('/autoCode/installPlugin')
    expect(body).toBeInstanceOf(FormData)
    expect(body.get('plug')).toBe(file)
    expect(body.get('installMode')).toBe('overwrite')
    expect(body.get('conflictStrategy')).toBe('backup')
    expect(body.get('autoActivate')).toBe('false')
    expect(body.get('createBackup')).toBe('true')
    expect(body.get('skipDependencyCheck')).toBe('false')
    expect(body.get('force')).toBe('true')
  })

  it('routes URL installs to the JSON URL endpoint', async () => {
    await installPlugin({
      url: 'https://example.com/ecom-details-image.zip',
      installMode: PluginInstallMode.Install,
      conflictStrategy: PluginConflictStrategy.Ask,
      autoActivate: true,
      createBackup: true,
      skipDependencyCheck: false,
      force: false,
    })

    expect(postMock).toHaveBeenCalledWith('/autoCode/installPluginFromURL', {
      url: 'https://example.com/ecom-details-image.zip',
      installMode: 'install',
      conflictStrategy: 'ask',
      autoActivate: true,
      createBackup: true,
      skipDependencyCheck: false,
      force: false,
    })
  })

  it('rejects an ambiguous request before sending anything', async () => {
    const file = new File(['zip-content'], 'ecom-details-image.zip', {
      type: 'application/zip',
    })

    await expect(
      installPlugin({ file, url: 'https://example.com/ecom-details-image.zip' })
    ).rejects.toThrow('只能选择一种插件来源')
    expect(postMock).not.toHaveBeenCalled()
  })

  it('rejects a request without a supported source', async () => {
    await expect(installPlugin({})).rejects.toThrow('请选择插件文件或填写插件地址')
    expect(postMock).not.toHaveBeenCalled()
  })
})
