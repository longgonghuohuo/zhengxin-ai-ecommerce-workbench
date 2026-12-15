import { useState } from 'react'
import { toast } from 'sonner'
import { installPlugin as installPluginApi } from '../api'
import type { PluginInstallRequest, PluginInstallResponse } from '../types'

interface InstallResult {
  success: boolean
  message: string
  logs?: string[]
  plugin?: any
  backupPath?: string
  conflictInfo?: any[]
}

export function usePluginInstall() {
  const [installing, setInstalling] = useState(false)
  const [installResult, setInstallResult] = useState<InstallResult | null>(null)

  const installPlugin = async (request: PluginInstallRequest): Promise<void> => {
    setInstalling(true)
    setInstallResult(null)

    try {
      const response = await installPluginApi(request)

      // 处理后端返回的数据格式 - axios拦截器已自动解包响应
      if (response) {
        const result = response

        // 检查是否是新的 PluginInstallResponse 格式
        if (result.success !== undefined && result.logs) {
          // 新的安装响应格式
          setInstallResult({
            success: result.success,
            message: result.message,
            logs: result.logs,
            plugin: result.plugin,
            backupPath: result.backupPath,
            conflictInfo: result.conflictInfo,
          })

          if (result.success) {
            toast.success(result.message || '插件安装成功')
            console.log('插件安装成功', result)
          } else {
            console.error('插件安装失败:', result)
            toast.error(result.message || '插件安装失败')
          }
        } else if (Array.isArray(result)) {
          // 兼容旧的 autoCode/installPlugin 返回格式: [{ code: number, msg: string }, ...]
          const messages = result
            .map((item: any, index: number) => `${index + 1}.${item.msg}`)
            .join('\n')
          const success = result.every((item: any) => item.code !== -1)

          setInstallResult({
            success,
            message: success ? '插件安装成功' : '插件安装部分失败',
            logs: result.map((item: any) => item.msg),
          })

          if (success) {
            toast.success('插件安装成功')
            console.log('插件安装成功', result)
          } else {
            console.error('插件安装失败:', result)
            toast.error('插件安装失败')
          }
        } else {
          // 其他格式
          setInstallResult({
            success: true,
            message: result.message || '插件安装成功',
            plugin: result.plugin,
          })

          toast.success('插件安装成功')
        }

        console.log('安装结果:', result)

        return
      } else {
        throw new Error('安装响应格式错误')
      }
    } catch (error: any) {
      const errorMessage = error.response?.data?.msg || error.message || '安装失败'

      console.error('插件安装错误:', error)
      console.error('错误详情:', {
        message: error.message,
        response: error.response?.data,
        status: error.response?.status,
        statusText: error.response?.statusText,
      })

      setInstallResult({
        success: false,
        message: errorMessage,
      })

      toast.error(errorMessage)
      throw error
    } finally {
      setInstalling(false)
    }
  }

  const clearResult = () => {
    setInstallResult(null)
  }

  return {
    installing,
    installResult,
    installPlugin,
    clearResult,
  }
}
