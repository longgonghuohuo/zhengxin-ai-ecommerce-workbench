import React from 'react'
import { FileDown } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { exportTemplate } from '@/features/export-template/api'
import { toast } from 'sonner'

interface ExportTemplateProps {
  templateId: string
  disabled?: boolean
  className?: string
  onExport?: () => void
}

const ExportTemplate: React.FC<ExportTemplateProps> = ({
  templateId,
  disabled = false,
  className,
  onExport,
}) => {
  const handleExport = async () => {
    try {
      if (onExport) {
        onExport()
      } else {
        // 使用导出模板功能的API
        const res = await exportTemplate({ templateID: templateId })

        // 处理文件下载
        const blob = new Blob([res as any], {
          type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
        })
        const url = window.URL.createObjectURL(blob)
        const link = document.createElement('a')
        link.href = url
        link.download = `${templateId}_template.xlsx`
        link.click()
        window.URL.revokeObjectURL(url)
        toast.success('导出模板成功')
      }
    } catch (error) {
      console.error('导出模板时发生错误:', error)
      toast.error('导出模板失败')
    }
  }

  return (
    <Button variant="outline" disabled={disabled} onClick={handleExport} className={className}>
      <FileDown className="mr-2 h-4 w-4" />
      导出模板
    </Button>
  )
}

export default ExportTemplate
