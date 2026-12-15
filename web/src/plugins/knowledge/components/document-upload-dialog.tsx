import React, { useState } from 'react'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { Progress } from '@/components/ui/progress'
import { Badge } from '@/components/ui/badge'
import { Separator } from '@/components/ui/separator'
import { FileText, X } from 'lucide-react'
import { DocumentUpload } from './document-upload'
import { SplitterConfig, SplitterPreviewContent } from './splitter-config'
import type { SplitterConfig as ISplitterConfig } from '../types'

interface DocumentUploadDialogProps {
  isOpen: boolean
  onOpenChange: (open: boolean) => void
  onUpload: (files: File[], splitterConfig?: ISplitterConfig) => Promise<void>
  isUploading: boolean
  uploadProgress: number
  knowledgeBaseName?: string
}

export const DocumentUploadDialog: React.FC<DocumentUploadDialogProps> = ({
  isOpen,
  onOpenChange,
  onUpload,
  isUploading,
  uploadProgress,
  knowledgeBaseName,
}) => {
  const [selectedFiles, setSelectedFiles] = useState<File[]>([])
  const [isPreviewMode, setIsPreviewMode] = useState(false)
  const [splitterConfig, setSplitterConfig] = useState<ISplitterConfig>({
    type: 'recursive',
    chunkSize: 1000,
    overlapSize: 200,
    customSeparators: ['\n\n', '\n', '。', '！', '？', '，', ' '],
  })

  const handleFilesSelected = (files: File[]) => {
    setSelectedFiles(files)
  }

  const handleRemoveFile = (index: number) => {
    setSelectedFiles((files) => files.filter((_, i) => i !== index))
  }

  const handleConfirmUpload = async () => {
    if (selectedFiles.length > 0) {
      await onUpload(selectedFiles, splitterConfig)
      setSelectedFiles([]) // 上传完成后清空文件列表
    }
  }

  const handleCancel = () => {
    setSelectedFiles([])
    setIsPreviewMode(false)
    onOpenChange(false)
  }

  const handlePreviewToggle = (isPreview: boolean) => {
    setIsPreviewMode(isPreview)
  }

  const formatFileSize = (bytes: number) => {
    if (bytes === 0) return '0 Bytes'
    const k = 1024
    const sizes = ['Bytes', 'KB', 'MB', 'GB']
    const i = Math.floor(Math.log(bytes) / Math.log(k))
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
  }

  return (
    <Dialog open={isOpen} onOpenChange={handleCancel}>
      <DialogContent
        className={`${isPreviewMode ? 'sm:max-w-[1200px] max-h-[90vh]' : 'sm:max-w-[800px] max-h-[90vh]'} ${isPreviewMode ? 'flex flex-col' : 'overflow-y-auto'}`}
      >
        <DialogHeader className={isPreviewMode ? 'flex-shrink-0' : ''}>
          <DialogTitle>上传文档到知识库</DialogTitle>
          <DialogDescription>
            选择文件上传到{knowledgeBaseName ? `"${knowledgeBaseName}"` : ''}
            知识库。 文件将被自动处理并添加到知识库中。
          </DialogDescription>
        </DialogHeader>

        <div
          className={`space-y-4 py-4 ${isPreviewMode ? 'grid grid-cols-2 gap-6 flex-1 overflow-hidden' : ''}`}
        >
          {/* 左侧：文件上传和配置区域 */}
          <div className={`space-y-4 ${isPreviewMode ? 'overflow-y-auto' : ''}`}>
            {/* 文件上传区域 */}
            {!isUploading && selectedFiles.length === 0 && (
              <DocumentUpload
                onFilesSelected={handleFilesSelected}
                acceptedFileTypes=".pdf,.txt,.md,.docx,.doc,.html,.xlsx,.xls,.csv"
                maxFileSize={20}
                multiple={true}
                isUploading={false}
              />
            )}

            {/* 已选择的文件列表 */}
            {selectedFiles.length > 0 && !isUploading && (
              <div className="space-y-3">
                <div className="flex items-center justify-between">
                  <h4 className="text-sm font-medium">已选择 {selectedFiles.length} 个文件</h4>
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={() => setSelectedFiles([])}
                    className="text-muted-foreground hover:text-foreground"
                  >
                    清空全部
                  </Button>
                </div>

                <div
                  className={`${isPreviewMode ? 'max-h-48' : 'max-h-60'} overflow-y-auto space-y-2`}
                >
                  {selectedFiles.map((file, index) => (
                    <div
                      key={index}
                      className="flex items-center justify-between p-3 border rounded-lg bg-muted/50"
                    >
                      <div className="flex items-center space-x-3 flex-1 min-w-0">
                        <FileText className="w-5 h-5 text-muted-foreground flex-shrink-0" />
                        <div className="flex-1 min-w-0">
                          <p className="text-sm font-medium truncate">{file.name}</p>
                          <div className="flex items-center space-x-2 mt-1">
                            <Badge variant="secondary" className="text-xs">
                              {formatFileSize(file.size)}
                            </Badge>
                            <Badge variant="outline" className="text-xs">
                              {file.type || '未知类型'}
                            </Badge>
                          </div>
                        </div>
                      </div>
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => handleRemoveFile(index)}
                        className="text-muted-foreground hover:text-destructive flex-shrink-0"
                      >
                        <X className="w-4 h-4" />
                      </Button>
                    </div>
                  ))}
                </div>
              </div>
            )}

            {/* 切割器配置 */}
            {selectedFiles.length > 0 && !isUploading && (
              <>
                <Separator />
                <SplitterConfig
                  value={splitterConfig}
                  onChange={setSplitterConfig}
                  onPreviewToggle={handlePreviewToggle}
                  renderPreviewExternal={true}
                  previewFiles={selectedFiles}
                />
              </>
            )}

            {/* 上传进度 */}
            {isUploading && (
              <div className="space-y-3">
                <h4 className="text-sm font-medium">正在上传文件...</h4>
                <div className="space-y-2">
                  <div className="flex justify-between text-sm">
                    <span>上传进度</span>
                    <span>{Math.round(uploadProgress)}%</span>
                  </div>
                  <Progress value={uploadProgress} className="h-2" />
                </div>
              </div>
            )}
          </div>

          {/* 右侧：预览区域（仅在预览模式下显示） */}
          {isPreviewMode && (
            <div className="border-l pl-6 h-full overflow-hidden">
              <SplitterPreviewContent config={splitterConfig} previewFiles={selectedFiles} />
            </div>
          )}
        </div>

        <DialogFooter
          className={
            isPreviewMode
              ? 'flex-shrink-0 border-t bg-background/95 backdrop-blur supports-[backdrop-filter]:bg-background/60'
              : ''
          }
        >
          <Button variant="outline" onClick={handleCancel} disabled={isUploading}>
            取消
          </Button>

          {selectedFiles.length > 0 && !isUploading && (
            <Button onClick={handleConfirmUpload} disabled={isUploading}>
              确认上传 ({selectedFiles.length} 个文件)
            </Button>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

export default DocumentUploadDialog
