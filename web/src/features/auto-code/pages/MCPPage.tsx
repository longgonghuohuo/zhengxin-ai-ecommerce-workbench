import React from 'react'
import { useNavigate } from 'react-router-dom'
import { PageHeader } from '@/components/ui/page-header'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Settings, Play } from 'lucide-react'

const mcpFeatures = [
  {
    title: 'MCP 工具生成',
    description: '创建新的 MCP (Model Context Protocol) 工具',
    icon: Settings,
    path: '/systemTools/mcpGenerate',
    color: 'text-primary',
  },
  {
    title: 'MCP 工具测试',
    description: '测试现有的 MCP 工具功能',
    icon: Play,
    path: '/systemTools/mcpTest',
    color: 'text-green-500',
  },
]

export const MCPPage: React.FC = () => {
  const navigate = useNavigate()

  const handleNavigate = (path: string) => {
    navigate(path)
  }

  return (
    <div className="space-y-6">
      <PageHeader title="MCP 工具" description="管理和测试 MCP (Model Context Protocol) 工具" />

      <div className="grid gap-4 md:grid-cols-2">
        {mcpFeatures.map((feature) => {
          const Icon = feature.icon
          return (
            <Card
              key={feature.path}
              className="cursor-pointer transition-all hover:shadow-lg"
              onClick={() => handleNavigate(feature.path)}
            >
              <CardHeader>
                <CardTitle className="flex items-center gap-2">
                  <Icon className={`h-5 w-5 ${feature.color}`} />
                  {feature.title}
                </CardTitle>
                <CardDescription>{feature.description}</CardDescription>
              </CardHeader>
              <CardContent>
                <div className="text-sm text-muted-foreground">
                  <p>点击进入 →</p>
                </div>
              </CardContent>
            </Card>
          )
        })}
      </div>
    </div>
  )
}
