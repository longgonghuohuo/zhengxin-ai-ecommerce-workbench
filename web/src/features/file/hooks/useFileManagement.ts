import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { fileApi, fileUtils } from '../api'
import type { FileListRequest, NuwaFile, FileCategory, CategoryRequest } from '../types'

// 文件管理钩子
export function useFileManagement() {
  const queryClient = useQueryClient()

  // 本地状态
  const [searchParams, setSearchParams] = useState({
    keyword: '',
    classId: 0,
  })

  const [pagination, setPagination] = useState({
    page: 1,
    pageSize: 20,
    total: 0,
  })

  // 查询文件列表
  const filesQuery = useQuery({
    queryKey: ['files', searchParams, pagination.page, pagination.pageSize],
    queryFn: async () => {
      const params: FileListRequest = {
        page: pagination.page,
        pageSize: pagination.pageSize,
        keyword: searchParams.keyword || undefined,
        classId: searchParams.classId || undefined,
      }
      return await fileApi.getFileList(params)
    },
    staleTime: 30000, // 30秒内不重新请求
  })

  // 查询分类列表
  const categoriesQuery = useQuery({
    queryKey: ['file-categories'],
    queryFn: () => fileApi.getCategoryList(),
    staleTime: 10 * 60 * 1000, // 10分钟内不重新请求
  })

  // 删除文件
  const deleteFileMutation = useMutation({
    mutationFn: (file: NuwaFile) => fileApi.deleteFile({ ID: file.ID }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['files'] })
      toast.success('删除成功')
    },
    onError: (error: any) => {
      toast.error(error.message || '删除失败')
    },
  })

  // 编辑文件名
  const editFileNameMutation = useMutation({
    mutationFn: ({ file, newName }: { file: NuwaFile; newName: string }) =>
      fileApi.editFileName({
        ID: file.ID,
        name: newName,
        url: file.url,
        tag: file.tag,
        key: file.key,
        classId: file.classId,
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['files'] })
      toast.success('修改成功')
    },
    onError: (error: any) => {
      toast.error(error.message || '修改失败')
    },
  })

  // 上传文件
  const uploadFileMutation = useMutation({
    mutationFn: (formData: FormData) => fileApi.uploadFile(formData),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['files'] })
      toast.success('上传成功')
    },
    onError: (error: any) => {
      toast.error(error.message || '上传失败')
    },
  })

  // 导入URL
  const importUrlMutation = useMutation({
    mutationFn: ({ urls, classId }: { urls: string; classId: number }) => {
      const parsedUrls = fileUtils.parseImportUrls(urls, classId)
      return fileApi.importURL(parsedUrls)
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['files'] })
      toast.success('导入成功')
    },
    onError: (error: any) => {
      toast.error(error.message || '导入失败')
    },
  })

  // 工具方法
  const handleSearch = (keyword: string, classId?: number) => {
    setSearchParams({
      keyword,
      classId: classId ?? searchParams.classId,
    })
    setPagination((prev) => ({ ...prev, page: 1 }))
  }

  const handlePageChange = (page: number) => {
    setPagination((prev) => ({ ...prev, page }))
  }

  const handlePageSizeChange = (pageSize: number) => {
    setPagination((prev) => ({ ...prev, pageSize, page: 1 }))
  }

  const handleDeleteFile = (file: NuwaFile) => {
    deleteFileMutation.mutate(file)
  }

  const handleEditFileName = (file: NuwaFile, newName: string) => {
    editFileNameMutation.mutate({ file, newName })
  }

  const handleUploadFile = (formData: FormData) => {
    uploadFileMutation.mutate(formData)
  }

  const handleImportUrls = (urls: string, classId: number) => {
    importUrlMutation.mutate({ urls, classId })
  }

  const handleDownloadFile = (file: NuwaFile) => {
    fileUtils.downloadFile(file.url, file.name)
  }

  // 更新分页信息
  const files = filesQuery.data
  if (files && files.total !== pagination.total) {
    setPagination((prev) => ({ ...prev, total: files.total }))
  }

  return {
    // 数据
    files: files?.list || [],
    categories: categoriesQuery.data || [],
    pagination,
    searchParams,

    // 加载状态
    loading: filesQuery.isLoading,
    categoriesLoading: categoriesQuery.isLoading,

    // 操作
    handleSearch,
    handlePageChange,
    handlePageSizeChange,
    handleDeleteFile,
    handleEditFileName,
    handleUploadFile,
    handleImportUrls,
    handleDownloadFile,

    // 变更状态
    isDeleting: deleteFileMutation.isPending,
    isEditing: editFileNameMutation.isPending,
    isUploading: uploadFileMutation.isPending,
    isImporting: importUrlMutation.isPending,

    // 刷新
    refetch: filesQuery.refetch,
    refetchCategories: categoriesQuery.refetch,
  }
}

// 分类管理钩子
export function useCategoryManagement() {
  const queryClient = useQueryClient()

  // 添加分类
  const addCategoryMutation = useMutation({
    mutationFn: (category: CategoryRequest) => fileApi.createCategory(category),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['file-categories'] })
      toast.success('添加成功')
    },
    onError: (error: any) => {
      toast.error(error.message || '添加失败')
    },
  })

  // 删除分类
  const deleteCategoryMutation = useMutation({
    mutationFn: (id: number) => fileApi.deleteCategory({ id }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['file-categories'] })
      toast.success('删除成功')
    },
    onError: (error: any) => {
      toast.error(error.message || '删除失败')
    },
  })

  const handleAddCategory = (category: CategoryRequest) => {
    addCategoryMutation.mutate(category)
  }

  const handleDeleteCategory = (id: number) => {
    deleteCategoryMutation.mutate(id)
  }

  return {
    handleAddCategory,
    handleDeleteCategory,
    isAdding: addCategoryMutation.isPending,
    isDeleting: deleteCategoryMutation.isPending,
  }
}
