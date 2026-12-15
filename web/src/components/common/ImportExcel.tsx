import React, { useRef } from 'react'
import { Upload } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { toast } from 'sonner'

interface ImportExcelProps {
  templateId: string
  disabled?: boolean
  className?: string
  onSuccess?: (result?: any) => void
  onImport?: (file: File) => Promise<void>
}

const ImportExcel: React.FC<ImportExcelProps> = ({
  templateId,
  disabled = false,
  className,
  onSuccess,
  onImport,
}) => {
  const fileInputRef = useRef<HTMLInputElement>(null)

  const handleClick = () => {
    fileInputRef.current?.click()
  }

  const handleFileChange = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0]
    if (!file) return

    try {
      if (onImport) {
        await onImport(file)
      } else {
        // 基本的文件验证
        const validTypes = [
          'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
          'application/vnd.ms-excel',
        ]

        if (!validTypes.includes(file.type)) {
          toast.error('请选择有效的Excel文件(.xlsx或.xls)')
          return
        }

        if (file.size > 10 * 1024 * 1024) {
          // 10MB限制
          toast.error('文件大小不能超过10MB')
          return
        }

        // 这里可以添加实际的导入API调用
        // 由于导入功能通常需要后端处理，这里提供一个基础的实现框架
        console.log(`正在导入文件到模板 ${templateId}:`, file.name)

        // 模拟导入过程
        toast.success(`文件 ${file.name} 准备导入到模板 ${templateId}`)

        // 注意：实际的导入API需要根据后端接口实现
        // const formData = new FormData();
        // formData.append('file', file);
        // formData.append('templateId', templateId);
        // const response = await importExcelAPI(formData);

        onSuccess?.()
      }
    } catch (error) {
      console.error('导入Excel时发生错误:', error)
      toast.error('导入失败')
    }

    // 清空文件输入
    if (fileInputRef.current) {
      fileInputRef.current.value = ''
    }
  }

  return (
    <>
      <Button variant="outline" disabled={disabled} onClick={handleClick} className={className}>
        <Upload className="mr-2 h-4 w-4" />
        导入Excel
      </Button>
      <input
        ref={fileInputRef}
        type="file"
        accept=".xlsx,.xls"
        onChange={handleFileChange}
        className="hidden"
      />
    </>
  )
}

export default ImportExcel
