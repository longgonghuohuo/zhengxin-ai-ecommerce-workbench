import React from 'react'
import { PageHeader } from '@/components/ui/page-header'
import { ExportTemplateTable } from '../components'

export function ExportTemplatePage() {
  return (
    <div className="space-y-6">
      <PageHeader title="导出模板管理" description="管理系统的导出模板，支持Excel导出和模板生成" />

      <ExportTemplateTable />
    </div>
  )
}
