import React from 'react'
import { Download } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { exportExcel } from '@/features/export-template/api'
import { toast } from 'sonner'

interface ExportExcelProps {
  templateId: string
  condition?: Record<string, any>
  limit?: number
  offset?: number
  order?: string
  disabled?: boolean
  className?: string
  onExport?: () => void
}

const ExportExcel: React.FC<ExportExcelProps> = ({
  templateId,
  condition,
  limit,
  offset,
  order,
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
        const res = await exportExcel({
          templateID: templateId,
          condition,
          limit,
          offset,
          order,
        })

        // 处理文件下载
        const blob = new Blob([res as any], {
          type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
        })
        const url = window.URL.createObjectURL(blob)
        const link = document.createElement('a')
        link.href = url
        link.download = `${templateId}_export.xlsx`
        link.click()
        window.URL.revokeObjectURL(url)
        toast.success('导出成功')
      }
    } catch (error) {
      console.error('导出Excel时发生错误:', error)
      toast.error('导出失败')
    }
  }

  return (
    <Button variant="outline" disabled={disabled} onClick={handleExport} className={className}>
      <Download className="mr-2 h-4 w-4" />
      导出Excel
    </Button>
  )
}

export default ExportExcel
