import React, { useEffect, useState } from 'react'
import { Plus } from 'lucide-react'
import { PageHeader } from '@/components/ui/page-header'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { PackageForm, PackageList, WarningBar } from '../components'
import { usePackageManager } from '../hooks'

export const PackageManagePage: React.FC = () => {
  const [showForm, setShowForm] = useState(false)
  const {
    packages,
    templates,
    loading,
    creating,
    deleting,
    fetchPackages,
    fetchTemplates,
    handleCreatePackage,
    handleDeletePackage,
  } = usePackageManager()

  useEffect(() => {
    fetchPackages()
    fetchTemplates()
  }, [fetchPackages, fetchTemplates])

  return (
    <div className="space-y-6">
      <PageHeader title="模板包管理" description="管理代码生成器的模板包，支持创建和删除模板包">
        <Button onClick={() => setShowForm(true)}>
          <Plus className="mr-2 h-4 w-4" />
          新建模板包
        </Button>
      </PageHeader>

      <Card>
        <CardHeader>
          <CardTitle>模板包列表</CardTitle>
        </CardHeader>
        <CardContent>
          <PackageList
            packages={packages}
            loading={loading}
            onDelete={handleDeletePackage}
            deleting={deleting}
          />
        </CardContent>
      </Card>

      <PackageForm
        open={showForm}
        templates={templates}
        onCancel={() => setShowForm(false)}
        onFinish={handleCreatePackage}
        loading={creating}
      />
    </div>
  )
}
