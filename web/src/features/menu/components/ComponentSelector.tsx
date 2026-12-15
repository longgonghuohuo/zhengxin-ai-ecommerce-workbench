import { useState, useEffect } from 'react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuSub,
  DropdownMenuSubContent,
  DropdownMenuSubTrigger,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { FolderIcon, FileIcon, ChevronDown, Edit3, Package, Layers, Puzzle } from 'lucide-react'

interface ComponentSelectorProps {
  value?: string
  onChange: (value: string) => void
  placeholder?: string
}

interface ComponentOption {
  label: string
  value: string
  type: 'folder' | 'file'
  category: 'features' | 'plugin'
  children?: ComponentOption[]
}

export function ComponentSelector({ value, onChange, placeholder }: ComponentSelectorProps) {
  const [isManualInput, setIsManualInput] = useState(false)
  const [manualValue, setManualValue] = useState('')
  const [componentOptions, setComponentOptions] = useState<{
    features: ComponentOption[]
    plugin: ComponentOption[]
  }>({
    features: [],
    plugin: [],
  })

  // 从生成的组件选项文件中获取组件列表
  useEffect(() => {
    const loadComponentOptions = async () => {
      try {
        // 尝试加载生成的组件选项文件
        const componentOptionsModule = await import('@/componentOptions.json')
        const componentOptionsData = componentOptionsModule.default || componentOptionsModule

        setComponentOptions({
          features: (componentOptionsData.features || []) as ComponentOption[],
          plugin: (componentOptionsData.plugins || []) as ComponentOption[],
        })
      } catch (error) {
        console.warn('Failed to load componentOptions.json, falling back to pathInfo.json:', error)

        try {
          // 回退到路径信息文件
          const pathInfoModule = await import('@/pathInfo.json')
          const pathInfo = pathInfoModule.default || pathInfoModule

          // 转换为组件选项格式
          const featuresOptions = convertPathInfoToOptions(pathInfo)

          setComponentOptions({
            features: featuresOptions,
            plugin: [], // 回退模式下不加载插件组件
          })
        } catch (fallbackError) {
          console.error(
            'Failed to load both componentOptions.json and pathInfo.json:',
            fallbackError
          )
          // 如果都加载失败，保持空状态
          setComponentOptions({
            features: [],
            plugin: [],
          })
        }
      }
    }

    // 将路径信息转换为组件选项
    const convertPathInfoToOptions = (pathInfo: Record<string, string>): ComponentOption[] => {
      const moduleMap = new Map<string, ComponentOption[]>()

      Object.entries(pathInfo).forEach(([path, name]) => {
        // 只处理页面组件 /src/pages/XxxPage.tsx
        if (path.includes('/pages/') && path.endsWith('.tsx')) {
          // 从路径中提取模块名
          // 例如: /src/pages/DashboardPage.tsx -> dashboard
          const fileName = path.split('/').pop()?.replace('.tsx', '') || ''
          const moduleName = fileName.replace(/Page$/, '').toLowerCase()

          if (!moduleMap.has(moduleName)) {
            moduleMap.set(moduleName, [])
          }

          moduleMap.get(moduleName)!.push({
            label: fileName + '.tsx',
            value: `features/${moduleName}/pages/${fileName}.tsx`,
            type: 'file',
            category: 'features',
          })
        }
      })

      // 转换为选择器格式
      return Array.from(moduleMap.entries()).map(([moduleName, files]) => ({
        label: moduleName,
        value: `features/${moduleName}`,
        type: 'folder',
        category: 'features',
        children: files,
      }))
    }

    // 调用加载函数
    loadComponentOptions()
  }, [])

  const handleFileSelect = (filePath: string) => {
    onChange(filePath)
  }

  const handleManualChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const newValue = e.target.value
    setManualValue(newValue)
    onChange(newValue)
  }

  const toggleInputMode = () => {
    if (isManualInput) {
      setManualValue('')
    } else {
      setManualValue(value || '')
    }
    setIsManualInput(!isManualInput)
  }

  // 格式化显示路径，例如：plugin / email / view / Email
  // 如果路径过长，会使用缩略格式：first / ... / last
  const formatDisplayPath = (filePath: string, maxLength: number = 50) => {
    if (!filePath) return ''

    // 移除文件扩展名
    const pathWithoutExt = (filePath || '').replace(/\.tsx?$/, '')

    // 确保路径不为空
    if (!pathWithoutExt) return ''

    // 分割路径并格式化
    const parts = pathWithoutExt.split('/')

    // 获取最后一个部分作为文件名（去掉Page后缀）
    const fileName = (parts[parts.length - 1] || '').replace(/Page$/, '')

    // 构建显示路径
    const displayParts = [...parts.slice(0, -1), fileName]
    const fullPath = displayParts.join(' / ')

    // 如果路径长度超过限制，进行缩略
    if (fullPath.length > maxLength && displayParts.length > 2) {
      const first = displayParts[0]
      const last = displayParts[displayParts.length - 1]
      return `${first} / ... / ${last}`
    }

    return fullPath
  }

  return (
    <div className="flex gap-2 w-full">
      {isManualInput ? (
        <Input
          value={manualValue}
          onChange={handleManualChange}
          placeholder={placeholder || '页面: features/xxx/pages/XxxPage.tsx'}
          className="flex-1"
        />
      ) : (
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button variant="outline" className="flex-1 justify-between">
              <div className="flex items-center gap-2">
                {value ? (
                  <>
                    <FileIcon className="h-4 w-4" />
                    <span className="truncate">{formatDisplayPath(value)}</span>
                  </>
                ) : (
                  <span className="text-muted-foreground">{placeholder || '请选择组件文件'}</span>
                )}
              </div>
              <ChevronDown className="h-4 w-4 shrink-0 opacity-50" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent className="w-80 max-h-[400px] overflow-y-auto">
            {/* Features 分类 */}
            <DropdownMenuLabel className="flex items-center gap-2">
              <Layers className="h-4 w-4" />
              Features 功能模块
            </DropdownMenuLabel>
            <DropdownMenuSeparator />

            {componentOptions.features.map((folder) => (
              <DropdownMenuSub key={folder.value}>
                <DropdownMenuSubTrigger className="flex items-center gap-2">
                  <FolderIcon className="h-4 w-4" />
                  <span>{folder.label}</span>
                </DropdownMenuSubTrigger>
                <DropdownMenuSubContent className="w-64 max-h-[30rem] overflow-y-auto">
                  <DropdownMenuLabel className="text-xs text-muted-foreground">
                    {folder.value}/pages/
                  </DropdownMenuLabel>
                  <DropdownMenuSeparator />
                  {folder.children?.map((file) => (
                    <DropdownMenuItem
                      key={file.value}
                      onClick={() => handleFileSelect(file.value)}
                      className="flex items-center gap-2 cursor-pointer"
                    >
                      <FileIcon className="h-4 w-4" />
                      <div className="flex flex-col">
                        <span className="text-sm">{file.label}</span>
                        <span className="text-xs text-muted-foreground">
                          {formatDisplayPath(file.value)}
                        </span>
                      </div>
                    </DropdownMenuItem>
                  ))}
                </DropdownMenuSubContent>
              </DropdownMenuSub>
            ))}

            <DropdownMenuSeparator />

            {/* Plugin 分类 */}
            <DropdownMenuLabel className="flex items-center gap-2">
              <Package className="h-4 w-4" />
              Plugin 插件模块
            </DropdownMenuLabel>
            <DropdownMenuSeparator />

            {componentOptions.plugin.map((folder) => (
              <DropdownMenuSub key={folder.value}>
                <DropdownMenuSubTrigger className="flex items-center gap-2">
                  <FolderIcon className="h-4 w-4" />
                  <span>{folder.label}</span>
                </DropdownMenuSubTrigger>
                <DropdownMenuSubContent className="w-64 max-h-[30rem] overflow-y-auto">
                  <DropdownMenuLabel className="text-xs text-muted-foreground">
                    {folder.value}/view/
                  </DropdownMenuLabel>
                  <DropdownMenuSeparator />
                  {folder.children?.map((file) => (
                    <DropdownMenuItem
                      key={file.value}
                      onClick={() => handleFileSelect(file.value)}
                      className="flex items-center gap-2 cursor-pointer"
                    >
                      <FileIcon className="h-4 w-4" />
                      <div className="flex flex-col">
                        <span className="text-sm">{file.label}</span>
                        <span className="text-xs text-muted-foreground">
                          {formatDisplayPath(file.value)}
                        </span>
                      </div>
                    </DropdownMenuItem>
                  ))}
                </DropdownMenuSubContent>
              </DropdownMenuSub>
            ))}
          </DropdownMenuContent>
        </DropdownMenu>
      )}

      <Button
        type="button"
        variant="outline"
        onClick={toggleInputMode}
        className="whitespace-nowrap"
        size="icon"
        title={isManualInput ? '快捷选择' : '手动输入'}
      >
        <Edit3 className="h-4 w-4" />
      </Button>
    </div>
  )
}
