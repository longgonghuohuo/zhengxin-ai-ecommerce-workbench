import React, { useState, useEffect } from 'react'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Checkbox } from '@/components/ui/checkbox'
import { Badge } from '@/components/ui/badge'
import {
  ChevronDown,
  ChevronRight,
  Search,
  Code,
  CheckSquare,
  Square,
  Minus,
  Globe,
} from 'lucide-react'

interface ApiItem {
  ID: number
  description: string
  path: string
  method?: string
  apiGroup?: string
}

interface ApiGroup {
  name: string
  apis: ApiItem[]
}

interface ApiTreeSelectorProps {
  apis: ApiItem[]
  selectedApis: number[]
  onSelectionChange: (selectedIds: number[]) => void
  loading?: boolean
}

interface ApiGroupItemProps {
  group: ApiGroup
  level: number
  selectedApis: Set<number>
  expandedGroups: Set<string>
  onToggleApi: (apiId: number, checked: boolean) => void
  onToggleExpand: (groupName: string) => void
  onToggleGroup: (groupApis: ApiItem[]) => void
}

function ApiGroupItem({
  group,
  level,
  selectedApis,
  expandedGroups,
  onToggleApi,
  onToggleExpand,
  onToggleGroup,
}: ApiGroupItemProps) {
  const isExpanded = expandedGroups.has(group.name)
  const groupApiIds = group.apis.map((api) => api.ID)
  const selectedCount = groupApiIds.filter((id) => selectedApis.has(id)).length

  const isAllSelected = selectedCount === groupApiIds.length && groupApiIds.length > 0
  const isPartialSelected = selectedCount > 0 && selectedCount < groupApiIds.length

  // 获取方法颜色
  const getMethodColor = (method: string) => {
    switch (method?.toUpperCase()) {
      case 'GET':
        return 'bg-green-100 text-green-700 border-green-200'
      case 'POST':
        return 'bg-primary/10 text-primary border-primary/30'
      case 'PUT':
        return 'bg-orange-100 text-orange-700 border-orange-200'
      case 'DELETE':
        return 'bg-red-100 text-red-700 border-red-200'
      case 'PATCH':
        return 'bg-primary/10 text-primary border-primary/30'
      default:
        return 'bg-secondary text-muted-foreground border-border'
    }
  }

  return (
    <div>
      <div
        className="flex items-center space-x-2 py-2 px-2 hover:bg-muted/50 rounded"
        style={{ paddingLeft: `${level * 20 + 8}px` }}
      >
        <Button
          variant="ghost"
          size="sm"
          className="h-6 w-6 p-0"
          onClick={() => onToggleExpand(group.name)}
        >
          {isExpanded ? <ChevronDown className="h-4 w-4" /> : <ChevronRight className="h-4 w-4" />}
        </Button>

        <Checkbox
          checked={isAllSelected}
          ref={(el) => {
            if (el && 'indeterminate' in el) {
              ;(el as any).indeterminate = isPartialSelected
            }
          }}
          onCheckedChange={() => onToggleGroup(group.apis)}
        />

        <Globe className="h-4 w-4 text-primary" />

        <span className="flex-1 text-sm font-medium">{group.name}</span>

        <Badge variant="outline" className="text-xs">
          {group.apis.length}
        </Badge>
      </div>

      {isExpanded && (
        <div>
          {group.apis.map((api) => (
            <div
              key={api.ID}
              className="flex items-center space-x-2 py-2 px-2 hover:bg-muted/50 rounded text-sm"
              style={{ paddingLeft: `${(level + 1) * 20 + 8}px` }}
            >
              <div className="w-6" />

              <Checkbox
                checked={selectedApis.has(api.ID)}
                onCheckedChange={(checked) => onToggleApi(api.ID, checked as boolean)}
              />

              <Globe className="h-3.5 w-3.5 text-muted-foreground" />

              <div className="flex-1 min-w-0 space-y-1">
                <div className="font-medium truncate">{api.description}</div>
                <div className="flex items-center gap-2 text-xs">
                  <Badge
                    variant="outline"
                    className={`text-xs px-2 py-0.5 font-medium border ${getMethodColor(api.method || 'GET')}`}
                  >
                    {api.method || 'GET'}
                  </Badge>
                  <span className="text-muted-foreground truncate font-mono">{api.path}</span>
                </div>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}

export const ApiTreeSelector: React.FC<ApiTreeSelectorProps> = ({
  apis,
  selectedApis,
  onSelectionChange,
  loading = false,
}) => {
  const [searchTerm, setSearchTerm] = useState('')
  const [apiGroups, setApiGroups] = useState<ApiGroup[]>([])
  const [filteredGroups, setFilteredGroups] = useState<ApiGroup[]>([])
  const [selectedApisSet, setSelectedApisSet] = useState<Set<number>>(new Set())
  const [expandedGroups, setExpandedGroups] = useState<Set<string>>(new Set())

  // 同步选中状态
  useEffect(() => {
    setSelectedApisSet(new Set(selectedApis))
  }, [selectedApis])

  // 将API按组分类
  useEffect(() => {
    const groups: { [key: string]: ApiItem[] } = {}

    apis.forEach((api) => {
      const groupName = api.apiGroup || '其他'
      if (!groups[groupName]) {
        groups[groupName] = []
      }
      groups[groupName].push(api)
    })

    const groupArray = Object.entries(groups).map(([name, apis]) => ({
      name,
      apis: apis.sort((a, b) => a.path.localeCompare(b.path)),
    }))

    groupArray.sort((a, b) => a.name.localeCompare(b.name))
    setApiGroups(groupArray)

    // 默认展开所有组
    setExpandedGroups(new Set(groupArray.map((g) => g.name)))
  }, [apis])

  // 过滤API组
  useEffect(() => {
    if (!searchTerm) {
      setFilteredGroups(apiGroups)
      return
    }

    const filtered = apiGroups
      .map((group) => ({
        ...group,
        apis: group.apis.filter(
          (api) =>
            api.description.toLowerCase().includes(searchTerm.toLowerCase()) ||
            api.path.toLowerCase().includes(searchTerm.toLowerCase())
        ),
      }))
      .filter((group) => group.apis.length > 0)

    setFilteredGroups(filtered)
  }, [apiGroups, searchTerm])

  // 处理API选择
  const handleApiToggle = (apiId: number, checked: boolean) => {
    const newSelection = checked
      ? [...selectedApis, apiId]
      : selectedApis.filter((id) => id !== apiId)
    onSelectionChange(newSelection)
  }

  // 处理组选择
  const handleGroupToggle = (groupApis: ApiItem[]) => {
    const groupApiIds = groupApis.map((api) => api.ID)
    const allSelected = groupApiIds.every((id) => selectedApis.includes(id))

    let newSelection: number[]
    if (allSelected) {
      // 取消选择所有组内API
      newSelection = selectedApis.filter((id) => !groupApiIds.includes(id))
    } else {
      // 选择所有组内API
      newSelection = [...new Set([...selectedApis, ...groupApiIds])]
    }
    onSelectionChange(newSelection)
  }

  // 处理展开/折叠
  const handleToggleExpand = (groupName: string) => {
    const newExpandedGroups = new Set(expandedGroups)

    if (newExpandedGroups.has(groupName)) {
      newExpandedGroups.delete(groupName)
    } else {
      newExpandedGroups.add(groupName)
    }

    setExpandedGroups(newExpandedGroups)
  }

  // 全选/取消全选
  const handleSelectAll = () => {
    const allApiIds = apis.map((api) => api.ID)
    const allSelected = allApiIds.every((id) => selectedApis.includes(id))

    if (allSelected) {
      onSelectionChange([])
    } else {
      onSelectionChange(allApiIds)
    }
  }

  // 展开所有
  const expandAll = () => {
    setExpandedGroups(new Set(apiGroups.map((g) => g.name)))
  }

  // 折叠所有
  const collapseAll = () => {
    setExpandedGroups(new Set())
  }

  const allSelected = apis.length > 0 && apis.every((api) => selectedApis.includes(api.ID))
  const someSelected = selectedApis.length > 0 && !allSelected

  if (loading) {
    return (
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Code className="h-5 w-5 text-primary" />
            API配置
          </CardTitle>
        </CardHeader>
        <CardContent>
          <div className="flex items-center justify-center h-32">
            <div className="text-center">
              <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-border mx-auto mb-4"></div>
              <p>加载菜单数据中...</p>
            </div>
          </div>
        </CardContent>
      </Card>
    )
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <Code className="h-5 w-5 text-primary" />
          API配置
        </CardTitle>
      </CardHeader>
      <CardContent className="space-y-4">
        {/* 搜索框 */}
        <div className="space-y-2">
          <Label className="text-sm font-medium">搜索API</Label>
          <div className="relative">
            <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 h-4 w-4 text-muted-foreground" />
            <Input
              placeholder="搜索API描述或路径..."
              value={searchTerm}
              onChange={(e) => setSearchTerm(e.target.value)}
              className="pl-10"
            />
          </div>
        </div>

        {/* 操作按钮 */}
        <div className="flex items-center justify-between">
          <div className="flex gap-2">
            <Button
              variant="outline"
              size="sm"
              onClick={handleSelectAll}
              className="flex items-center gap-2"
            >
              {allSelected ? (
                <CheckSquare className="h-4 w-4" />
              ) : someSelected ? (
                <Minus className="h-4 w-4" />
              ) : (
                <Square className="h-4 w-4" />
              )}
              {allSelected ? '取消全选' : '全选'}
            </Button>
            <Button variant="outline" size="sm" onClick={expandAll}>
              展开所有
            </Button>
            <Button variant="outline" size="sm" onClick={collapseAll}>
              折叠所有
            </Button>
          </div>
          <Badge variant="secondary">
            已选择 {selectedApis.length} / {apis.length} 个API
          </Badge>
        </div>

        {/* API树 */}
        <Card>
          <CardContent className="p-4">
            <div className="space-y-1 max-h-96 overflow-y-auto">
              {filteredGroups.length === 0 ? (
                <div className="text-center text-muted-foreground py-8">
                  <Globe className="h-8 w-8 mx-auto mb-2 text-muted-foreground" />
                  <div>{searchTerm ? '未找到匹配的API' : '暂无API数据'}</div>
                </div>
              ) : (
                filteredGroups.map((group) => (
                  <ApiGroupItem
                    key={group.name}
                    group={group}
                    level={0}
                    selectedApis={selectedApisSet}
                    expandedGroups={expandedGroups}
                    onToggleApi={handleApiToggle}
                    onToggleExpand={handleToggleExpand}
                    onToggleGroup={handleGroupToggle}
                  />
                ))
              )}
            </div>
          </CardContent>
        </Card>
      </CardContent>
    </Card>
  )
}

export default ApiTreeSelector
