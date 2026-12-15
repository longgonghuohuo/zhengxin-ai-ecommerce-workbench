/**
 * 组织架构主页面
 */

import React, { useState } from 'react'
import { PageHeader } from '@/components/ui/page-header'
import {
  OrganizationTree,
  UserManagement,
  PointsTransactionList,
} from '../components'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import type { Organization } from '../types'

export const OrganizationalPage: React.FC = () => {
  const [selectedNodeId, setSelectedNodeId] = useState<number | undefined>()
  const [selectedOrg, setSelectedOrg] = useState<Organization | null>(null)
  const [activeTab, setActiveTab] = useState('members')
  const [treeRefreshKey, setTreeRefreshKey] = useState(0)

  // 处理组织选择
  const handleOrgSelect = (nodeId: number | undefined, node?: Organization) => {
    setSelectedNodeId(nodeId)
    setSelectedOrg(node ?? null)
  }

  // 处理余额管理:团队账户与成员额度的管理都在「成员管理」页,切到该 Tab
  const handleManagePoints = (org: Organization) => {
    setSelectedNodeId(org.ID)
    setSelectedOrg(org)
    setActiveTab('members')
  }

  return (
    <div className="flex min-h-0 flex-col gap-6">
      <PageHeader title="组织架构管理" description="管理组织结构、成员和余额" />

      <div className="flex min-h-0 flex-col gap-4 lg:h-[calc(100vh-200px)] lg:flex-row lg:gap-6">
        {/* 左侧组织架构树 */}
        <div className="h-[400px] w-full flex-none overflow-hidden rounded-lg border bg-background shadow-sm lg:h-full lg:w-80">
          <OrganizationTree
            value={selectedNodeId}
            refreshKey={treeRefreshKey}
            onChange={handleOrgSelect}
            onManagePoints={handleManagePoints}
          />
        </div>

        {/* 右侧内容区域 */}
        <div className="flex min-h-[500px] flex-1 flex-col overflow-hidden rounded-lg border bg-background shadow-sm lg:h-full lg:min-h-0">
          {selectedNodeId ? (
            <Tabs
              value={activeTab}
              onValueChange={setActiveTab}
              className="m-2 flex min-h-0 flex-1 flex-col"
            >
              <TabsList className="grid w-full grid-cols-2">
                <TabsTrigger value="members">成员管理</TabsTrigger>
                <TabsTrigger value="points">消费/充值记录</TabsTrigger>
              </TabsList>

              <TabsContent value="members" className="mt-4 flex min-h-0 flex-1 overflow-hidden">
                <UserManagement
                  organizationId={selectedNodeId}
                  organization={selectedOrg}
                  onBalanceChange={() => setTreeRefreshKey((key) => key + 1)}
                />
              </TabsContent>

              <TabsContent value="points" className="mt-4 flex min-h-0 flex-1 overflow-hidden">
                <PointsTransactionList organizationId={selectedNodeId} />
              </TabsContent>
            </Tabs>
          ) : (
            <div className="h-full flex items-center justify-center text-muted-foreground">
              请选择一个组织节点
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
