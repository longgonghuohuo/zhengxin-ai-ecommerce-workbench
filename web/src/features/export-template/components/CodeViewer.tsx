import React from 'react'
import { Copy } from 'lucide-react'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { ScrollArea } from '@/components/ui/scroll-area'

interface CodeViewerProps {
  templateId: string
}

export function CodeViewer({ templateId }: CodeViewerProps) {
  const getCode = (templateID: string) => {
    return `import React, { useState } from 'react';
import ExportExcel from '@/components/common/ExportExcel';
import ImportExcel from '@/components/common/ImportExcel';
import ExportTemplate from '@/components/common/ExportTemplate';

function MyComponent() {
  const [condition, setCondition] = useState({}); // 查询条件
  const [limit, setLimit] = useState(10); // 最大条数限制
  const [offset, setOffset] = useState(0); // 偏移量
  const [order, setOrder] = useState('id desc'); // 排序条件

  const handleImportSuccess = (result) => {
    console.log('导入成功:', result);
    // 导入成功的回调函数
    // 可以在这里刷新数据或显示成功消息
  };

  const handleCustomImport = async (file) => {
    // 自定义导入逻辑
    console.log('自定义导入处理:', file.name);
    // 这里可以添加自定义的文件处理逻辑
  };

  return (
    <div className="space-y-4">
      {/* 导出Excel组件 */}
      <ExportExcel 
        templateId="${templateID}"
        condition={condition}
        limit={limit}
        offset={offset}
        order={order}
      />

      {/* 导入Excel组件 */}
      <ImportExcel 
        templateId="${templateID}"
        onSuccess={handleImportSuccess}
        onImport={handleCustomImport} // 可选：自定义导入处理
      />

      {/* 导出模板组件 */}
      <ExportTemplate templateId="${templateID}" />
    </div>
  );
}

export default MyComponent;`
  }

  const code = getCode(templateId)

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(code)
      toast.success('代码已复制到剪贴板')
    } catch (error) {
      toast.error('复制失败')
    }
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h3 className="text-lg font-semibold">React 组件使用示例</h3>
        <Button variant="outline" size="sm" onClick={handleCopy}>
          <Copy className="h-4 w-4 mr-2" />
          复制代码
        </Button>
      </div>

      <ScrollArea className="h-96 w-full rounded-md border">
        <pre className="p-4 text-sm">
          <code className="language-tsx">{code}</code>
        </pre>
      </ScrollArea>

      <div className="text-sm text-muted-foreground">
        <p>使用说明：</p>
        <ul className="list-disc list-inside space-y-1 mt-2">
          <li>
            <strong>ExportExcel</strong>: 导出Excel文件组件，支持条件查询和分页
          </li>
          <li>
            <strong>ImportExcel</strong>: 导入Excel文件组件，支持文件验证和自定义处理
          </li>
          <li>
            <strong>ExportTemplate</strong>: 导出模板文件组件，用于下载Excel模板
          </li>
          <li>
            <strong>condition</strong>: 查询条件对象，用于过滤导出数据
          </li>
          <li>
            <strong>limit</strong>: 导出数据条数限制
          </li>
          <li>
            <strong>offset</strong>: 数据偏移量，用于分页
          </li>
          <li>
            <strong>order</strong>: 排序条件，如 'id desc'
          </li>
          <li>
            <strong>onSuccess</strong>: 导入成功回调函数
          </li>
          <li>
            <strong>onImport</strong>: 自定义导入处理函数（可选）
          </li>
        </ul>

        <div className="mt-4 p-3 bg-primary/10 rounded-md">
          <p className="text-primary font-medium">注意事项：</p>
          <ul className="list-disc list-inside space-y-1 mt-1 text-primary">
            <li>确保模板ID已在导出模板管理中配置</li>
            <li>导入功能需要后端API支持</li>
            <li>支持的文件格式：.xlsx, .xls</li>
            <li>文件大小限制：10MB</li>
          </ul>
        </div>
      </div>
    </div>
  )
}
