/**
 * 组织余额管理页面
 * 统一管理所有组织的余额充值、扣除和账单查询
 */

import React, { useState, useEffect } from 'react'
import { PageHeader } from '@/components/ui/page-header'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Input } from '@/components/ui/input'
import {
  Coins,
  History,
  Loader2,
  RefreshCw,
  Search,
  Building2,
  Users,
  Briefcase,
} from 'lucide-react'
import { getOrganizationalTree, getOrganizationPointBalance } from '../api'
import { PointsManagementDialog } from '../components/PointsManagementDialog'
import { OrganizationPointsHistorySheet } from '../components/organization-points-history-sheet'
import { formatMoney } from '@/lib/money'
import type { Organization } from '../types'

export const OrganizationPointsManagementPage: React.FC = () => {
  const [loading, setLoading] = useState(false)
  const [organizations, setOrganizations] = useState<Organization[]>([])
  const [filteredOrganizations, setFilteredOrganizations] = useState<Organization[]>([])
  const [searchKeyword, setSearchKeyword] = useState('')
  const [selectedOrg, setSelectedOrg] = useState<Organization | null>(null)
  const [pointsDialogOpen, setPointsDialogOpen] = useState(false)
  const [historySheetOpen, setHistorySheetOpen] = useState(false)
  const [balanceLoading, setBalanceLoading] = useState<Record<number, boolean>>({})

  // 获取组织树并扁平化
  const fetchOrganizations = async () => {
    setLoading(true)
    try {
      const tree = await getOrganizationalTree()
      const flatOrgs = flattenOrganizationTree(tree)
      setOrganizations(flatOrgs)
      setFilteredOrganizations(flatOrgs)
      // API 已返回 pointsBalance 字段，无需额外请求
    } catch (error) {
      console.error('获取组织列表失败:', error)
    } finally {
      setLoading(false)
    }
  }

  // 扁平化组织树
  const flattenOrganizationTree = (tree: Organization[]): Organization[] => {
    const result: Organization[] = []
    const traverse = (nodes: Organization[], level = 0, parentName = '') => {
      nodes.forEach((node) => {
        const displayName = parentName ? `${parentName} / ${node.name}` : node.name
        result.push({
          ...node,
          name: displayName,
        })
        if (node.children && node.children.length > 0) {
          traverse(node.children, level + 1, displayName)
        }
      })
    }
    traverse(tree)
    return result
  }

  // 刷新单个组织的账户余额
  const refreshBalance = async (orgId: number) => {
    setBalanceLoading((prev) => ({ ...prev, [orgId]: true }))
    try {
      const balance = await getOrganizationPointBalance(orgId)
      setOrganizations((prev) =>
        prev.map((org) => (org.ID === orgId ? { ...org, pointsBalance: balance } : org))
      )
      setFilteredOrganizations((prev) =>
        prev.map((org) => (org.ID === orgId ? { ...org, pointsBalance: balance } : org))
      )
    } catch (error) {
      console.error('刷新账户余额失败:', error)
    } finally {
      setBalanceLoading((prev) => ({ ...prev, [orgId]: false }))
    }
  }

  // 搜索过滤
  useEffect(() => {
    if (searchKeyword.trim() === '') {
      setFilteredOrganizations(organizations)
    } else {
      const filtered = organizations.filter((org) =>
        org.name.toLowerCase().includes(searchKeyword.toLowerCase())
      )
      setFilteredOrganizations(filtered)
    }
  }, [searchKeyword, organizations])

  // 初始化
  useEffect(() => {
    fetchOrganizations()
  }, [])

  // 获取组织类型图标
  const getOrganizationIcon = (type: number) => {
    switch (type) {
      case 1:
        return <Building2 className="h-4 w-4" />
      case 2:
        return <Users className="h-4 w-4" />
      default:
        return <Briefcase className="h-4 w-4" />
    }
  }

  // 获取组织类型标签
  const getOrganizationTypeBadge = (type: number) => {
    const typeMap: Record<number, { label: string; variant: 'default' | 'secondary' | 'outline' }> =
      {
        1: { label: '公司', variant: 'default' },
        2: { label: '部门', variant: 'secondary' },
        3: { label: '其他', variant: 'outline' },
      }
    const config = typeMap[type] || { label: '未知', variant: 'outline' }
    return <Badge variant={config.variant}>{config.label}</Badge>
  }

  // 处理充值/扣除
  const handleManagePoints = (org: Organization) => {
    setSelectedOrg(org)
    setPointsDialogOpen(true)
  }

  // 处理查看历史
  const handleViewHistory = (org: Organization) => {
    setSelectedOrg(org)
    setHistorySheetOpen(true)
  }

  // 余额操作成功后刷新余额
  const handlePointsSuccess = () => {
    if (selectedOrg) {
      refreshBalance(selectedOrg.ID)
    }
  }

  return (
    <div className="space-y-6">
      <PageHeader title="组织余额管理" description="统一管理所有组织的余额充值、扣除和账单记录" />

      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <CardTitle className="flex items-center">
              <Coins className="h-5 w-5 mr-2" />
              组织余额列表
            </CardTitle>
            <div className="flex items-center gap-2">
              <div className="relative">
                <Search className="absolute left-2 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
                <Input
                  placeholder="搜索组织..."
                  value={searchKeyword}
                  onChange={(e) => setSearchKeyword(e.target.value)}
                  className="pl-8 w-[250px]"
                />
              </div>
              <Button variant="outline" size="sm" onClick={fetchOrganizations} disabled={loading}>
                <RefreshCw className={`h-4 w-4 mr-2 ${loading ? 'animate-spin' : ''}`} />
                刷新
              </Button>
            </div>
          </div>
        </CardHeader>

        <CardContent>
          <div className="border rounded-lg">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead className="w-[80px]">ID</TableHead>
                  <TableHead>组织名称</TableHead>
                  <TableHead className="w-[100px]">类型</TableHead>
                  <TableHead className="w-[120px]">账户余额</TableHead>
                  <TableHead className="w-[100px]">状态</TableHead>
                  <TableHead className="w-[280px] text-center">操作</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {loading ? (
                  <TableRow>
                    <TableCell colSpan={6} className="text-center py-12">
                      <Loader2 className="h-8 w-8 animate-spin mx-auto" />
                    </TableCell>
                  </TableRow>
                ) : filteredOrganizations.length === 0 ? (
                  <TableRow>
                    <TableCell colSpan={6} className="text-center py-12 text-muted-foreground">
                      {searchKeyword ? '未找到匹配的组织' : '暂无组织数据'}
                    </TableCell>
                  </TableRow>
                ) : (
                  filteredOrganizations.map((org) => (
                    <TableRow key={org.ID}>
                      <TableCell className="font-mono text-sm">{org.ID}</TableCell>
                      <TableCell>
                        <div className="flex items-center gap-2">
                          {getOrganizationIcon(org.type)}
                          <span className="font-medium">{org.name}</span>
                        </div>
                      </TableCell>
                      <TableCell>{getOrganizationTypeBadge(org.type)}</TableCell>
                      <TableCell>
                        {balanceLoading[org.ID] ? (
                          <Loader2 className="h-4 w-4 animate-spin" />
                        ) : (
                          <span className="text-lg font-bold text-primary">
                            {formatMoney(org.pointsBalance)}
                          </span>
                        )}
                      </TableCell>
                      <TableCell>
                        <Badge variant={org.status === 1 ? 'default' : 'secondary'}>
                          {org.status === 1 ? '正常' : '禁用'}
                        </Badge>
                      </TableCell>
                      <TableCell>
                        <div className="flex items-center justify-center gap-2">
                          <Button
                            variant="default"
                            size="sm"
                            onClick={() => handleManagePoints(org)}
                            disabled={org.status !== 1}
                          >
                            <Coins className="h-4 w-4 mr-1" />
                            余额管理
                          </Button>
                          <Button
                            variant="outline"
                            size="sm"
                            onClick={() => handleViewHistory(org)}
                          >
                            <History className="h-4 w-4 mr-1" />
                            查看历史
                          </Button>
                        </div>
                      </TableCell>
                    </TableRow>
                  ))
                )}
              </TableBody>
            </Table>
          </div>

          {!loading && filteredOrganizations.length > 0 && (
            <div className="mt-4 text-sm text-muted-foreground">
              共 {filteredOrganizations.length} 个组织
              {searchKeyword && ` (筛选自 ${organizations.length} 个)`}
            </div>
          )}
        </CardContent>
      </Card>

      {/* 余额管理对话框 */}
      <PointsManagementDialog
        open={pointsDialogOpen}
        onOpenChange={setPointsDialogOpen}
        organization={selectedOrg}
        onSuccess={handlePointsSuccess}
      />

      {/* 账单历史 Sheet */}
      <OrganizationPointsHistorySheet
        open={historySheetOpen}
        onOpenChange={setHistorySheetOpen}
        organization={selectedOrg}
      />
    </div>
  )
}
