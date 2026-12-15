import { useState } from 'react'
import { Button } from '@/components/ui/button'
import { PageHeader } from '@/components/ui/page-header'
import { Input } from '@/components/ui/input'
import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Separator } from '@/components/ui/separator'
import { SearchIcon, UploadIcon, LinkIcon, PlusIcon } from 'lucide-react'
import { PaginationWrapper } from '@/components/common/PaginationWrapper'
import { FilePreview } from '../components/FilePreview'
import { FileActions } from '../components/FileActions'
import { useFileManagement } from '../hooks/useFileManagement'
import { formatDate } from '@/lib/utils'

export default function FileManagePage() {
  const {
    files,
    categories,
    loading,
    categoriesLoading,
    searchParams,
    pagination,
    handleSearch,
    handlePageChange,
    handlePageSizeChange,
    handleDeleteFile,
    handleEditFileName,
    handleImportUrls,
    handleUploadFile,
    handleDownloadFile,
  } = useFileManagement()

  const [searchKeyword, setSearchKeyword] = useState('')

  // 处理搜索
  const onSearch = () => {
    handleSearch(searchKeyword)
  }

  // 处理搜索输入
  const onSearchKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter') {
      onSearch()
    }
  }

  // 构建分类树（添加"全部分类"选项）
  const categoryTree = [
    { ID: 0, name: '全部分类', pid: 0, CreatedAt: '', UpdatedAt: '', children: [] },
    ...categories,
  ]

  return (
    <div className="space-y-6">
      <PageHeader title="文件管理" description="管理系统中的文件和附件" />

      <div className="flex gap-6">
        {/* 左侧分类树 */}
        <Card className="w-64 flex-shrink-0">
          <CardHeader className="pb-3">
            <CardTitle className="text-base">文件分类</CardTitle>
          </CardHeader>
          <CardContent className="pt-0">
            <div className="space-y-1">
              {categoriesLoading ? (
                <div className="space-y-2">
                  {[...Array(5)].map((_, i) => (
                    <div key={i} className="h-8 bg-muted rounded animate-pulse" />
                  ))}
                </div>
              ) : (
                categoryTree.map((category) => (
                  <div key={category.ID}>
                    <Button
                      variant={searchParams.classId === category.ID ? 'secondary' : 'ghost'}
                      className="w-full justify-start h-8 px-2"
                      onClick={() => handleSearch(searchParams.keyword, category.ID)}
                    >
                      <span className="truncate">{category.name}</span>
                    </Button>
                    {/* 这里可以添加子分类的递归渲染 */}
                  </div>
                ))
              )}
            </div>

            <Separator className="my-4" />

            <Button
              variant="outline"
              size="sm"
              className="w-full"
              onClick={() => {
                // TODO: 打开添加分类对话框
              }}
            >
              <PlusIcon className="h-4 w-4 mr-2" />
              添加分类
            </Button>
          </CardContent>
        </Card>

        {/* 右侧文件列表 */}
        <div className="flex-1">
          <Card>
            <CardHeader>
              <div className="flex items-center justify-between">
                <CardTitle>文件列表</CardTitle>
                <div className="flex items-center gap-2">
                  {/* 搜索框 */}
                  <div className="flex items-center gap-2">
                    <Input
                      placeholder="请输入文件名或备注"
                      value={searchKeyword}
                      onChange={(e) => setSearchKeyword(e.target.value)}
                      onKeyDown={onSearchKeyDown}
                      className="w-72"
                    />
                    <Button onClick={onSearch} size="sm">
                      <SearchIcon className="h-4 w-4" />
                    </Button>
                  </div>

                  {/* 操作按钮 */}
                  <Button size="sm" variant="outline">
                    <UploadIcon className="h-4 w-4 mr-2" />
                    上传文件
                  </Button>

                  <Button size="sm" variant="outline">
                    <LinkIcon className="h-4 w-4 mr-2" />
                    导入URL
                  </Button>
                </div>
              </div>
            </CardHeader>

            <CardContent>
              {loading ? (
                <div className="space-y-4">
                  {[...Array(5)].map((_, i) => (
                    <div key={i} className="flex items-center gap-4 p-4 border rounded-lg">
                      <div className="w-20 h-20 bg-muted rounded animate-pulse" />
                      <div className="flex-1 space-y-2">
                        <div className="h-4 bg-muted rounded animate-pulse" />
                        <div className="h-3 bg-muted rounded animate-pulse w-1/2" />
                      </div>
                      <div className="w-24 h-8 bg-muted rounded animate-pulse" />
                    </div>
                  ))}
                </div>
              ) : files.length === 0 ? (
                <div className="text-center py-12">
                  <p className="text-muted-foreground">暂无文件</p>
                </div>
              ) : (
                <div className="space-y-4">
                  {files.map((file) => (
                    <div
                      key={file.ID}
                      className="flex items-center gap-4 p-4 border rounded-lg hover:bg-muted/50 transition-colors"
                    >
                      {/* 文件预览 */}
                      <FilePreview file={file} size="medium" />

                      {/* 文件信息 */}
                      <div className="flex-1 min-w-0">
                        <div className="flex items-center gap-2 mb-1">
                          <h3
                            className="font-medium truncate cursor-pointer hover:text-primary"
                            onClick={() => {
                              // TODO: 打开编辑文件名对话框
                            }}
                          >
                            {file.name}
                          </h3>
                          <Badge variant="secondary" className="text-xs">
                            {file.tag.toUpperCase()}
                          </Badge>
                        </div>
                        <p className="text-sm text-muted-foreground truncate mb-1">{file.url}</p>
                        <p className="text-xs text-muted-foreground">
                          更新于 {formatDate(file.UpdatedAt)}
                        </p>
                      </div>

                      {/* 操作按钮 */}
                      <FileActions
                        file={file}
                        onEdit={handleEditFileName}
                        onDelete={handleDeleteFile}
                        onDownload={handleDownloadFile}
                      />
                    </div>
                  ))}
                </div>
              )}

              {/* 分页 */}
              {pagination.total > 0 && (
                <div className="mt-6">
                  <PaginationWrapper
                    page={pagination.page}
                    pageSize={pagination.pageSize}
                    total={pagination.total}
                    onPageChange={handlePageChange}
                    showInfo
                  />
                </div>
              )}
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  )
}
