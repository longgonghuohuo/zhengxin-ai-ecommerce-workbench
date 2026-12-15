import { useState, useRef } from 'react'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Checkbox } from '@/components/ui/checkbox'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import {
  UploadIcon,
  LinkIcon,
  FileIcon,
  LoaderIcon,
  AlertCircleIcon,
  CheckCircleIcon,
  ChevronDownIcon,
  SettingsIcon,
  InfoIcon,
} from 'lucide-react'
import { usePluginFileValidation } from '../hooks/usePluginMarket'
import { formatFileSize } from '../api'
import type {
  PluginInstallDialogProps,
  PluginInstallRequest,
  PluginInstallMode,
  PluginConflictStrategy,
} from '../types'

export function PluginInstallDialog({
  open,
  onClose,
  onInstall,
  loading = false,
}: PluginInstallDialogProps) {
  console.log('PluginInstallDialog 渲染, open:', open, 'loading:', loading)

  const [activeTab, setActiveTab] = useState('file')
  const [url, setUrl] = useState('')
  const [selectedFile, setSelectedFile] = useState<File | null>(null)
  const [fileError, setFileError] = useState<string | null>(null)
  const [urlError, setUrlError] = useState<string | null>(null)
  const [showAdvanced, setShowAdvanced] = useState(false)

  // 安装选项状态
  const [installMode, setInstallMode] = useState<PluginInstallMode>('install' as PluginInstallMode)
  const [conflictStrategy, setConflictStrategy] = useState<PluginConflictStrategy>(
    'ask' as PluginConflictStrategy
  )
  const [autoActivate, setAutoActivate] = useState(true)
  const [createBackup, setCreateBackup] = useState(true)
  const [skipDependencyCheck, setSkipDependencyCheck] = useState(false)
  const [force, setForce] = useState(false)

  const fileInputRef = useRef<HTMLInputElement>(null)

  const { validateFile } = usePluginFileValidation()
  const [validating, setValidating] = useState(false)

  // 处理文件选择
  const handleFileSelect = async (event: React.ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0]
    if (!file) return

    setFileError(null)
    setSelectedFile(file)

    // 验证文件
    setValidating(true)
    const validation = await validateFile(file)
    setValidating(false)
    if (!validation.valid) {
      setFileError(validation.error || '文件验证失败')
      setSelectedFile(null)
    }
  }

  // 处理拖拽上传
  const handleDrop = async (event: React.DragEvent<HTMLDivElement>) => {
    event.preventDefault()
    const file = event.dataTransfer.files[0]
    if (!file) return

    setFileError(null)
    setSelectedFile(file)

    // 验证文件
    setValidating(true)
    const validation = await validateFile(file)
    setValidating(false)
    if (!validation.valid) {
      setFileError(validation.error || '文件验证失败')
      setSelectedFile(null)
    }
  }

  // 处理拖拽悬停
  const handleDragOver = (event: React.DragEvent<HTMLDivElement>) => {
    event.preventDefault()
  }

  // 验证URL
  const validateUrl = (url: string): boolean => {
    try {
      new URL(url)
      return url.endsWith('.zip') || url.includes('github.com') || url.includes('plugin')
    } catch {
      return false
    }
  }

  // 处理URL变化
  const handleUrlChange = (value: string) => {
    setUrl(value)
    setUrlError(null)

    if (value && !validateUrl(value)) {
      setUrlError('请输入有效的插件下载链接')
    }
  }

  // 处理安装
  const handleInstall = () => {
    if (activeTab === 'file') {
      if (!selectedFile) {
        setFileError('请选择插件文件')
        return
      }

      const request: PluginInstallRequest = {
        file: selectedFile,
        installMode,
        conflictStrategy,
        autoActivate,
        createBackup,
        skipDependencyCheck,
        force,
      }
      onInstall(request)
    } else {
      if (!url) {
        setUrlError('请输入下载链接')
        return
      }

      if (!validateUrl(url)) {
        setUrlError('请输入有效的插件下载链接')
        return
      }

      const request: PluginInstallRequest = {
        url,
        installMode,
        conflictStrategy,
        autoActivate,
        createBackup,
        skipDependencyCheck,
        force,
      }
      onInstall(request)
    }
  }

  // 重置状态
  const resetState = () => {
    setSelectedFile(null)
    setUrl('')
    setFileError(null)
    setUrlError(null)
    setActiveTab('file')
    setShowAdvanced(false)
    // 重置安装选项
    setInstallMode('install' as PluginInstallMode)
    setConflictStrategy('ask' as PluginConflictStrategy)
    setAutoActivate(true)
    setCreateBackup(true)
    setSkipDependencyCheck(false)
    setForce(false)
    if (fileInputRef.current) {
      fileInputRef.current.value = ''
    }
  }

  // 处理关闭
  const handleClose = () => {
    if (!loading) {
      resetState()
      onClose()
    }
  }

  return (
    <Dialog open={open} onOpenChange={handleClose}>
      <DialogContent className="sm:max-w-2xl bg-gradient-to-br from-background to-muted/20 border-border/50 max-h-[90vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2 text-foreground">
            <UploadIcon className="w-5 h-5 text-primary" />
            安装插件
          </DialogTitle>
        </DialogHeader>

        <div className="space-y-6">
          <Tabs value={activeTab} onValueChange={setActiveTab} className="w-full">
            <TabsList className="grid w-full grid-cols-2 bg-muted/50">
              <TabsTrigger
                value="file"
                className="flex items-center gap-2 data-[state=active]:bg-background"
              >
                <FileIcon className="w-4 h-4" />
                文件上传
              </TabsTrigger>
              <TabsTrigger
                value="url"
                className="flex items-center gap-2 data-[state=active]:bg-background"
              >
                <LinkIcon className="w-4 h-4" />
                URL安装
              </TabsTrigger>
            </TabsList>

            <TabsContent value="file" className="space-y-4">
              {/* 文件上传区域 */}
              <div
                className="border-2 border-dashed border-primary/25 rounded-lg p-6 text-center hover:border-primary/50 hover:bg-primary/5 transition-all duration-200 cursor-pointer group"
                onDrop={handleDrop}
                onDragOver={handleDragOver}
                onClick={() => fileInputRef.current?.click()}
              >
                <input
                  ref={fileInputRef}
                  type="file"
                  accept=".zip"
                  onChange={handleFileSelect}
                  className="hidden"
                />

                {selectedFile ? (
                  <div className="space-y-2">
                    <CheckCircleIcon className="w-12 h-12 mx-auto text-green-500" />
                    <div>
                      <p className="font-medium">{selectedFile.name}</p>
                      <p className="text-sm text-muted-foreground">
                        {formatFileSize(selectedFile.size)}
                      </p>
                    </div>
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={(e) => {
                        e.stopPropagation()
                        setSelectedFile(null)
                        if (fileInputRef.current) {
                          fileInputRef.current.value = ''
                        }
                      }}
                    >
                      重新选择
                    </Button>
                  </div>
                ) : (
                  <div className="space-y-2">
                    <UploadIcon className="w-12 h-12 mx-auto text-primary/60 group-hover:text-primary transition-colors" />
                    <div>
                      <p className="font-medium text-foreground">拖拽文件到此处或点击选择</p>
                      <p className="text-sm text-muted-foreground">
                        支持 ZIP 格式的插件文件，最大 100MB
                      </p>
                    </div>
                  </div>
                )}
              </div>

              {fileError && (
                <Alert variant="destructive">
                  <AlertCircleIcon className="h-4 w-4" />
                  <AlertDescription>{fileError}</AlertDescription>
                </Alert>
              )}

              {validating && (
                <Alert>
                  <LoaderIcon className="h-4 w-4 animate-spin" />
                  <AlertDescription>正在验证文件...</AlertDescription>
                </Alert>
              )}
            </TabsContent>

            <TabsContent value="url" className="space-y-4">
              <div className="space-y-2">
                <Label htmlFor="plugin-url">插件下载链接</Label>
                <Input
                  id="plugin-url"
                  placeholder="https://example.com/plugin.zip"
                  value={url}
                  onChange={(e) => handleUrlChange(e.target.value)}
                  disabled={loading}
                />
                <p className="text-xs text-muted-foreground">支持直接下载链接、GitHub 仓库链接等</p>
              </div>

              {urlError && (
                <Alert variant="destructive">
                  <AlertCircleIcon className="h-4 w-4" />
                  <AlertDescription>{urlError}</AlertDescription>
                </Alert>
              )}
            </TabsContent>
          </Tabs>

          {/* 高级选项 */}
          <Collapsible open={showAdvanced} onOpenChange={setShowAdvanced}>
            <CollapsibleTrigger asChild>
              <Button variant="ghost" className="w-full justify-between p-0 h-auto">
                <div className="flex items-center gap-2">
                  <SettingsIcon className="w-4 h-4" />
                  <span>高级选项</span>
                </div>
                <ChevronDownIcon
                  className={`w-4 h-4 transition-transform ${showAdvanced ? 'rotate-180' : ''}`}
                />
              </Button>
            </CollapsibleTrigger>
            <CollapsibleContent className="space-y-4 mt-4">
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                {/* 安装模式 */}
                <div className="space-y-2">
                  <Label>安装模式</Label>
                  <Select
                    value={installMode}
                    onValueChange={(value) => setInstallMode(value as PluginInstallMode)}
                  >
                    <SelectTrigger>
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="install">新安装</SelectItem>
                      <SelectItem value="overwrite">覆盖安装</SelectItem>
                      <SelectItem value="update">更新安装</SelectItem>
                      <SelectItem value="reinstall">重新安装</SelectItem>
                    </SelectContent>
                  </Select>
                  <p className="text-xs text-muted-foreground">
                    {installMode === 'install' && '首次安装插件'}
                    {installMode === 'overwrite' && '覆盖现有插件文件'}
                    {installMode === 'update' && '仅更新已更改的文件'}
                    {installMode === 'reinstall' && '完全重新安装插件'}
                  </p>
                </div>

                {/* 冲突处理策略 */}
                <div className="space-y-2">
                  <Label>冲突处理</Label>
                  <Select
                    value={conflictStrategy}
                    onValueChange={(value) => setConflictStrategy(value as PluginConflictStrategy)}
                  >
                    <SelectTrigger>
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="ask">询问用户</SelectItem>
                      <SelectItem value="skip">跳过冲突</SelectItem>
                      <SelectItem value="overwrite">覆盖冲突</SelectItem>
                      <SelectItem value="backup">备份后覆盖</SelectItem>
                    </SelectContent>
                  </Select>
                  <p className="text-xs text-muted-foreground">
                    {conflictStrategy === 'ask' && '遇到冲突时询问用户'}
                    {conflictStrategy === 'skip' && '跳过冲突文件'}
                    {conflictStrategy === 'overwrite' && '直接覆盖冲突文件'}
                    {conflictStrategy === 'backup' && '备份原文件后覆盖'}
                  </p>
                </div>
              </div>

              {/* 安装选项 */}
              <div className="space-y-3">
                <div className="flex items-center space-x-2">
                  <Checkbox
                    id="auto-activate"
                    checked={autoActivate}
                    onCheckedChange={(checked) => setAutoActivate(checked as boolean)}
                  />
                  <Label htmlFor="auto-activate" className="text-sm">
                    安装后自动激活插件
                  </Label>
                </div>

                <div className="flex items-center space-x-2">
                  <Checkbox
                    id="create-backup"
                    checked={createBackup}
                    onCheckedChange={(checked) => setCreateBackup(checked as boolean)}
                  />
                  <Label htmlFor="create-backup" className="text-sm">
                    安装前创建备份
                  </Label>
                </div>

                <div className="flex items-center space-x-2">
                  <Checkbox
                    id="skip-dependency"
                    checked={skipDependencyCheck}
                    onCheckedChange={(checked) => setSkipDependencyCheck(checked as boolean)}
                  />
                  <Label htmlFor="skip-dependency" className="text-sm">
                    跳过依赖检查
                  </Label>
                </div>

                <div className="flex items-center space-x-2">
                  <Checkbox
                    id="force-install"
                    checked={force}
                    onCheckedChange={(checked) => setForce(checked as boolean)}
                  />
                  <Label htmlFor="force-install" className="text-sm">
                    强制安装（忽略版本冲突）
                  </Label>
                </div>
              </div>

              {/* 安装模式说明 */}
              <Alert>
                <InfoIcon className="h-4 w-4" />
                <AlertDescription>
                  <div className="space-y-1 text-xs">
                    <p>
                      <strong>新安装：</strong>仅在插件不存在时安装
                    </p>
                    <p>
                      <strong>覆盖安装：</strong>完全替换现有插件
                    </p>
                    <p>
                      <strong>更新安装：</strong>智能更新，保留配置
                    </p>
                    <p>
                      <strong>重新安装：</strong>卸载后重新安装
                    </p>
                  </div>
                </AlertDescription>
              </Alert>
            </CollapsibleContent>
          </Collapsible>
        </div>

        <DialogFooter>
          <Button variant="outline" onClick={handleClose} disabled={loading}>
            取消
          </Button>
          <Button
            onClick={handleInstall}
            disabled={
              loading ||
              validating ||
              (activeTab === 'file' && !selectedFile) ||
              (activeTab === 'url' && (!url || !!urlError))
            }
            className="bg-primary hover:bg-primary/90"
          >
            {loading ? (
              <>
                <LoaderIcon className="w-4 h-4 mr-2 animate-spin" />
                安装中...
              </>
            ) : (
              <>
                <UploadIcon className="w-4 h-4 mr-2" />
                {installMode === 'install' && '安装插件'}
                {installMode === 'overwrite' && '覆盖安装'}
                {installMode === 'update' && '更新插件'}
                {installMode === 'reinstall' && '重新安装'}
              </>
            )}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
