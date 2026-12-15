import React, { useState, useEffect, useImperativeHandle, forwardRef } from 'react'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { ChevronRightIcon, ChevronDownIcon, SearchIcon } from 'lucide-react'
import { toast } from 'sonner'
import * as roleApi from '../api'
import type { Role, RoleApi } from '../types'

interface ApiPermissionsProps {
  role: Role
  onSave: (apis: RoleApi[]) => Promise<boolean>
  isLoading?: boolean
}

interface ApiGroup {
  name: string
  apis: RoleApi[]
}

export const ApiPermissions = forwardRef<{ save: () => Promise<boolean> }, ApiPermissionsProps>(
  ({ role, onSave, isLoading = false }, ref) => {
    const [allApis, setAllApis] = useState<RoleApi[]>([])
    const [checkedApis, setCheckedApis] = useState<Set<string>>(new Set())
    const [expandedGroups, setExpandedGroups] = useState<Set<string>>(new Set())
    const [loading, setLoading] = useState(false)
    const [loadedAuthorityId, setLoadedAuthorityId] = useState<number | null>(null)
    const [searchTerm, setSearchTerm] = useState('')
    const [selectedGroup, setSelectedGroup] = useState<string>('all')

    // 初始化数据
    useEffect(() => {
      let active = true

      const initData = async () => {
        setLoading(true)
        setLoadedAuthorityId(null)
        setCheckedApis(new Set())

        try {
          // 获取所有API列表
          const apiResponse = await roleApi.getAllApis()
          if (!active) return
          // 处理响应数据结构：{ apis: [...] }
          const apiList = apiResponse.apis || []
          const formattedApis: RoleApi[] = apiList.map((api: any) => ({
            id: api.ID,
            path: api.path,
            method: api.method,
            description: api.description,
            apiGroup: api.apiGroup,
            // 添加与Vue3版本相同的onlyId
            onlyId: `p:${api.path}m:${api.method}`,
          }))
          setAllApis(formattedApis)

          // 获取角色已有的API权限
          const roleApisRes = await roleApi.getRoleApis({ authorityId: role.authorityId })
          if (!active) return
          const apiKeys = new Set<string>()
          // 处理权限数据结构：{ paths: [...] }
          if (roleApisRes.paths) {
            roleApisRes.paths.forEach((item: any) => {
              // 使用与Vue3版本相同的key格式：'p:' + path + 'm:' + method
              const key = `p:${item.path}m:${item.method}`
              apiKeys.add(key)
            })
          }
          setCheckedApis(apiKeys)
          setLoadedAuthorityId(role.authorityId)
        } catch (error) {
          if (!active) return
          console.error('获取API权限数据失败:', error)
          console.error('错误详情:', {
            message: (error as any)?.message,
            response: (error as any)?.response,
            stack: (error as any)?.stack,
          })

          // 显示更详细的错误信息
          let errorMessage = '获取API权限数据失败，请刷新重试'
          if ((error as any)?.message) {
            errorMessage += `：${(error as any).message}`
          }
          toast.error(errorMessage)
        } finally {
          if (active) {
            setLoading(false)
          }
        }
      }

      initData()

      return () => {
        active = false
      }
    }, [role.authorityId])

    // 按组分类API
    const groupedApis = React.useMemo(() => {
      const groups: Record<string, ApiGroup> = {}

      allApis.forEach((api) => {
        const groupName = api.apiGroup || '未分组'
        if (!groups[groupName]) {
          groups[groupName] = {
            name: groupName,
            apis: [],
          }
        }
        groups[groupName].apis.push(api)
      })

      return Object.values(groups)
    }, [allApis])

    // 过滤API
    const filteredGroups = React.useMemo(() => {
      let filtered = groupedApis

      // 按组过滤
      if (selectedGroup !== 'all') {
        filtered = filtered.filter((group) => group.name === selectedGroup)
      }

      // 按搜索词过滤
      if (searchTerm) {
        filtered = filtered
          .map((group) => ({
            ...group,
            apis: group.apis.filter(
              (api) =>
                api.path.toLowerCase().includes(searchTerm.toLowerCase()) ||
                api.description?.toLowerCase().includes(searchTerm.toLowerCase()) ||
                api.method.toLowerCase().includes(searchTerm.toLowerCase())
            ),
          }))
          .filter((group) => group.apis.length > 0)
      }

      return filtered
    }, [groupedApis, selectedGroup, searchTerm])

    // 处理API选中状态变化
    const handleToggleApi = (api: RoleApi, checked: boolean) => {
      const key = `p:${api.path}m:${api.method}`
      const newCheckedApis = new Set(checkedApis)

      if (checked) {
        newCheckedApis.add(key)
      } else {
        newCheckedApis.delete(key)
      }

      setCheckedApis(newCheckedApis)
    }

    // 处理组展开/折叠
    const handleToggleGroup = (groupName: string) => {
      const newExpandedGroups = new Set(expandedGroups)

      if (newExpandedGroups.has(groupName)) {
        newExpandedGroups.delete(groupName)
      } else {
        newExpandedGroups.add(groupName)
      }

      setExpandedGroups(newExpandedGroups)
    }

    // 全选组内API
    const handleSelectGroupApis = (group: ApiGroup, checked: boolean) => {
      const newCheckedApis = new Set(checkedApis)

      group.apis.forEach((api) => {
        const key = `p:${api.path}m:${api.method}`
        if (checked) {
          newCheckedApis.add(key)
        } else {
          newCheckedApis.delete(key)
        }
      })

      setCheckedApis(newCheckedApis)
    }

    // 全选所有API
    const selectAll = () => {
      const allKeys = new Set<string>()
      allApis.forEach((api) => {
        allKeys.add(`p:${api.path}m:${api.method}`)
      })
      setCheckedApis(allKeys)
    }

    // 取消全选
    const deselectAll = () => {
      setCheckedApis(new Set())
    }

    // 展开所有组
    const expandAll = () => {
      const allGroups = new Set(groupedApis.map((group) => group.name))
      setExpandedGroups(allGroups)
    }

    // 折叠所有组
    const collapseAll = () => {
      setExpandedGroups(new Set())
    }

    // 保存权限
    const handleSave = async () => {
      if (loading || loadedAuthorityId !== role.authorityId) {
        toast.error('当前角色API权限尚未加载完成，请稍后重试')
        return false
      }

      try {
        const selectedApis: RoleApi[] = []

        checkedApis.forEach((key) => {
          // 解析key格式：'p:' + path + 'm:' + method
          const pathMatch = key.match(/^p:(.+)m:(.+)$/)
          if (pathMatch) {
            const [, path, method] = pathMatch
            const api = allApis.find((a) => a.path === path && a.method === method)
            if (api) {
              selectedApis.push(api)
            }
          }
        })

        const result = await onSave(selectedApis)
        return result
      } catch (error) {
        console.error('保存API权限失败:', error)
        toast.error('保存API权限失败，请稍后重试')
        return false
      }
    }

    // 暴露save方法给父组件
    useImperativeHandle(
      ref,
      () => ({
        save: handleSave,
      }),
      [checkedApis, allApis, onSave]
    )

    // 获取组的选中状态
    const getGroupCheckState = (group: ApiGroup) => {
      const groupApiKeys = group.apis.map((api) => `p:${api.path}m:${api.method}`)
      const checkedCount = groupApiKeys.filter((key) => checkedApis.has(key)).length

      if (checkedCount === 0) return 'none'
      if (checkedCount === groupApiKeys.length) return 'all'
      return 'partial'
    }

    if (loading) {
      return (
        <div className="space-y-4">
          <div className="flex items-center justify-between">
            <h3 className="text-lg font-medium">API权限</h3>
          </div>
          <Card>
            <CardContent className="p-4">
              <div className="flex items-center justify-center h-32">
                <div className="text-center">
                  <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-border mx-auto mb-4"></div>
                  <p>加载API数据中...</p>
                </div>
              </div>
            </CardContent>
          </Card>
        </div>
      )
    }

    return (
      <div className="space-y-4">
        <div className="flex items-center justify-between">
          <h3 className="text-lg font-medium">API权限</h3>
          <div className="flex gap-2">
            <Button variant="outline" size="sm" onClick={selectAll}>
              全选
            </Button>
            <Button variant="outline" size="sm" onClick={deselectAll}>
              取消全选
            </Button>
            <Button variant="outline" size="sm" onClick={expandAll}>
              展开所有
            </Button>
            <Button variant="outline" size="sm" onClick={collapseAll}>
              折叠所有
            </Button>
          </div>
        </div>

        {/* 搜索和过滤 */}
        <div className="flex gap-4 items-center">
          <div className="relative flex-1">
            <SearchIcon className="absolute left-3 top-1/2 transform -translate-y-1/2 h-4 w-4 text-muted-foreground" />
            <Input
              placeholder="搜索API路径或描述..."
              value={searchTerm}
              onChange={(e) => setSearchTerm(e.target.value)}
              className="pl-10"
            />
          </div>

          <Select value={selectedGroup} onValueChange={setSelectedGroup}>
            <SelectTrigger className="w-48">
              <SelectValue placeholder="选择API组" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">所有分组</SelectItem>
              {groupedApis.map((group) => (
                <SelectItem key={group.name} value={group.name}>
                  {group.name}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>

        <Card>
          <CardContent className="p-4">
            <div className="space-y-2 max-h-[500px] overflow-y-auto">
              {filteredGroups.map((group) => {
                const isExpanded = expandedGroups.has(group.name)
                const checkState = getGroupCheckState(group)

                return (
                  <div key={group.name} className="border rounded-lg">
                    {/* 组标题 */}
                    <div className="flex items-center space-x-2 p-3 bg-muted/50">
                      <Button
                        variant="ghost"
                        size="sm"
                        className="h-6 w-6 p-0"
                        onClick={() => handleToggleGroup(group.name)}
                      >
                        {isExpanded ? (
                          <ChevronDownIcon className="h-4 w-4" />
                        ) : (
                          <ChevronRightIcon className="h-4 w-4" />
                        )}
                      </Button>

                      <Checkbox
                        checked={checkState === 'all'}
                        ref={(el) => {
                          if (el) {
                            const checkbox = el.querySelector(
                              'input[type="checkbox"]'
                            ) as HTMLInputElement
                            if (checkbox) checkbox.indeterminate = checkState === 'partial'
                          }
                        }}
                        onCheckedChange={(checked) =>
                          handleSelectGroupApis(group, checked as boolean)
                        }
                      />

                      <span className="font-medium">{group.name}</span>
                      <Badge variant="secondary">{group.apis.length}</Badge>
                    </div>

                    {/* API列表 */}
                    {isExpanded && (
                      <div className="p-2 space-y-1">
                        {group.apis.map((api) => {
                          const key = `p:${api.path}m:${api.method}`
                          const isChecked = checkedApis.has(key)

                          return (
                            <div
                              key={key}
                              className="flex items-center space-x-3 p-2 hover:bg-muted/50 rounded"
                            >
                              <Checkbox
                                id={`api-${key}`}
                                checked={isChecked}
                                onCheckedChange={(checked) =>
                                  handleToggleApi(api, checked as boolean)
                                }
                              />

                              <label htmlFor={`api-${key}`} className="flex-1 cursor-pointer">
                                <div className="flex items-center gap-2">
                                  <Badge
                                    variant={
                                      api.method === 'GET'
                                        ? 'default'
                                        : api.method === 'POST'
                                          ? 'secondary'
                                          : api.method === 'PUT'
                                            ? 'outline'
                                            : api.method === 'DELETE'
                                              ? 'destructive'
                                              : 'default'
                                    }
                                    className="text-xs"
                                  >
                                    {api.method}
                                  </Badge>
                                  <code className="text-sm">{api.path}</code>
                                </div>
                                {api.description && (
                                  <div className="text-xs text-muted-foreground mt-1">
                                    {api.description}
                                  </div>
                                )}
                              </label>
                            </div>
                          )
                        })}
                      </div>
                    )}
                  </div>
                )
              })}
            </div>
          </CardContent>
        </Card>

        <div className="flex justify-between items-center pt-4 border-t">
          <div className="text-sm text-muted-foreground">已选择 {checkedApis.size} 个API</div>
          <Button
            onClick={handleSave}
            disabled={isLoading || loading || loadedAuthorityId !== role.authorityId}
          >
            {isLoading ? '保存中...' : '保存权限'}
          </Button>
        </div>
      </div>
    )
  }
)

ApiPermissions.displayName = 'ApiPermissions'
