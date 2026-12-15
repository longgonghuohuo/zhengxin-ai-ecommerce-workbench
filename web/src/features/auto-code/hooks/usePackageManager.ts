import { useState, useCallback } from 'react'
import { useRequest } from '@/hooks/useRequest'
import { toast } from 'sonner'
import { createPackage, getPackageList, deletePackage, getTemplates } from '../api'
import type { AutoCodePackage, CreatePackageRequest } from '../types'

export const usePackageManager = () => {
  const [packages, setPackages] = useState<AutoCodePackage[]>([])
  const [templates, setTemplates] = useState<string[]>([])

  // 稳定的回调函数
  const onPackageSuccess = useCallback((packages: AutoCodePackage[]) => {
    setPackages(packages)
  }, [])

  const onPackageError = useCallback((error: Error) => {
    toast.error('获取包列表失败：' + error.message)
  }, [])

  const onTemplateSuccess = useCallback((templates: string[]) => {
    setTemplates(templates)
  }, [])

  const onTemplateError = useCallback((error: Error) => {
    toast.error('获取模板列表失败：' + error.message)
  }, [])

  // 获取包列表
  const { loading: fetchingPackages, run: fetchPackages } = useRequest(getPackageList, {
    manual: true,
    onSuccess: onPackageSuccess,
    onError: onPackageError,
  })

  // 获取模板列表
  const { loading: fetchingTemplates, run: fetchTemplates } = useRequest(getTemplates, {
    manual: true,
    onSuccess: onTemplateSuccess,
    onError: onTemplateError,
  })

  // 创建包
  const { loading: creating, runAsync: createPackageAsync } = useRequest(createPackage, {
    manual: true,
    onSuccess: () => {
      toast.success('添加成功')
      fetchPackages() // 刷新列表
    },
    onError: (error: Error) => {
      toast.error('创建失败：' + error.message)
    },
  })

  // 删除包
  const { loading: deleting, runAsync: deletePackageAsync } = useRequest(deletePackage, {
    manual: true,
    onSuccess: () => {
      toast.success('删除成功!')
      fetchPackages() // 刷新列表
    },
    onError: (error: Error) => {
      toast.error('删除失败：' + error.message)
    },
  })

  // 创建包方法
  const handleCreatePackage = useCallback(
    async (data: CreatePackageRequest) => {
      try {
        await createPackageAsync(data)
        return true
      } catch (error) {
        return false
      }
    },
    [createPackageAsync]
  )

  // 删除包方法
  const handleDeletePackage = useCallback(
    async (id: number) => {
      try {
        await deletePackageAsync({ ID: id })
        return true
      } catch (error) {
        return false
      }
    },
    [deletePackageAsync]
  )

  return {
    packages,
    templates,
    loading: fetchingPackages || fetchingTemplates,
    creating,
    deleting,
    fetchPackages,
    fetchTemplates,
    handleCreatePackage,
    handleDeletePackage,
  }
}
