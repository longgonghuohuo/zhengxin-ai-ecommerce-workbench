/**
 * 「机器人」面板：按通道分页（飞书 / 企业微信，未来可扩展微信客服等）
 * 智能体编辑页 + 项目详情页共用，targetType 区分 agent / project。
 */
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { FeishuBotManager } from './agent-feishu-manager'
import { WecomBotManager } from './agent-wecom-manager'
import type { FeishuBotTargetType } from '../types'

interface BotChannelPanelProps {
  targetType: FeishuBotTargetType
  targetUUID: string
}

export function BotChannelPanel({ targetType, targetUUID }: BotChannelPanelProps) {
  return (
    <Tabs defaultValue="feishu" className="flex min-h-0 flex-1 flex-col gap-0">
      <div className="shrink-0 border-b px-4 pt-3 sm:px-6">
        <TabsList>
          <TabsTrigger value="feishu">飞书</TabsTrigger>
          <TabsTrigger value="wecom">企业微信</TabsTrigger>
        </TabsList>
      </div>
      <TabsContent value="feishu" className="mt-0 min-h-0 flex-1 overflow-hidden">
        <FeishuBotManager targetType={targetType} targetUUID={targetUUID} />
      </TabsContent>
      <TabsContent value="wecom" className="mt-0 min-h-0 flex-1 overflow-hidden">
        <WecomBotManager targetType={targetType} targetUUID={targetUUID} />
      </TabsContent>
    </Tabs>
  )
}
