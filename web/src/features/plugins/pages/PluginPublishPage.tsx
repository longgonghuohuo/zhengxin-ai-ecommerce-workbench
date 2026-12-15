import React, { useState, useEffect } from 'react'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { Checkbox } from '@/components/ui/checkbox'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Badge } from '@/components/ui/badge'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import {
  Upload,
  Package,
  FileText,
  Settings,
  CheckCircle,
  Menu,
  Code,
  AlertTriangle,
  ArrowRight,
  ArrowLeft,
  Download,
  FolderOpen,
} from 'lucide-react'
import { toast } from 'sonner'
import { initPluginMenu, initPluginApi, packagePlugin } from '../api'
import { getAllMenuTree } from '@/features/menu/api'
import { getAllApis } from '@/features/api-manage/api'
import { WarningBar } from '@/components/common'
import ApiTreeSelector from '../components/ApiTreeSelector'
import MenuTreeSelector from '../components/MenuTreeSelector'
import PackageStepperDialog from '../components/PackageStepperDialog'
import type {
  PluginPackageRequest,
  PluginPackageResponse,
  PluginPackageSettings,
  PluginBuildOptions,
} from '../types'
import type { MenuResponse } from '@/features/menu/types'
import type { NuwaApi } from '@/features/api-manage/types'

interface MenuItem {
  ID: number
  meta: {
    title: string
  }
  component: string
}

interface ApiItem {
  ID: number
  description: string
  path: string
  method?: string
  apiGroup?: string
}

const PluginPublishPage: React.FC = () => {
  // 当前步骤
  const [currentStep, setCurrentStep] = useState(0)

  // 插件基本信息
  const [pluginInfo, setPluginInfo] = useState<PluginPackageRequest>({
    plugName: '',
    version: '1.0.0',
    description: '',
    author: '',
    category: '',
    tags: [],
    license: 'MIT',
    parentMenu: '',
    selectedMenus: [],
    selectedApis: [],
    packageSettings: {
      publicRelease: true,
      allowComments: true,
      autoUpdate: false,
      includeSource: false,
      minify: true,
      generateReadme: true,
    },
    buildOptions: {
      includeWeb: true,
      includeServer: true,
      webFramework: 'react',
      serverLanguage: 'go',
      buildMode: 'production',
      outputFormat: 'zip',
    },
  })

  const [currentTag, setCurrentTag] = useState('')
  const [isPublishing, setIsPublishing] = useState(false)

  // 菜单和API数据
  const [availableMenus, setAvailableMenus] = useState<MenuItem[]>([])
  const [availableApis, setAvailableApis] = useState<ApiItem[]>([])

  // 加载状态
  const [isLoadingMenus, setIsLoadingMenus] = useState(false)
  const [isLoadingApis, setIsLoadingApis] = useState(false)

  // 打包相关状态
  const [packageResponse, setPackageResponse] = useState<PluginPackageResponse | null>(null)
  const [showPackageDialog, setShowPackageDialog] = useState(false)

  // 步骤定义
  const steps = [
    { id: 0, title: '基本信息', description: '填写插件的基本信息' },
    { id: 1, title: '菜单配置', description: '配置插件的菜单项' },
    { id: 2, title: 'API配置', description: '选择插件需要的API接口' },
    { id: 3, title: '打包设置', description: '配置打包选项和发布设置' },
    { id: 4, title: '确认打包', description: '确认信息并开始打包' },
    { id: 5, title: '打包完成', description: '打包成功，查看结果' },
  ]

  // 加载菜单和API数据
  useEffect(() => {
    loadMenusAndApis()
  }, [])

  const loadMenusAndApis = async () => {
    try {
      setIsLoadingMenus(true)
      setIsLoadingApis(true)

      // 获取菜单列表
      try {
        const menuResponse = await getAllMenuTree()
        if (menuResponse?.menus) {
          // 扁平化菜单结构，只保留子级菜单
          const flatMenus = flattenMenus(menuResponse.menus)
          setAvailableMenus(flatMenus)
        }
      } catch (error) {
        console.error('获取菜单列表失败:', error)
      }

      // 获取API列表
      try {
        const apiResponse = await getAllApis()
        if (apiResponse?.apis) {
          setAvailableApis(
            apiResponse.apis.map((api: NuwaApi) => ({
              ID: api.ID!,
              description: api.description || '',
              path: api.path || '',
              method: api.method,
              apiGroup: api.apiGroup,
            }))
          )
        }
      } catch (error) {
        console.error('获取API列表失败:', error)
      }
    } catch (error) {
      toast.error('加载菜单和API数据失败')
      console.error('Failed to load menus and APIs:', error)
    } finally {
      setIsLoadingMenus(false)
      setIsLoadingApis(false)
    }
  }

  // 扁平化菜单结构，递归展开到一级
  const flattenMenus = (menus: MenuResponse[]): MenuItem[] => {
    const result: MenuItem[] = []
    menus.forEach((item) => {
      if (item.children && item.children.length > 0) {
        result.push(...flattenMenus(item.children))
      } else {
        result.push({
          ID: item.ID!,
          meta: { title: item.meta?.title || '未命名菜单' },
          component: item.component || '',
        })
      }
    })
    return result
  }

  const handleAddTag = () => {
    if (currentTag.trim() && !(pluginInfo.tags || []).includes(currentTag.trim())) {
      setPluginInfo((prev) => ({
        ...prev,
        tags: [...(prev.tags || []), currentTag.trim()],
      }))
      setCurrentTag('')
    }
  }

  const handleRemoveTag = (tagToRemove: string) => {
    setPluginInfo((prev) => ({
      ...prev,
      tags: (prev.tags || []).filter((tag) => tag !== tagToRemove),
    }))
  }

  const handleMenuToggle = (menuId: number) => {
    setPluginInfo((prev) => ({
      ...prev,
      selectedMenus: (prev.selectedMenus || []).includes(menuId)
        ? (prev.selectedMenus || []).filter((id) => id !== menuId)
        : [...(prev.selectedMenus || []), menuId],
    }))
  }

  const handleApiToggle = (selectedIds: number[]) => {
    setPluginInfo((prev) => ({
      ...prev,
      selectedApis: selectedIds,
    }))
  }

  const handleInitMenu = async () => {
    if (!pluginInfo.parentMenu?.trim()) {
      toast.error('请填写菜单组名')
      return
    }

    if ((pluginInfo.selectedMenus || []).length === 0) {
      toast.error('请至少选择一个菜单')
      return
    }

    if (!pluginInfo.plugName.trim()) {
      toast.error('请填写插件名')
      return
    }

    try {
      const result = await initPluginMenu({
        plugName: pluginInfo.plugName,
        parentMenu: pluginInfo.parentMenu,
        menus: pluginInfo.selectedMenus || [],
      })

      if (result?.success) {
        toast.success('菜单初始化成功')
      } else {
        toast.error(result?.message || '菜单初始化失败')
      }
    } catch (error) {
      console.error('菜单初始化失败:', error)
      toast.error('菜单初始化失败')
    }
  }

  const handleInitApi = async () => {
    if ((pluginInfo.selectedApis || []).length === 0) {
      toast.error('请至少选择一个API')
      return
    }

    if (!pluginInfo.plugName.trim()) {
      toast.error('请填写插件名')
      return
    }

    try {
      const result = await initPluginApi({
        plugName: pluginInfo.plugName,
        apis: pluginInfo.selectedApis || [],
      })

      if (result?.success) {
        toast.success('API初始化成功')
      } else {
        toast.error(result?.message || 'API初始化失败')
      }
    } catch (error) {
      console.error('API初始化失败:', error)
      toast.error('API初始化失败')
    }
  }

  // 步骤导航
  const nextStep = () => {
    if (currentStep < steps.length - 1) {
      setCurrentStep(currentStep + 1)
    }
  }

  const prevStep = () => {
    if (currentStep > 0) {
      setCurrentStep(currentStep - 1)
    }
  }

  const goToStep = (step: number) => {
    setCurrentStep(step)
  }

  // 验证当前步骤
  const validateCurrentStep = (): boolean => {
    switch (currentStep) {
      case 0: // 基本信息
        if (!pluginInfo.plugName || !pluginInfo.description || !pluginInfo.author) {
          toast.error('请填写必要的插件信息')
          return false
        }
        return true
      case 1: // 菜单配置
        return true // 菜单配置是可选的
      case 2: // API配置
        return true // API配置是可选的
      case 3: // 打包设置
        return true // 打包设置有默认值
      case 4: // 确认打包
        return true
      default:
        return true
    }
  }

  const handleNext = () => {
    if (validateCurrentStep()) {
      nextStep()
    }
  }

  const handlePublish = async () => {
    if (!pluginInfo.plugName || !pluginInfo.description || !pluginInfo.author) {
      toast.error('请填写必要的插件信息')
      return
    }

    // 确认对话框
    const confirmed = window.confirm(
      `请检查server下的/plugin/${pluginInfo.plugName}/plugin.go是否已放开需要的 initialize.Api(ctx) 和 initialize.Menu(ctx)?`
    )

    if (!confirmed) {
      toast.info('取消打包')
      return
    }

    setIsPublishing(true)
    setShowPackageDialog(true)

    try {
      const result = await packagePlugin(pluginInfo)
      console.log(result, 'result')

      if (result?.success) {
        setPackageResponse(result)
        toast.success(result.message || '插件打包成功！')
        // 打包成功后跳转到成功页面，但保持对话框打开让用户查看详情
        setCurrentStep(5)
        // 不立即关闭对话框，让用户可以查看打包详情
      } else {
        console.log(result)
        toast.error(result?.message || '插件打包失败')
        setPackageResponse(result || null)
      }
    } catch (error) {
      console.log(error)
      toast.error('插件打包失败')
      setPackageResponse(null)
    } finally {
      setIsPublishing(false)
    }
  }

  // 下载处理
  const handleDownload = (downloadUrl: string) => {
    const link = document.createElement('a')
    link.href = downloadUrl
    link.download = ''
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
  }

  // 打开文件夹处理
  const handleOpenFolder = (folderUrl: string) => {
    try {
      // 使用window.open打开file://协议的URL
      window.open(folderUrl, '_blank')
    } catch (error) {
      console.error('打开文件夹失败:', error)
      toast.error('打开文件夹失败，请手动导航到文件位置')
    }
  }

  // 渲染步骤内容
  const renderStepContent = () => {
    switch (currentStep) {
      case 0: // 基本信息
        return (
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <FileText className="h-5 w-5" />
                基本信息
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div className="space-y-2">
                  <Label htmlFor="plugName">插件名称 *</Label>
                  <Input
                    id="plugName"
                    value={pluginInfo.plugName}
                    onChange={(e) =>
                      setPluginInfo((prev) => ({
                        ...prev,
                        plugName: e.target.value,
                      }))
                    }
                    placeholder="输入插件名称"
                  />
                </div>
                <div className="space-y-2">
                  <Label htmlFor="version">版本号</Label>
                  <Input
                    id="version"
                    value={pluginInfo.version}
                    onChange={(e) =>
                      setPluginInfo((prev) => ({
                        ...prev,
                        version: e.target.value,
                      }))
                    }
                    placeholder="1.0.0"
                  />
                </div>
              </div>

              <div className="space-y-2">
                <Label htmlFor="description">插件描述 *</Label>
                <Textarea
                  id="description"
                  value={pluginInfo.description}
                  onChange={(e) =>
                    setPluginInfo((prev) => ({
                      ...prev,
                      description: e.target.value,
                    }))
                  }
                  placeholder="详细描述您的插件功能和特性"
                  rows={4}
                />
              </div>

              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div className="space-y-2">
                  <Label htmlFor="author">作者 *</Label>
                  <Input
                    id="author"
                    value={pluginInfo.author}
                    onChange={(e) =>
                      setPluginInfo((prev) => ({
                        ...prev,
                        author: e.target.value,
                      }))
                    }
                    placeholder="插件作者"
                  />
                </div>
                <div className="space-y-2">
                  <Label htmlFor="category">分类</Label>
                  <Select
                    value={pluginInfo.category}
                    onValueChange={(value) =>
                      setPluginInfo((prev) => ({ ...prev, category: value }))
                    }
                  >
                    <SelectTrigger>
                      <SelectValue placeholder="选择插件分类" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="utility">工具类</SelectItem>
                      <SelectItem value="ui">界面增强</SelectItem>
                      <SelectItem value="integration">集成服务</SelectItem>
                      <SelectItem value="automation">自动化</SelectItem>
                      <SelectItem value="analytics">数据分析</SelectItem>
                    </SelectContent>
                  </Select>
                </div>
              </div>

              <div className="space-y-2">
                <Label>标签</Label>
                <div className="flex gap-2 mb-2">
                  <Input
                    value={currentTag}
                    onChange={(e) => setCurrentTag(e.target.value)}
                    placeholder="添加标签"
                    onKeyPress={(e) => e.key === 'Enter' && handleAddTag()}
                  />
                  <Button onClick={handleAddTag} variant="outline">
                    添加
                  </Button>
                </div>
                <div className="flex flex-wrap gap-2">
                  {(pluginInfo.tags || []).map((tag, index) => (
                    <Badge
                      key={index}
                      variant="secondary"
                      className="cursor-pointer"
                      onClick={() => handleRemoveTag(tag)}
                    >
                      {tag} ×
                    </Badge>
                  ))}
                </div>
              </div>

              <div className="space-y-2">
                <Label htmlFor="license">许可证</Label>
                <Select
                  value={pluginInfo.license}
                  onValueChange={(value) => setPluginInfo((prev) => ({ ...prev, license: value }))}
                >
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="MIT">MIT</SelectItem>
                    <SelectItem value="Apache-2.0">Apache 2.0</SelectItem>
                    <SelectItem value="GPL-3.0">GPL 3.0</SelectItem>
                    <SelectItem value="BSD-3-Clause">BSD 3-Clause</SelectItem>
                    <SelectItem value="ISC">ISC</SelectItem>
                  </SelectContent>
                </Select>
              </div>
            </CardContent>
          </Card>
        )

      case 1: // 菜单配置
        return (
          <div className="space-y-6">
            {/* 菜单组名输入 */}
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center gap-2">
                  <Menu className="h-5 w-5" />
                  菜单组设置
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="space-y-2">
                  <Label htmlFor="parentMenu">菜单组名</Label>
                  <Input
                    id="parentMenu"
                    value={pluginInfo.parentMenu || ''}
                    onChange={(e) =>
                      setPluginInfo((prev) => ({
                        ...prev,
                        parentMenu: e.target.value,
                      }))
                    }
                    placeholder="请输入菜单组名，例：公告管理"
                  />
                  <p className="text-xs text-muted-foreground">
                    菜单组名将作为插件菜单的父级分组显示
                  </p>
                </div>

                <Button
                  onClick={handleInitMenu}
                  variant="outline"
                  className="w-full"
                  disabled={
                    !pluginInfo.parentMenu?.trim() || (pluginInfo.selectedMenus || []).length === 0
                  }
                >
                  定义安装菜单
                </Button>
              </CardContent>
            </Card>

            {/* 菜单树状选择器 */}
            <MenuTreeSelector
              menus={availableMenus}
              selectedMenus={pluginInfo.selectedMenus || []}
              onSelectionChange={(selectedIds) =>
                setPluginInfo((prev) => ({
                  ...prev,
                  selectedMenus: selectedIds,
                }))
              }
              loading={isLoadingMenus}
            />
          </div>
        )

      case 2: // API配置
        return (
          <ApiTreeSelector
            apis={availableApis}
            selectedApis={pluginInfo.selectedApis || []}
            onSelectionChange={handleApiToggle}
            loading={isLoadingApis}
          />
        )

      case 3: // 打包设置
        return (
          <div className="space-y-6">
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center gap-2">
                  <Settings className="h-5 w-5" />
                  发布设置
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="space-y-3">
                  <div className="flex items-center justify-between">
                    <span className="text-sm">公开发布</span>
                    <Checkbox
                      checked={pluginInfo.packageSettings?.publicRelease}
                      onCheckedChange={(checked) =>
                        setPluginInfo((prev) => ({
                          ...prev,
                          packageSettings: {
                            ...prev.packageSettings!,
                            publicRelease: !!checked,
                          },
                        }))
                      }
                    />
                  </div>
                  <div className="flex items-center justify-between">
                    <span className="text-sm">允许评论</span>
                    <Checkbox
                      checked={pluginInfo.packageSettings?.allowComments}
                      onCheckedChange={(checked) =>
                        setPluginInfo((prev) => ({
                          ...prev,
                          packageSettings: {
                            ...prev.packageSettings!,
                            allowComments: !!checked,
                          },
                        }))
                      }
                    />
                  </div>
                  <div className="flex items-center justify-between">
                    <span className="text-sm">自动更新</span>
                    <Checkbox
                      checked={pluginInfo.packageSettings?.autoUpdate}
                      onCheckedChange={(checked) =>
                        setPluginInfo((prev) => ({
                          ...prev,
                          packageSettings: {
                            ...prev.packageSettings!,
                            autoUpdate: !!checked,
                          },
                        }))
                      }
                    />
                  </div>
                  <div className="flex items-center justify-between">
                    <span className="text-sm">包含源码</span>
                    <Checkbox
                      checked={pluginInfo.packageSettings?.includeSource}
                      onCheckedChange={(checked) =>
                        setPluginInfo((prev) => ({
                          ...prev,
                          packageSettings: {
                            ...prev.packageSettings!,
                            includeSource: !!checked,
                          },
                        }))
                      }
                    />
                  </div>
                  <div className="flex items-center justify-between">
                    <span className="text-sm">压缩代码</span>
                    <Checkbox
                      checked={pluginInfo.packageSettings?.minify}
                      onCheckedChange={(checked) =>
                        setPluginInfo((prev) => ({
                          ...prev,
                          packageSettings: {
                            ...prev.packageSettings!,
                            minify: !!checked,
                          },
                        }))
                      }
                    />
                  </div>
                </div>
              </CardContent>
            </Card>

            <Card>
              <CardHeader>
                <CardTitle>构建选项</CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="space-y-3">
                  <div className="flex items-center justify-between">
                    <span className="text-sm">包含Web端</span>
                    <Checkbox
                      checked={pluginInfo.buildOptions?.includeWeb}
                      onCheckedChange={(checked) =>
                        setPluginInfo((prev) => ({
                          ...prev,
                          buildOptions: {
                            ...prev.buildOptions!,
                            includeWeb: !!checked,
                          },
                        }))
                      }
                    />
                  </div>
                  <div className="flex items-center justify-between">
                    <span className="text-sm">包含Server端</span>
                    <Checkbox
                      checked={pluginInfo.buildOptions?.includeServer}
                      onCheckedChange={(checked) =>
                        setPluginInfo((prev) => ({
                          ...prev,
                          buildOptions: {
                            ...prev.buildOptions!,
                            includeServer: !!checked,
                          },
                        }))
                      }
                    />
                  </div>
                  <div className="space-y-2">
                    <Label>Web框架</Label>
                    <Select
                      value={pluginInfo.buildOptions?.webFramework}
                      onValueChange={(value) =>
                        setPluginInfo((prev) => ({
                          ...prev,
                          buildOptions: {
                            ...prev.buildOptions!,
                            webFramework: value,
                          },
                        }))
                      }
                    >
                      <SelectTrigger>
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="react">React</SelectItem>
                        <SelectItem value="vue">Vue</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>
                  <div className="space-y-2">
                    <Label>输出格式</Label>
                    <Select
                      value={pluginInfo.buildOptions?.outputFormat}
                      onValueChange={(value) =>
                        setPluginInfo((prev) => ({
                          ...prev,
                          buildOptions: {
                            ...prev.buildOptions!,
                            outputFormat: value,
                          },
                        }))
                      }
                    >
                      <SelectTrigger>
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="zip">ZIP</SelectItem>
                        <SelectItem value="tar.gz">TAR.GZ</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>
                </div>
              </CardContent>
            </Card>
          </div>
        )

      case 4: // 确认打包
        return (
          <Card>
            <CardHeader>
              <CardTitle>确认打包信息</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="grid grid-cols-2 gap-4 text-sm">
                <div>
                  <span className="text-muted-foreground">插件名称:</span>
                  <span className="ml-2 font-medium">{pluginInfo.plugName}</span>
                </div>
                <div>
                  <span className="text-muted-foreground">版本:</span>
                  <span className="ml-2 font-medium">{pluginInfo.version}</span>
                </div>
                <div>
                  <span className="text-muted-foreground">作者:</span>
                  <span className="ml-2 font-medium">{pluginInfo.author}</span>
                </div>
                <div>
                  <span className="text-muted-foreground">分类:</span>
                  <span className="ml-2 font-medium">{pluginInfo.category || '未设置'}</span>
                </div>
                <div>
                  <span className="text-muted-foreground">许可证:</span>
                  <span className="ml-2 font-medium">{pluginInfo.license}</span>
                </div>
                <div>
                  <span className="text-muted-foreground">输出格式:</span>
                  <span className="ml-2 font-medium">
                    {pluginInfo.buildOptions?.outputFormat?.toUpperCase()}
                  </span>
                </div>
              </div>

              <div className="space-y-2">
                <span className="text-sm text-muted-foreground">描述:</span>
                <p className="text-sm">{pluginInfo.description}</p>
              </div>

              {(pluginInfo.tags || []).length > 0 && (
                <div className="space-y-2">
                  <span className="text-sm text-muted-foreground">标签:</span>
                  <div className="flex flex-wrap gap-2">
                    {(pluginInfo.tags || []).map((tag, index) => (
                      <Badge key={index} variant="secondary">
                        {tag}
                      </Badge>
                    ))}
                  </div>
                </div>
              )}

              <div className="grid grid-cols-2 gap-4 text-sm">
                <div>
                  <span className="text-muted-foreground">选中菜单:</span>
                  <span className="ml-2 font-medium">
                    {(pluginInfo.selectedMenus || []).length} 个
                  </span>
                </div>
                <div>
                  <span className="text-muted-foreground">选中API:</span>
                  <span className="ml-2 font-medium">
                    {(pluginInfo.selectedApis || []).length} 个
                  </span>
                </div>
              </div>
            </CardContent>
          </Card>
        )

      case 5: // 打包完成
        return (
          <div className="space-y-6">
            {/* 成功状态卡片 */}
            <Card className="border-green-200 bg-green-50">
              <CardContent className="pt-6">
                <div className="flex items-center justify-center mb-4">
                  <div className="w-16 h-16 bg-green-500 rounded-full flex items-center justify-center">
                    <CheckCircle className="h-8 w-8 text-white" />
                  </div>
                </div>
                <div className="text-center space-y-2">
                  <h3 className="text-xl font-semibold text-green-800">插件打包成功！</h3>
                  <p className="text-green-700">
                    {packageResponse?.message || '您的插件已成功打包完成'}
                  </p>
                </div>

                {/* 如果打包对话框还在显示，提供关闭按钮 */}
                {showPackageDialog && (
                  <div className="text-center mt-4">
                    <Button onClick={() => setShowPackageDialog(false)} variant="outline" size="sm">
                      关闭打包详情
                    </Button>
                  </div>
                )}
              </CardContent>
            </Card>

            {/* 包信息详情 */}
            {packageResponse?.packageInfo && (
              <Card>
                <CardHeader>
                  <CardTitle className="flex items-center gap-2">
                    <Package className="h-5 w-5" />
                    包信息详情
                  </CardTitle>
                </CardHeader>
                <CardContent className="space-y-4">
                  <div className="grid grid-cols-1 md:grid-cols-2 gap-4 text-sm">
                    <div className="space-y-3">
                      <div className="flex justify-between">
                        <span className="text-muted-foreground">插件名称:</span>
                        <span className="font-medium">{packageResponse.packageInfo.name}</span>
                      </div>
                      <div className="flex justify-between">
                        <span className="text-muted-foreground">版本号:</span>
                        <span className="font-medium">{packageResponse.packageInfo.version}</span>
                      </div>
                      <div className="flex justify-between">
                        <span className="text-muted-foreground">作者:</span>
                        <span className="font-medium">{packageResponse.packageInfo.author}</span>
                      </div>
                      <div className="flex justify-between">
                        <span className="text-muted-foreground">许可证:</span>
                        <span className="font-medium">{packageResponse.packageInfo.license}</span>
                      </div>
                    </div>
                    <div className="space-y-3">
                      <div className="flex justify-between">
                        <span className="text-muted-foreground">Web框架:</span>
                        <span className="font-medium">
                          {packageResponse.packageInfo.webFramework}
                        </span>
                      </div>
                      <div className="flex justify-between">
                        <span className="text-muted-foreground">包含Web端:</span>
                        <Badge
                          variant={packageResponse.packageInfo.hasWeb ? 'default' : 'secondary'}
                        >
                          {packageResponse.packageInfo.hasWeb ? '是' : '否'}
                        </Badge>
                      </div>
                      <div className="flex justify-between">
                        <span className="text-muted-foreground">包含Server端:</span>
                        <Badge
                          variant={packageResponse.packageInfo.hasServer ? 'default' : 'secondary'}
                        >
                          {packageResponse.packageInfo.hasServer ? '是' : '否'}
                        </Badge>
                      </div>
                      <div className="flex justify-between">
                        <span className="text-muted-foreground">创建时间:</span>
                        <span className="font-medium text-xs">
                          {packageResponse.packageInfo.createdAt}
                        </span>
                      </div>
                    </div>
                  </div>

                  {packageResponse.packageInfo.description && (
                    <div className="space-y-2 pt-2 border-t">
                      <span className="text-sm text-muted-foreground">描述:</span>
                      <p className="text-sm">{packageResponse.packageInfo.description}</p>
                    </div>
                  )}

                  {packageResponse.packageInfo.tags &&
                    packageResponse.packageInfo.tags.length > 0 && (
                      <div className="space-y-2 pt-2 border-t">
                        <span className="text-sm text-muted-foreground">标签:</span>
                        <div className="flex flex-wrap gap-2">
                          {packageResponse.packageInfo.tags.map((tag, index) => (
                            <Badge key={index} variant="outline">
                              {tag}
                            </Badge>
                          ))}
                        </div>
                      </div>
                    )}
                </CardContent>
              </Card>
            )}

            {/* 文件信息和下载 */}
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center gap-2">
                  <FileText className="h-5 w-5" />
                  文件信息
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4 text-sm">
                  {packageResponse?.fileSize && (
                    <div className="flex justify-between">
                      <span className="text-muted-foreground">文件大小:</span>
                      <span className="font-medium">
                        {(packageResponse.fileSize / 1024 / 1024).toFixed(2)} MB
                      </span>
                    </div>
                  )}
                  {packageResponse?.filePath && (
                    <div className="flex justify-between">
                      <span className="text-muted-foreground">文件路径:</span>
                      <span className="font-medium text-xs break-all">
                        {packageResponse.filePath}
                      </span>
                    </div>
                  )}
                </div>

                {/* 操作按钮 */}
                <div className="flex items-center gap-3 pt-4 border-t">
                  {packageResponse?.downloadUrl && (
                    <Button
                      onClick={() => handleDownload(packageResponse.downloadUrl!)}
                      className="flex items-center gap-2"
                    >
                      <Download className="h-4 w-4" />
                      下载插件包
                    </Button>
                  )}
                  {packageResponse?.folderUrl && (
                    <Button
                      onClick={() => handleOpenFolder(packageResponse.folderUrl!)}
                      variant="outline"
                      className="flex items-center gap-2"
                    >
                      <FolderOpen className="h-4 w-4" />
                      打开文件夹
                    </Button>
                  )}
                </div>

                {/* 地址信息 */}
                {(packageResponse?.downloadUrl || packageResponse?.folderUrl) && (
                  <div className="space-y-3 pt-4 border-t">
                    <h4 className="text-sm font-medium text-muted-foreground">地址信息:</h4>
                    {packageResponse.downloadUrl && (
                      <div className="space-y-1">
                        <span className="text-xs text-muted-foreground">下载地址:</span>
                        <div className="p-2 bg-muted rounded text-xs font-mono break-all">
                          {packageResponse.downloadUrl}
                        </div>
                      </div>
                    )}
                    {packageResponse.folderUrl && (
                      <div className="space-y-1">
                        <span className="text-xs text-muted-foreground">文件夹路径:</span>
                        <div className="p-2 bg-muted rounded text-xs font-mono break-all">
                          {packageResponse.folderUrl}
                        </div>
                      </div>
                    )}
                  </div>
                )}
              </CardContent>
            </Card>

            {/* 下一步建议 */}
            <Card className="border-primary/30 bg-primary/10">
              <CardContent className="pt-6">
                <div className="space-y-3">
                  <h4 className="font-medium text-primary">下一步建议:</h4>
                  <ul className="text-sm text-primary space-y-1 list-disc list-inside">
                    <li>下载插件包并保存到安全位置</li>
                    <li>测试插件包的安装和功能</li>
                    <li>准备插件文档和使用说明</li>
                    <li>考虑发布到插件市场或分享给其他用户</li>
                  </ul>
                </div>
              </CardContent>
            </Card>
          </div>
        )

      default:
        return null
    }
  }

  return (
    <div className="container mx-auto space-y-6">
      <div className="flex items-center gap-3 mb-6">
        <Package className="h-8 w-8 text-primary" />
        <div>
          <h1 className="text-3xl font-bold">打包插件</h1>
          <p className="text-muted-foreground">将您的插件打包并发布到插件市场</p>
        </div>
      </div>

      {/* 警告提示 */}
      <Card className="border-yellow-200 bg-yellow-50">
        <WarningBar title="目前只支持标准插件（通过插件模板生成的标准目录插件），非标准插件请自行打包" />
      </Card>

      {/* 左侧Stepper + 右侧面板布局 */}
      <div className="grid grid-cols-1 lg:grid-cols-4 gap-6">
        {/* 左侧步骤导航 */}
        <div className="lg:col-span-1">
          <Card>
            <CardHeader>
              <CardTitle className="text-lg">打包步骤</CardTitle>
            </CardHeader>
            <CardContent className="p-4">
              <div className="space-y-4">
                {steps.map((step, index) => (
                  <div
                    key={step.id}
                    className={`flex items-start gap-3 p-3 rounded-lg transition-colors ${
                      index === currentStep
                        ? 'bg-primary/10 border border-primary/20'
                        : index < currentStep
                          ? 'bg-green-50 border border-green-200'
                          : 'hover:bg-muted/50'
                    } ${
                      // 如果当前在成功页面(步骤5)，则禁用所有之前步骤的点击
                      currentStep === 5 ? 'cursor-not-allowed opacity-60' : 'cursor-pointer'
                    }`}
                    onClick={() => {
                      // do nothing
                    }}
                  >
                    <div
                      className={`flex items-center justify-center w-8 h-8 rounded-full border-2 flex-shrink-0 ${
                        index < currentStep
                          ? 'bg-green-500 text-white border-green-500'
                          : index === currentStep
                            ? 'bg-primary text-primary-foreground border-primary'
                            : 'bg-background text-muted-foreground border-muted'
                      }`}
                    >
                      {index < currentStep ? (
                        <CheckCircle className="h-4 w-4" />
                      ) : (
                        <span className="text-sm font-medium">{index + 1}</span>
                      )}
                    </div>
                    <div className="flex-1 min-w-0">
                      <h3
                        className={`font-medium text-sm ${
                          index === currentStep
                            ? 'text-primary'
                            : index < currentStep
                              ? 'text-green-700'
                              : 'text-muted-foreground'
                        }`}
                      >
                        {step.title}
                      </h3>
                      <p className="text-xs text-muted-foreground mt-1">{step.description}</p>
                    </div>
                  </div>
                ))}
              </div>
            </CardContent>
          </Card>
        </div>

        {/* 右侧内容面板 */}
        <div className="lg:col-span-3">
          <div className="space-y-6">
            {/* 当前步骤标题 */}
            <div className="text-center lg:text-left">
              <h2 className="text-2xl font-bold">{steps[currentStep].title}</h2>
              <p className="text-muted-foreground mt-1">{steps[currentStep].description}</p>
            </div>

            {/* 步骤内容 */}
            <div className="min-h-[500px]">{renderStepContent()}</div>
          </div>
        </div>
      </div>

      {/* 导航按钮 */}
      <div className="flex items-center justify-between">
        <Button
          variant="outline"
          onClick={prevStep}
          disabled={currentStep === 0 || currentStep === 5}
          className="flex items-center gap-2"
        >
          <ArrowLeft className="h-4 w-4" />
          上一步
        </Button>

        <div className="flex items-center gap-2">
          {currentStep === 5 ? (
            <div className="flex items-center gap-2">
              <Button
                onClick={() => {
                  // 重置到第一步，开始新的打包流程
                  setCurrentStep(0)
                  setPackageResponse(null)
                  setShowPackageDialog(false)
                  setIsPublishing(false)
                }}
                className="flex items-center gap-2"
              >
                重新打包
                <Package className="h-4 w-4" />
              </Button>
              {showPackageDialog && (
                <Button
                  onClick={() => setShowPackageDialog(false)}
                  variant="outline"
                  className="flex items-center gap-2"
                >
                  关闭打包详情
                </Button>
              )}
            </div>
          ) : currentStep < 4 ? (
            <Button onClick={handleNext} className="flex items-center gap-2">
              下一步
              <ArrowRight className="h-4 w-4" />
            </Button>
          ) : (
            <Button
              onClick={handlePublish}
              disabled={isPublishing}
              className="flex items-center gap-2"
            >
              {isPublishing ? '打包中...' : '开始打包'}
              <Package className="h-4 w-4" />
            </Button>
          )}
        </div>
      </div>

      {/* 打包进度对话框 */}
      <PackageStepperDialog
        open={showPackageDialog}
        onClose={() => setShowPackageDialog(false)}
        packageResponse={packageResponse}
        onDownload={handleDownload}
        onOpenFolder={handleOpenFolder}
      />
    </div>
  )
}

export default PluginPublishPage
